# Design: URL Shortener (bit.ly)
*Tier 1 — Know Cold. Practice until 45 min feels relaxed.*

## Step 1: Requirements (5 min)

### Functional
- User submits long URL → get short URL (e.g., bit.ly/abc123)
- User visits short URL → redirect to original URL
- Custom aliases (optional): bit.ly/myproduct
- Link expiry (optional)
- Analytics: click count, geographic distribution

### Non-Functional
- 100M URLs created per day
- 10:1 read:write ratio → 1B redirects/day
- URL redirection < 10ms P99
- Short URLs must be unique (no collision)
- System must be highly available (AP — prefer availability over consistency)
- Short URL length: 7 characters (62^7 = 3.5 trillion combinations)

## Step 2: Capacity Estimation

```
Writes: 100M/day = 1,157/sec ≈ 1,200 RPS
Reads:  1B/day  = 11,574/sec ≈ 12,000 RPS

Storage per URL:
  original URL: ~500 bytes
  short URL: 7 bytes
  metadata (expiry, user, created_at): ~100 bytes
  Total: ~600 bytes

Storage:
  100M * 600 bytes = 60 GB/day
  10 years: 60 GB * 365 * 10 ≈ 219 TB

Bandwidth:
  Read: 12,000 RPS * 500 bytes = 6 MB/s (trivial)

Cache:
  80% traffic hits 20% of URLs (Pareto)
  Cache 20%: 100M * 600 bytes * 20% = 12 GB → fits in Redis
```

## Step 3: High-Level Design

```
Client → DNS → CDN → Load Balancer → [URL Shortener Service] → PostgreSQL
                                              ↕
                                           Redis Cache
```

### API
```
POST /api/v1/shorten
  Body: { "originalUrl": "https://...", "customAlias": "optional", "expiresAt": "optional" }
  Response: { "shortUrl": "https://bit.ly/abc123" }

GET /{shortCode}
  Response: 301/302 redirect to original URL

GET /api/v1/analytics/{shortCode}
  Response: { "clicks": 1234, "countries": {...} }
```

### 301 vs 302 Redirect
- **301 Permanent:** Browser caches redirect. Future visits skip our server. Reduces load.
  But: analytics can't track subsequent visits (browser goes directly).
- **302 Temporary:** Browser always hits our server. More load. But: accurate analytics.
- **Decision:** 302 if you need analytics (bit.ly does this). 301 if you want to reduce load.

## Step 4: Short URL Generation (The Core Problem)

### Option 1: MD5/SHA256 Hash
```
hash = MD5(originalUrl)[0:7]
```
**Problem:** Different URLs can produce same 7-char prefix (collision).
**Problem:** Same URL always produces same hash (good for dedup, but no custom aliases).

### Option 2: Counter + Base62 Encoding
```
Atomic counter: 1 → 2 → 3 ...
Encode counter in base62: 1 → "000001", 1000000 → "4c92"

Base62 alphabet: [0-9][A-Z][a-z] = 62 characters
7 characters: 62^7 = 3.5 trillion combinations
```

**Problem:** Counter is a single point of failure. Rate limited by one node.
**Problem:** Sequential IDs are predictable (enumerable).

**Distributed counter:** Use range-based allocation.
Each URL service instance pre-allocates a range (e.g., 1-1000, 1001-2000) from a central counter (DB or ZooKeeper). Works offline until range exhausted.

### Option 3: Random + Dedup (Recommended)
```go
func generateShortCode() string {
    b := make([]byte, 5)
    rand.Read(b)
    return base62Encode(b)[:7]
}

// On collision (rare): regenerate
// Store: INSERT INTO urls (short_code, original_url) ON CONFLICT DO NOTHING
// If no rows inserted: collision, try again
```
Collision probability: 7-char base62 → 3.5T possibilities.
At 100M URLs, birthday paradox collision probability ≈ 0.14%. Accept and retry.

## Step 5: Database Schema

```sql
CREATE TABLE urls (
    short_code   VARCHAR(8) PRIMARY KEY,
    original_url TEXT NOT NULL,
    user_id      BIGINT,
    created_at   TIMESTAMP DEFAULT NOW(),
    expires_at   TIMESTAMP,
    click_count  BIGINT DEFAULT 0,
    
    INDEX idx_user_id (user_id)
);

-- For analytics (high write, separate from reads)
CREATE TABLE click_events (
    id          BIGSERIAL PRIMARY KEY,
    short_code  VARCHAR(8),
    clicked_at  TIMESTAMP DEFAULT NOW(),
    country     VARCHAR(2),
    user_agent  TEXT,
    
    INDEX idx_short_code_time (short_code, clicked_at)
);
```

## Step 6: Caching Layer

```
Lookup path:
  1. Redis GET {short_code}
  2. Cache hit → return original URL
  3. Cache miss → DB lookup → Redis SET with 24h TTL → return

Write path:
  1. DB INSERT
  2. Redis SET {short_code} {original_url} EX 86400
```

**Cache invalidation on expiry:**
- Store expiry in Redis with matching TTL
- On redirect: check expiry in cached value before returning
- Expired URLs: Redis key expires naturally, DB lookup returns expired status

## Step 7: Analytics

**High-write, separate concern — don't block redirect on analytics write.**

```
Redirect flow:
  1. Look up URL (Redis)
  2. Issue redirect to client (don't wait for analytics)
  3. Publish click event to Kafka asynchronously

Kafka → Analytics Consumer → ClickHouse/TimescaleDB (time-series optimized)
```

**Why Kafka for analytics:** Redirect latency must be <10ms. DB write for every click would be bottleneck. Kafka publish is <1ms. Consumer processes asynchronously.

## Step 8: Bottlenecks + Scale

```
Current design handles:
  - 12,000 RPS reads → Redis easily handles 100K+ ops/sec
  - 1,200 RPS writes → PostgreSQL handles easily

At 10x scale (120K read RPS):
  - Redis cluster (consistent hashing across 3+ nodes)
  - Read replicas for DB (even though reads go through cache mostly)
  - CDN caching: 301 redirects cached at CDN edge (at cost of analytics accuracy)

At 100x scale (1.2M read RPS):
  - Geo-distributed Redis
  - Regional clusters with short_code replicated globally
  - Write to local region, async replicate to others
```

## Common Interview Follow-Ups

**Q: How do you handle custom aliases?**
Check if alias exists → INSERT if not → return conflict error if taken.

**Q: How do you handle link expiry?**
Store `expires_at` in DB and cache value. On lookup: check expiry. For bulk cleanup: background job deletes expired entries (don't delete immediately — traffic may still come, serve 410 Gone).

**Q: How to prevent abuse (spam URLs)?**
Rate limit by IP/user, URL reputation service (Google Safe Browsing API), domain whitelist/blacklist.

**Q: What if the same long URL is submitted twice?**
Option 1: Allow duplicates (simple, two short codes for same URL).
Option 2: Deduplicate (hash long URL, check if exists). But custom aliases break dedup.
Decision: Allow duplicates unless storage cost is a concern.
