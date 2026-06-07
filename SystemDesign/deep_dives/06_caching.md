# Caching Deep Dive

## Caching Strategies

### Cache-Aside (Lazy Loading) — Most Common
```
Read path:
  1. App checks cache → miss
  2. App reads from DB
  3. App writes to cache
  4. App returns data

Write path:
  Option A: Invalidate cache (delete key) → next read re-populates
  Option B: Update cache → stale window possible during race

Pros: Only cache what's actually requested. Cache failure is non-fatal (fall through to DB).
Cons: First request after miss is slow. Stale data window between DB write and cache update.
When: Read-heavy, unpredictable access patterns. Default for most systems.
```

### Read-Through
```
App reads from cache only. Cache handles DB reads on miss.
Cache library (Guava, Caffeine): provide loader function, library calls it on miss.

Pros: Simpler app code (no cache check + DB fallback logic).
Cons: Cache library becomes critical path. Less flexibility in cache loading logic.
When: App-level caches (Caffeine in Java), not distributed cache.
```

### Write-Through
```
Write path:
  1. App writes to cache
  2. Cache synchronously writes to DB
  3. Return to app

Pros: Cache always consistent with DB. No stale reads.
Cons: Write latency = DB latency (no benefit for writes). Populates cache with data never read.
When: Combined with read-through. Low write volume, high read volume, freshness critical.
```

### Write-Behind (Write-Back)
```
Write path:
  1. App writes to cache only → returns immediately
  2. Cache async flushes to DB (in background, batched)

Pros: Extremely fast writes. Batch DB writes (fewer round trips, better throughput).
Cons: DATA LOSS if cache crashes before flush. Cache ≠ DB momentarily.
When: Non-critical data where loss is acceptable (analytics events, counters).
Never use for: financial transactions, user data, anything that must be durable.
```

### Refresh-Ahead
```
Before TTL expires, proactively refresh cache entry from DB in background.
User never waits for cache miss (cache is always warm for hot keys).

Pros: No cache miss latency for frequently accessed hot keys.
Cons: Over-fetches data (refresh predictions may be wrong). Complexity.
When: Predictable access patterns (e.g., stock prices — always accessed during market hours).
```

---

## Cache Invalidation (The Hard Problem)

> "There are only two hard things in Computer Science: cache invalidation and naming things." — Phil Karlton

### TTL-Based (Simplest)
```
SET key value EX 300  # expires in 300 seconds
```
Stale window: up to TTL seconds. Acceptable for most use cases.
Choose TTL based on: how stale is acceptable × DB read cost.
For trading data: 1-5 seconds. For user profiles: 60-300 seconds.

### Event-Driven Invalidation
```
DB write → Kafka event → Cache invalidation consumer → DELETE cache key

Steps:
1. App writes to DB
2. Outbox: INSERT INTO cache_invalidation_events (key, operation)
3. CDC (Debezium) reads WAL → publishes to Kafka
4. Cache invalidation service consumes → DEL redis key

Pros: Cache always consistent within event processing lag (~100ms).
Cons: Complex infrastructure. Brief inconsistency during lag.
When: Data with long TTL that must be invalidated precisely on change.
```

### Version-Based Keys
```
Pattern: key = "user:123:v" + DB_version_number
On write: increment version in DB, publish new version
Readers use new key → old key just expires via TTL
No explicit invalidation needed.

Pros: No invalidation race conditions. Simple.
Cons: Old keys linger until TTL. Cache hit rate temporarily drops on version change.
When: Infrequent writes, long TTL data (configuration, feature flags).
```

### Write-Invalidate vs Write-Update
```
Write-Invalidate: On write → DELETE cache key
  Pros: Simple. Never serves stale data (miss triggers fresh read).
  Cons: First read after write is slow (cache miss).
  Race condition: T1 reads miss → T2 writes → T2 deletes → T1 writes stale value
  Fix: short TTL on newly set values

Write-Update: On write → SET cache key = new value
  Pros: No cold start after write.
  Cons: Race condition: T1 writes v1 to DB, T2 writes v2 to DB, T2 updates cache (v2),
        T1 updates cache (v1 — stale). Cache now has old value.
  Fix: Use conditional SET (SETNX + version check) or prefer write-invalidate.
```

---

## Cache Stampede (Thundering Herd)

### The Problem
```
Cache key expires. 1000 concurrent requests miss → all hit DB simultaneously.
DB gets 1000× normal load → possibly OOM → cascades.
```

### Solution 1: Mutex Lock
```go
// Only one goroutine fetches from DB; others wait
func getWithLock(ctx context.Context, key string) (string, error) {
    val, err := redis.Get(ctx, key).Result()
    if err == nil {
        return val, nil
    }
    
    // Acquire distributed lock
    lockKey := "lock:" + key
    acquired, _ := redis.SetNX(ctx, lockKey, "1", 10*time.Second).Result()
    if acquired {
        defer redis.Del(ctx, lockKey)
        // Fetch from DB and populate cache
        val = fetchFromDB(key)
        redis.Set(ctx, key, val, 5*time.Minute)
        return val, nil
    }
    
    // Wait and retry (others will find cache populated)
    time.Sleep(50 * time.Millisecond)
    return redis.Get(ctx, key).Result()
}
```

### Solution 2: Probabilistic Early Expiry
```
Instead of hard TTL, probabilistically refresh before expiry:

current_time + (-1/beta * log(random())) > expiry_time → refresh now

Beta controls aggressiveness. As expiry approaches, probability of refresh increases.
Different requests independently decide to refresh → stampede avoided.
No coordination needed. Simple to implement.
```

