# Rate Limiter — Complete System Design
**Your resume item. Know this at expert level.**
**Scenario:** Design a rate limiter for a trading API (like BlinkX) handling 500K DAU.

---

## Requirements

### Functional
- Limit requests per user/IP/API key per time window
- Return 429 Too Many Requests when limit exceeded
- Configurable: different limits per endpoint (/orders: 10/min, /quotes: 100/min)
- Headers: X-RateLimit-Remaining, X-RateLimit-Reset

### Non-Functional
- Latency: < 5ms overhead (must not slow down the trading API)
- Accuracy: minimal false positives (don't block legitimate traders)
- Distributed: works across all microservice instances
- Availability: rate limiter failure should not block all traffic (fail-open)

---

## Algorithm Comparison

| Algorithm | Pros | Cons | Memory/Client |
|-----------|------|------|--------------|
| Fixed Window | Simple, O(1) | Burst at window boundary: 2x limit in burst | O(1) |
| Sliding Window Log | Perfectly accurate | High memory (stores all timestamps) | O(limit) |
| Sliding Window Counter | Accurate, low memory | Approximation (not perfect) | O(1) |
| Token Bucket | Smooth bursting, O(1) | Two params to tune (rate + burst) | O(1) |
| Leaky Bucket | Output rate is constant | Can delay legitimate traffic | O(1) |

**Best for trading API:** Token Bucket — allows burst (at market open, users send multiple orders) but enforces average rate.

**What I built at JM Financial:** Sliding Window (Redis ZSET-based). Good choice for strict per-minute limits.

---

## Implementation: Redis-Based Sliding Window Log

```lua
-- rate_limiter.lua
-- KEYS[1] = rate_limit:user:123:orders
-- ARGV[1] = current timestamp (milliseconds)
-- ARGV[2] = window size (milliseconds)
-- ARGV[3] = max requests

local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local window_start = now - window

-- Remove timestamps outside the window
redis.call('ZREMRANGEBYSCORE', key, 0, window_start)

-- Count requests in window
local count = redis.call('ZCARD', key)

if count >= limit then
    return 0  -- rate limited
end

-- Add current timestamp
redis.call('ZADD', key, now, now)
redis.call('EXPIRE', key, math.ceil(window/1000))

return 1  -- allowed
```

### Java wrapper:
```java
@Component
public class RedisRateLimiter {
    private final StringRedisTemplate redis;
    private final DefaultRedisScript<Long> rateLimitScript;

    public boolean isAllowed(String clientId, String endpoint, int limit, Duration window) {
        String key = String.format("rl:%s:%s", clientId, endpoint);
        long now = System.currentTimeMillis();

        Long allowed = redis.execute(
            rateLimitScript,
            Collections.singletonList(key),
            String.valueOf(now),
            String.valueOf(window.toMillis()),
            String.valueOf(limit)
        );

        return Long.valueOf(1L).equals(allowed);
    }
}
```

---

## System Architecture

```
Client Request
     ↓
API Gateway / Nginx
     ↓
Rate Limiter Middleware (in each microservice, OR standalone)
     ↓
     ├── Redis Cluster (sliding window state)
     │     └── Shard by clientID hash
     ↓
Business Logic

Rate Limiter Response:
  Allowed: proceed + headers (X-RateLimit-Remaining, X-RateLimit-Reset)
  Blocked: 429 response immediately + Retry-After header
```

---

## Distributed Challenges

### Challenge 1: Redis Node Failure
Problem: If Redis goes down, every request appears "not rate limited"
Solutions:
- Fail-open: let all traffic through (correct choice for trading API — don't block traders)
- Fail-closed: block all traffic (correct for anti-abuse/fraud)
- Fallback: in-memory rate limiter with lower precision

### Challenge 2: Race Condition
Problem: Two requests arrive simultaneously on different instances.
Both read count=9 (limit=10), both increment → count=11.
Solution: Lua script is atomic — solved. No race.

### Challenge 3: Multi-Region
Problem: User in Mumbai and Singapore both hit limit simultaneously.
Solutions:
- Accept slight over-limit: count in each region independently, merge
- Centralized Redis: one Redis cluster, all regions point to it (adds 50ms latency to check)
- Rate limit per-region: each region gets 50% of limit
- Sticky routing: user always routed to same region (cache-friendly)

---

## Production Considerations

### Monitoring
```
Metrics to track (Prometheus):
- rate_limiter_requests_total{status="allowed"}
- rate_limiter_requests_total{status="blocked"}
- rate_limiter_redis_latency_seconds (histogram)
- rate_limiter_redis_errors_total

Alert: if blocked_rate > 1% of total → investigate (legitimate users getting blocked)
Alert: if redis_latency_p99 > 10ms → Redis issue
```

### Headers to Return
```http
HTTP/1.1 200 OK
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 45
X-RateLimit-Reset: 1717862400  (Unix timestamp when window resets)

HTTP/1.1 429 Too Many Requests
Retry-After: 30
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 0
```

---

## Interview Follow-Up Questions

**Q: How do you test a rate limiter?**
- Unit test: mock Redis, test boundary conditions (exactly at limit, one over)
- Integration test: real Redis (Testcontainers), concurrent goroutines/threads
- Load test: Gatling/k6 — verify rate limiting kicks in at exact threshold

**Q: Token bucket vs sliding window — when to switch?**
- Token bucket: when bursting is OK (API calls that can burst briefly)
- Sliding window: when strict per-window limit is required (trading orders: max 10/min, no exceptions)

**Q: How would you support per-endpoint, per-user, per-IP simultaneously?**
- Separate Redis keys: `rl:user:{uid}:orders`, `rl:ip:{ip}:global`, `rl:key:{apikey}:orders`
- Check all applicable rules — most restrictive wins
- Store config in Redis or in-memory config map
