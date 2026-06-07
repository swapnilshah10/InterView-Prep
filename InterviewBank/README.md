# Interview Question Bank
**Profile:** Swapnil Shah, 2 YOE, Java/Go backend, JM Financial / BlinkX
**Based on:** Glassdoor, LeetCode Discuss, Blind, Interview reports 2024-2025

---

## Java Internals (Asked at 80%+ of backend interviews)

### JVM & GC

**Q: Explain the JVM memory model.**
Answer: Heap (Young Gen: Eden + S0 + S1, Old Gen) + Non-heap (Metaspace, Code Cache, Thread Stacks). New objects in Eden. After GC, survivors move to Survivor spaces, eventually promoted to Old Gen based on age threshold. Metaspace replaced PermGen in Java 8 — stores class metadata, grows automatically.

**Q: When would you choose ZGC over G1 GC?**
Answer: ZGC for latency-sensitive services needing sub-millisecond GC pauses regardless of heap size (e.g., trading order gateway where 200ms G1 pause is unacceptable). G1 for general-purpose — better throughput, configurable pause targets. At JM Financial, the order execution APIs where I hit that 97% latency improvement — ZGC would've been worth evaluating there.

**Q: What is a memory leak in Java? Give a real example.**
Answer: When objects are reachable (referenced) but not needed. Common causes: static collections holding references, listeners not deregistered, ThreadLocal not removed. At JM Financial: if we had added customer sessions to a static Map and never removed on logout — classic leak. Detect with: jmap, heap dump + Eclipse MAT, or Grafana JVM metrics (heap grows monotonically).

**Q: What is the Java Memory Model (JMM)?**
Answer: Defines how threads interact through memory. Key guarantees: volatile = visibility (no caching) + happens-before. synchronized = mutual exclusion + happens-before. Without proper synchronization, threads can see stale values. Example: my rate limiter used AtomicInteger for the counter — the atomic class uses CAS operations that have built-in happens-before guarantees.

**Q: Explain String pool and intern().**
Answer: JVM maintains a pool of String literals in Metaspace. `"hello" == "hello"` is true because both point to same pool entry. `new String("hello")` creates a heap object. `.intern()` adds to pool and returns reference. Never use `==` for String comparison — use `.equals()`.

---

### Java Concurrency

**Q: Explain happens-before relationship.**
Answer: JMM guarantee that actions in one thread are visible to another. Established by: monitor unlock/lock, volatile write/read, Thread.start()/join(), object construction. Without happens-before: compiler/CPU can reorder operations, threads see stale values.

**Q: synchronized vs ReentrantLock vs volatile — when to use each?**
Answer:
- volatile: one writer, many readers, simple visibility (no compound actions)
- synchronized: mutual exclusion for compound operations, built-in condition (wait/notify)
- ReentrantLock: same as synchronized but with tryLock(), fairness, multiple conditions, interruptible acquisition

**Q: What is a deadlock? How did you prevent it in your rate limiter?**
Answer: Two threads each hold a lock the other needs. Prevention: lock ordering (always acquire in same order), timeout-based tryLock, use atomic operations instead of locks. My sliding window rate limiter used Redis+Lua — Lua executes atomically on Redis, so no distributed deadlock possible. The in-memory version uses a single Mutex per client (no multi-lock).

**Q: Explain CompletableFuture and how you'd use it for parallel API calls.**
```java
CompletableFuture<UserProfile> userFuture = 
    CompletableFuture.supplyAsync(() -> userService.get(userId));
CompletableFuture<Portfolio> portfolioFuture = 
    CompletableFuture.supplyAsync(() -> portfolioService.get(userId));

// Run both in parallel, combine
CompletableFuture<DashboardData> dashboard = userFuture
    .thenCombine(portfolioFuture, (user, portfolio) -> 
        new DashboardData(user, portfolio));

// With timeout
DashboardData data = dashboard
    .orTimeout(2, TimeUnit.SECONDS)
    .exceptionally(ex -> DashboardData.empty())
    .get();
```

---

### Spring Boot Internals

**Q: How does Spring Boot autoconfiguration work?**
Answer: spring.factories (pre-3.x) or META-INF/spring/org.springframework.boot.autoconfigure.AutoConfiguration.imports lists all autoconfiguration classes. Each class has @Conditional annotations (e.g., @ConditionalOnClass, @ConditionalOnMissingBean) that gate whether the bean is created. When you add spring-boot-starter-data-redis, RedisAutoConfiguration is on the classpath — it creates a RedisTemplate only if no existing RedisTemplate bean exists.