### Solution 3: Background Refresh
```
Cache entry has two TTLs:
  soft_ttl = 4 minutes (trigger background refresh)
  hard_ttl = 5 minutes (return stale data but initiate refresh)

On read:
  - If before soft_ttl: return cached value
  - If between soft and hard: return stale value, kick off async refresh
  - If after hard: block and fetch (should rarely happen)
```

---

## Cache Placement Layers

### L1 — Client-Side / Browser Cache
```
HTTP Cache-Control headers:
  Cache-Control: max-age=3600, public        # CDN + browser can cache
  Cache-Control: max-age=0, private          # browser only, no CDN
  Cache-Control: no-cache                    # always revalidate with origin
  Cache-Control: no-store                    # never cache (sensitive data)
  ETag: "abc123"                             # conditional GET: 304 Not Modified if unchanged
  Vary: Accept-Encoding                      # cache separately per encoding
```

### L2 — CDN Cache
- Static assets: images, JS, CSS → TTL = days/weeks
- API responses: only if public, non-personalized → TTL = seconds to minutes
- Invalidation: URL versioning (`/app.v123.js`) or CDN API purge

### L3 — In-Process Cache (JVM Heap / Go Memory)
```java
// Caffeine (Java) — best in-process cache library
LoadingCache<String, User> cache = Caffeine.newBuilder()
    .maximumSize(10_000)
    .expireAfterWrite(5, TimeUnit.MINUTES)
    .refreshAfterWrite(1, TimeUnit.MINUTES)  // async refresh
    .recordStats()                            // hit/miss metrics
    .build(key -> userService.fetchFromDB(key));
```

No network hop. Sub-microsecond access. But: per-instance (not shared), uses JVM heap.
Good for: reference data, configuration, low-cardinality hot data.

### L4 — Distributed Cache (Redis)
- Shared across all app instances
- Network hop: ~0.5ms same datacenter
- Good for: session data, rate limiting counters, shared user state

### Multi-Level Pattern
```
L1 (Caffeine, 1000 hot keys, 1 min TTL)
  → miss → L2 (Redis cluster, 1M keys, 5 min TTL)
    → miss → L3 (PostgreSQL)
```
Reduces Redis calls by 70-90% for very hot keys.

---

## Eviction Policies (Redis)

### When maxmemory reached:
```
noeviction          # return error on write. Use for primary data store.
allkeys-lru         # evict any key, least recently used. General-purpose cache.
allkeys-lfu         # evict any key, least frequently used. Skewed access patterns.
volatile-lru        # evict keys WITH expiry set, LRU. Keep permanent keys safe.
volatile-lfu        # evict keys WITH expiry set, LFU.
allkeys-random      # random eviction. Not recommended.
volatile-ttl        # evict key closest to expiry. Use when TTL encodes priority.
```

**For a pure cache:** `allkeys-lru` (default recommendation)
**For mixed cache+store:** `volatile-lru` (only evict keys with TTL, protect permanent keys)

### LRU vs LFU
```
LRU: evict item not used recently.
  Problem: one-time scan through all keys pollutes cache (Wikipedia article spikes)

LFU: evict item used least often overall.
  Better for: stable access patterns, frequently vs rarely accessed data
  Problem: new items start with 0 frequency → evicted immediately before they can get popular
  Redis fix: new items start with frequency=5, minimum decrement over time
```

---

## Cache Sizing

### How to Size
```
Working set: the data that gets accessed repeatedly
Target: cache the working set. Usually follows 80/20 rule.

Memory needed = hot_key_count × avg_value_size × replication_factor

Example: 1M active users, avg session size 2KB:
  1,000,000 × 2,048 bytes = 2 GB
  With Redis overhead (~2× for small values): 4 GB
  Redis Cluster with 3 replicas: 4 × 3 = 12 GB total
```

### Cache Hit Ratio Target
```
< 80%: Cache is undersized or TTL too short. Increase memory or TTL.
80-90%: Acceptable for most systems.
> 95%: Excellent. Common for read-heavy content delivery.
100%: Never (cache misses on first access, cold start, TTL expiry).

Monitor: Redis INFO stats → keyspace_hits / (keyspace_hits + keyspace_misses)
Alert if hit ratio drops below 80% (indicates TTL change or working set growth).
```

---

## Redis Data Structures for Caching Patterns

### ZSET for Leaderboard / Top-K
```
ZADD leaderboard 1250 "user:123"
ZADD leaderboard 980  "user:456"
ZREVRANGE leaderboard 0 9 WITHSCORES  # top 10
ZRANK leaderboard "user:123"           # rank of specific user
```

### HyperLogLog for Approximate Cardinality
```
PFADD unique_visitors "user:123"
PFADD unique_visitors "user:456"
PFCOUNT unique_visitors   # returns ~2 (error rate < 1%)

Use for: daily unique visitors, unique IPs. 12KB regardless of cardinality.
NOT for: exact counts, retrieving individual elements.
```

### Bloom Filter (RedisBloom module)
```
BF.ADD blacklist "token_abc123"
BF.EXISTS blacklist "token_xyz999"  # false negative impossible, false positive ~0.1%

Use for: check if element MIGHT be in set. If "not in set" → definitely not. If "in set" → maybe.
Use cases: spam filter, URL dedup in crawler, JWT revocation (approximate)
```

### Stream for Event Log with Consumer Groups
```
XADD orders * order_id 123 amount 1000 status CREATED
XREAD COUNT 10 BLOCK 0 STREAMS orders 0   # read from beginning
# Consumer groups: multiple consumers, each gets different messages
XGROUP CREATE orders payment-group $
XREADGROUP GROUP payment-group consumer1 COUNT 10 STREAMS orders >
XACK orders payment-group <message-id>   # acknowledge processed
```
