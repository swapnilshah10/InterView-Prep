# Week 04 Checklist — Go Production Patterns + DP Intro + Load Balancing
**Dates:** 2026-06-29 to 2026-07-05
**Theme:** Go is production-ready this week. DP foundations. System design: load balancing + caching.

---

## Weekly Goals
- [ ] Go: graceful shutdown, connection pools, pprof profiling, benchmarks
- [ ] Complete Go/projects/ratelimiter as a real production service
- [ ] DP: understand subproblem identification. Solve 8 DP problems.
- [ ] System Design: Design a rate limiter end-to-end (your resume item!)
- [ ] Cloud: GCP — Cloud Run deployment, understand Cloud SQL connection pooling
- [ ] Submit first 2 job applications (Tier 2 companies — use as practice)

---

## Day-by-Day Plan

| Day | DSA (1h) | Go (1h) | SD/Cloud (30min) |
|-----|----------|---------|-----------------|
| Mon | DP: Climbing Stairs, Coin Change | Connection pooling: database/sql pool config | Load balancing: L4 vs L7, round robin, least connections |
| Tue | DP: Longest Common Subsequence | pprof: CPU and memory profiling | Consistent hashing — how Razorpay shards |
| Wed | DP: 0/1 Knapsack, Unbounded Knapsack | Benchmarks: testing.B, benchmark table | CDN, edge caching, cache invalidation |
| Thu | DP: Word Break, Decode Ways | Structured logging: slog (Go 1.21+) | Redis caching patterns: cache-aside, write-through |
| Fri | DP: Unique Paths, Minimum Path Sum | Metrics: expvar or Prometheus client_golang | Cloud Run: deploy your Go HTTP server |
| Sat | DP review + House Robber | Full production service: rate limiter with observability | System Design: design rate limiter (write it up) |
| Sun | Mock: 2 LeetCode problems in 45 min | Code review your Go project | Applications: submit 3 applications |

---

## LeetCode Problems This Week

### Dynamic Programming (Foundation)
- [ ] #70 Climbing Stairs — fibonacci with DP
- [ ] #322 Coin Change — unbounded knapsack variant (VERY common)
- [ ] #1143 Longest Common Subsequence — 2D DP
- [ ] #416 Partition Equal Subset Sum — 0/1 knapsack
- [ ] #139 Word Break — DP + set lookup (asked at Zepto)
- [ ] #91 Decode Ways — DP with constraints
- [ ] #62 Unique Paths — 2D grid DP
- [ ] #64 Minimum Path Sum — 2D grid DP

---

## Go Production Patterns

### Connection Pool Configuration (your HikariCP knowledge applies here)
```go
db, err := sql.Open("mysql", dsn)
// These are the critical settings — interviewers ask about them
db.SetMaxOpenConns(25)           // max concurrent connections
db.SetMaxIdleConns(25)           // keep this == MaxOpen for efficiency
db.SetConnMaxLifetime(5 * time.Minute)  // prevents stale connections
db.SetConnMaxIdleTime(5 * time.Minute)  // release idle connections
```
**At JM Financial you tuned HikariCP — this is the Go equivalent. Same mental model.**

### Profiling with pprof
```go
import _ "net/http/pprof"  // register pprof handlers

// Add this endpoint to your HTTP server:
// GET /debug/pprof/         — index
// GET /debug/pprof/heap     — memory allocation
// GET /debug/pprof/goroutine — goroutine dump

// CLI usage:
// go tool pprof http://localhost:8080/debug/pprof/heap
// go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30
```

### Benchmarks
```go
func BenchmarkRateLimiter(b *testing.B) {
    rl := NewRateLimiter(1000, time.Second)
    b.ResetTimer()
    b.RunParallel(func(pb *testing.PB) {
        i := 0
        for pb.Next() {
            rl.Allow(fmt.Sprintf("client:%d", i%100))
            i++
        }
    })
}
// Run: go test -bench=. -benchmem -count=3
```

---

## System Design: Rate Limiter (Write This Up)
File: `SystemDesign/concepts/rate_limiter_design.md`

Cover:
1. Requirements: 10K RPS per client, 1M clients, <5ms overhead
2. Algorithm choice: sliding window log vs fixed window vs token bucket — tradeoffs
3. Storage: Redis with Lua vs in-memory vs distributed counter
4. Data structure: sorted set (ZSET) for sliding window log
5. API gateway placement vs per-service placement
6. Handling Redis failure: fail open vs fail closed
7. Multi-region: sync challenge

**This is YOUR resume item. You must be able to design this from scratch in 30 min.**

---

## Cloud: Deploy to Cloud Run
```bash
# Build and push container
docker build -t gcr.io/PROJECT/ratelimiter:v1 .
docker push gcr.io/PROJECT/ratelimiter:v1

# Deploy to Cloud Run
gcloud run deploy ratelimiter \
  --image gcr.io/PROJECT/ratelimiter:v1 \
  --platform managed \
  --region asia-south1 \
  --allow-unauthenticated \
  --memory 256Mi \
  --concurrency 1000
```

---

## End-of-Week Self-Check
- [ ] Can profile a Go program with pprof?
- [ ] Can explain Coin Change DP recurrence without hints?
- [ ] Can design a rate limiter end-to-end in 30 min?
- [ ] Is Go production service running on Cloud Run?
- [ ] 3 applications submitted?