**Q: Explain @Transactional isolation levels and when you'd change them.**
Answer:
- READ_UNCOMMITTED: dirty reads allowed (never use in fintech)
- READ_COMMITTED (PostgreSQL default): no dirty reads, but non-repeatable reads
- REPEATABLE_READ (MySQL default): no dirty reads, no non-repeatable reads, but phantom reads
- SERIALIZABLE: full isolation, no anomalies — use for financial reconciliation where consistency is critical

At JM Financial BOD batch: I'd use REPEATABLE_READ — reading holdings multiple times in a batch should be consistent. For the rate limiter: Redis handles atomicity, so Spring transaction isn't involved.

**Q: How does AOP work in Spring? Explain proxy mechanism.**
Answer: Spring AOP creates a proxy (JDK dynamic proxy for interfaces, CGLIB subclass for concrete classes) that wraps the target bean. When you call a method, it goes through the proxy which executes advice (before, after, around) and then delegates to the real object. This is why self-invocation (@Transactional calling another @Transactional in the same class) doesn't work — you're calling `this` (the real object), not the proxy.

**Q: What happens if an @Async method throws an exception?**
Answer: The exception is NOT propagated to the caller (async methods return void or Future). It goes to the AsyncUncaughtExceptionHandler. Always configure one in production, or return a CompletableFuture and handle the exception there.

---

## Go Concurrency Questions (Asked at Go-focused companies: Zepto, Meesho)

**Q: What is a goroutine leak? Show me one.**
```go
// Leak: goroutine blocks on channel receive, nothing sends
func leak() {
    ch := make(chan int)
    go func() {
        val := <-ch  // will block forever
        fmt.Println(val)
    }()
    // ch goes out of scope, goroutine stuck in memory
}
```
Detection: `runtime.NumGoroutine()` trending up, or pprof goroutine dump.
Fix: Use context with cancellation, or buffered channel with select.

**Q: When would you use a buffered vs unbuffered channel?**
Answer: Unbuffered = synchronous rendezvous, sender blocks until receiver is ready — good for synchronization, harder to leak goroutines. Buffered = decouples sender from receiver up to buffer size, good for producer-consumer where rates differ temporarily. Don't use buffered channels to "hide" goroutine leaks — find the root cause.

**Q: Explain select statement with a real use case.**
```go
// Pattern: service call with timeout + cancellation
func callWithTimeout(ctx context.Context, req Request) (Response, error) {
    resultCh := make(chan Response, 1)
    errCh := make(chan error, 1)
    
    go func() {
        resp, err := expensiveCall(req)
        if err != nil {
            errCh <- err
            return
        }
        resultCh <- resp
    }()
    
    select {
    case resp := <-resultCh:
        return resp, nil
    case err := <-errCh:
        return Response{}, err
    case <-ctx.Done():
        return Response{}, ctx.Err()  // timeout or cancellation
    }
}
```

**Q: What is the difference between sync.Mutex and sync.RWMutex?**
Answer: Mutex: exclusive lock — only one goroutine can hold it (read or write). RWMutex: allows multiple concurrent readers OR one writer. Use RWMutex when reads >> writes (e.g., a configuration cache read thousands of times per second but updated rarely). My Redis-backed rate limiter: the Redis operations are atomic so no Go-level mutex needed. In-memory: one mutex per client.

**Q: How does the Go scheduler work (M:N model)?**
Answer: G (goroutines) scheduled onto M (OS threads) via P (processors). GOMAXPROCS determines P count (default = CPU cores). Each P has a local run queue of goroutines. When a goroutine blocks on I/O, the M is released to run other goroutines. This is why you can have 100K goroutines on 8 threads — I/O-bound goroutines don't hold threads. Context switch is user-space (~100ns vs kernel thread ~10µs).

---

## System Design Questions (2 YOE Level)

**Q: Design a rate limiter**
Your answer: "I've actually built this at JM Financial. Let me walk you through the production implementation first, then we can scale it up..."
[Use your Redis+Lua implementation as the starting point, then discuss: token bucket for smoother distribution, distributed challenges, Redis Cluster for scale]

**Q: Design a URL shortener (like bit.ly)**
Key points: hash function (base62, 7 chars = 62^7 = 3.5T URLs), redirect service (cache hot URLs in Redis, 301 vs 302), analytics (Kafka event stream → Flink → data warehouse), custom aliases, expiry

