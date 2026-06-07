# Go Projects to Build for GitHub
# These are your portfolio pieces. Build in order. Push to github.com/Swapnil-Shah9671

## Why Projects Matter
Your resume says "select high-throughput services in Go" but GitHub shows nothing.
Interviewers at Zepto/Meesho/Razorpay WILL check.
Each project below is: realistic, demonstrates relevant skills, completable in 1-2 weeks.

---

## Project 1: Rate Limiter Service (Week 3-4)
**Why:** Directly on your resume. Show you can implement it production-grade in Go.

```
Repo: go-rate-limiter
What: HTTP service + library for distributed rate limiting

Features:
  - 5 algorithms: fixed window, sliding window log, sliding window counter, token bucket, leaky bucket
  - Redis backend for distributed operation
  - Lua scripts for atomic operations (exactly what you did at JM)
  - HTTP middleware (chi/gin compatible)
  - Prometheus metrics: requests allowed/blocked, latency
  - Config: per-endpoint, per-user, per-IP limits

Structure:
  cmd/server/main.go          HTTP demo server
  pkg/limiter/
    fixed_window.go
    sliding_window.go
    token_bucket.go
    leaky_bucket.go
  pkg/middleware/
    chi.go                    chi middleware
    gin.go                    gin middleware
  pkg/storage/
    redis.go                  Redis backend
    memory.go                 In-memory (tests)
  Dockerfile
  docker-compose.yml          (app + Redis + Prometheus + Grafana)
  README.md                   explain all algorithms with diagrams

Tests: benchmark tests showing ops/sec for each algorithm
```

---

## Project 2: Market Data Feed Aggregator (Week 5-6)
**Why:** Your exact domain. Shows Go concurrency mastery + financial domain knowledge.

```
Repo: market-data-aggregator
What: WebSocket fan-out service for stock market data

Features:
  - Connect to Dhan WebSocket API (you have access!)
  - Aggregate ticks from multiple instruments
  - Fan-out to N client WebSocket connections
  - Channel-based architecture (goroutine per client)
  - Redis pub/sub for horizontal scaling
  - OHLCV candle computation (1min, 5min candles from ticks)
  - Prometheus metrics: connected clients, ticks/sec, latency histogram
  - Graceful shutdown (drain connections, finish in-flight candles)

Concurrency pattern:
  ticker goroutine (Dhan WS) → channel → fan-out goroutine → [client1 chan, client2 chan, ...]
  Each client has: goroutine reading from its channel, writes to WebSocket

Structure:
  cmd/server/main.go
  internal/feed/
    dhan_client.go      Dhan WebSocket consumer
    aggregator.go       tick → OHLCV computation
    fanout.go           distribute to clients
  internal/ws/
    server.go           WebSocket server (clients connect here)
    client.go           per-client goroutine
  internal/storage/
    redis.go            pub/sub for multi-instance
  internal/metrics/
    prometheus.go

This demonstrates:
  - Real API integration (Dhan SDK)
  - High-concurrency WebSocket at scale
  - Channel pipeline pattern
  - Production observability
```

---

## Project 3: Distributed Task Queue (Week 7-8)
**Why:** Showcases distributed systems knowledge + Go concurrency patterns.

```
Repo: go-taskqueue
What: Distributed job queue with worker pool (like a simple Celery in Go)

Features:
  - Redis-backed queue (LPUSH/BRPOP for reliable queue)
  - Worker pool (configurable N workers)
  - Job types: delayed jobs, recurring jobs (cron)
  - Exactly-once execution (Redis distributed lock)
  - Retry with exponential backoff + dead letter queue
  - Job result storage (TTL-based)
  - Dashboard: HTTP endpoint showing queue depths, worker status
  - Prometheus metrics

API:
  queue := taskqueue.New(redisURL, taskqueue.WithWorkers(10))
  queue.Register("send_email", sendEmailHandler)
  queue.Register("process_payment", processPaymentHandler)
  
  // Enqueue
  jobID, _ := queue.Enqueue("send_email", EmailPayload{To: "user@example.com"})
  
  // Delayed
  queue.EnqueueIn("send_reminder", 24*time.Hour, payload)
  
  queue.Start(ctx) // blocks, runs workers

This demonstrates:
  - Distributed systems patterns (idempotency, retry, DLQ)
  - Worker pool with context cancellation
  - Redis advanced patterns (BRPOP, distributed lock)
  - Generic job handler pattern
```

---

## Project 4: High-Performance HTTP Proxy (Week 9-10)
**Why:** Shows networking knowledge, reverse proxy understanding (your homelab Nginx experience).

```
Repo: go-proxy
What: Configurable reverse proxy with rate limiting, circuit breaking, metrics

Features:
  - Load balancing: round robin, least connections, weighted
  - Circuit breaker (Hystrix-style)
  - Rate limiting per upstream per client
  - Request/response transformation (add/remove headers)
  - Health checking upstream servers
  - Prometheus metrics dashboard
  - Hot-reload config (no restart needed)
  - TLS termination

This demonstrates:
  - HTTP internals (reverse proxy, connection pooling)
  - Concurrency (concurrent health checks, atomic state)
  - Production patterns (circuit breaker, graceful shutdown)
```

---

## README Template for Each Project

```markdown
# [Project Name]

> [One-line description — what problem it solves]

## Features
- Feature 1
- Feature 2

## Quick Start
docker-compose up -d
curl http://localhost:8080/...

## Architecture
[architecture diagram using mermaid or ASCII]

## Performance
[benchmark results — show numbers]
Rate limiter: 500K ops/sec on single Redis node
Market data: 10K concurrent WebSocket connections, < 1ms fan-out latency

## Configuration
[config options table]

## API Reference
[endpoints, request/response examples]
```

---

## GitHub Profile Setup

```
github.com/Swapnil-Shah9671

Profile README (create: Swapnil-Shah9671/Swapnil-Shah9671/README.md):
  - 2-3 sentences about your specialization (fintech backend, Java+Go)
  - Current role (JM Financial)
  - Tech stack badges
  - Pinned repositories: your 3 best Go projects

Commit quality:
  - Meaningful commit messages (conventional commits: feat:, fix:, perf:)
  - Small, reviewable PRs even for solo projects
  - GitHub Actions CI: tests + linter on every push

Star/fork relevant repos (shows taste):
  - golang/go, timedscale/promscale, go-chi/chi, redis/go-redis

Contribution graph:
  - Daily commits during prep period
  - Even 1 commit/day (progress on prep problems) shows consistency
```

## Timeline

| Week | Project | Done When |
|------|---------|-----------|
| 3-4 | Rate Limiter | 5 algorithms + tests + Prometheus + README |
| 5-6 | Market Data Aggregator | Dhan integration + fan-out + 1K client test |
| 7-8 | Task Queue | Full queue + workers + DLQ + metrics |
| 9-10 | HTTP Proxy (optional) | Core load balancing + circuit breaker |