**Q: Design a notification system**
Directly from your JM Financial work. Scale it: 10M users, multi-channel, priority queue, rate limiting per user, template system, analytics. Your Kafka order-confirmation flow is the prototype.

**Q: Design a leaderboard (real-time top K)**
Redis Sorted Set (ZSET): O(log N) update, O(log N + K) for top K. For global leaderboard of 100M users: shard by user range, aggregate top K from each shard. For weekly reset: use sorted set per week, atomic swap at week boundary.

---

## Behavioral Questions (STAR Format)

**Q: Tell me about a time you improved system performance.**
Answer: "At JM Financial, I noticed our app-init API — the critical endpoint users hit on app launch — was degrading from 800ms to over 2 seconds during market-open spike (9:00-9:30 AM IST). I profiled the endpoint using Grafana + Loki and found two issues: a chatty N+1 query pattern fetching user holdings, and an undersized HikariCP connection pool causing queue starvation under load. I rewrote the query with a JOIN and batch fetch, and tuned the connection pool. Result: 20-30ms response time, 97% reduction. This directly reduced customer lockouts during the highest-stakes window of the trading day."

**Q: Tell me about a time you handled a production outage.**
Answer: "During high-volatility trading hours, our order confirmation service started silently dropping Kafka events — customers' trade confirmations weren't appearing. I opened Grafana, checked consumer group lag (spiking), then correlated with Loki logs. Found the consumer was timing out processing large batches — max.poll.interval.ms was being exceeded, causing rebalances that interrupted batch commits. I pushed a hotfix: increased the timeout and reduced max.poll.records to smaller batches. Deployed in 5 minutes, consumer lag normalized within 2 minutes. Total customer impact: ~8 minutes."

**Q: Why do you want to leave JM Financial?**
Answer: "JM Financial gave me an exceptional foundation — I've owned production systems serving 500K users, made real technical decisions under pressure, and built everything from rate limiters to Kafka pipelines. What I'm looking for now is a larger scope: companies where Go is a first-class language, where the infrastructure problems are harder, and where I can grow toward Staff Engineer. [Company]'s distributed systems work is exactly that next level."

---

## Resume Deep-Dive Questions (They Will Ask These)

**Q: "Walk me through your rate limiter. Why Redis + Lua?"**
Answer framework:
1. Problem: distributed rate limiting across 15+ microservice instances. Separate counters per instance don't work.
2. Algorithm: sliding window — more accurate than fixed window (no edge-case burst at window boundary), less memory than sliding window log.
3. Redis: single-threaded, operations are naturally atomic for single commands. For multi-step operations (read count → check → increment), need Lua.
4. Lua: Redis EVAL executes Lua atomically as a single unit. No race condition between the check and the increment. Alternative (MULTI/EXEC) would require optimistic locking and retry logic.
5. Trade-offs: Redis SPOF — mitigated with Redis Sentinel/Cluster. Lua adds ~0.5ms — acceptable for rate limiting.

**Q: "Your BOD batch went from 40 min to 8 min. What specifically did you change?"**
Answer framework:
1. Profiling: identified single-threaded sequential processing of 3-6M records
2. Chunk partitioning: split records into N chunks (N = available CPU cores * 2)
3. ThreadPoolExecutor: fixed thread pool processing chunks in parallel
4. Database: batch reads (IN clause with chunk IDs) instead of per-row queries
5. Write optimization: JDBC batch insert instead of individual inserts
6. Memory: streaming processing (don't load 6M records into heap — process in chunks)
Numbers: 4-core machine, chunks of 50K records, 8 threads → ~5x speedup (80% reduction)

**Q: "You mention 15+ microservices with 'select high-throughput services in Go'. Which ones? Why Go?"**
Be specific here — which services did you write in Go? What made them high-throughput?
Typical answer: "The market data feed service and the rate limiter were in Go. The market data service broadcasts real-time price updates to WebSocket clients — at market open, this is a high fan-out, high-throughput scenario where Go's goroutine model (one goroutine per WebSocket connection, very low memory overhead) outperforms Java threads."

---

## Questions TO ASK Interviewers

Always ask these — they signal seriousness and cultural fit:

1. "What does the on-call rotation look like for this team? What was the last production incident?"
2. "How do you make technology decisions — is there a tech spec process, or is it more ad-hoc?"
3. "What's the Go/Java split in your backend? Are new services being written in Go?"
4. "What would success look like for this role in the first 6 months?"
5. "What are the biggest technical challenges the team is working on right now?"
