# Go Learning Path — From Java Dev to Production Go Engineer

**Goal:** Go as a genuine second primary language by Week 8. Production-quality Go by Week 12.

---

## Resources (In Order — Don't Skip Around)

### Books
1. **"The Go Programming Language"** (Donovan & Kernighan) — THE bible. Read first.
   - Ch 1-4: Language fundamentals
   - Ch 5-6: Functions, methods
   - Ch 7: Interfaces (most important chapter)
   - Ch 8-9: Goroutines, concurrency
   - Ch 11: Testing
   
2. **"100 Go Mistakes and How to Avoid Them"** (Teiva Harsanyi) — Read after TGL. 
   Mistakes #1-20: Code organization
   Mistakes #56-68: Concurrency (most interview-relevant)
   Mistakes #75-100: Standard library

3. **"Go in Action"** (Kennedy, Ketelsen, Martin) — Practical, project-based. Read alongside TGL.

### Online Resources
- Go Tour: https://tour.golang.org (do FIRST — Week 1 Day 1)
- Go Playground: https://play.golang.org (test snippets instantly)
- Go Blog: https://go.dev/blog (authoritative, high quality)
- Effective Go: https://go.dev/doc/effective_go (style guide from Go team)
- Go Standard Library: https://pkg.go.dev/std (bookmark this)

### GitHub Repos to Study
- https://github.com/golang/go — stdlib source (read io, net/http, sync packages)
- https://github.com/uber-go/guide — Uber's Go style guide
- https://github.com/avelino/awesome-go — curated library list

---

## Week-by-Week Go Progression

### Week 1: Language Fundamentals
Topics: variables, types, functions, structs, methods, interfaces, slices, maps, errors, packages
- Key insight: Go is not Java. No classes, no inheritance, no null pointer exceptions by design.
- Must understand: interface satisfaction is implicit. If your type has the methods, it satisfies the interface.
- Write: 3 programs from scratch (not copy-paste)

### Week 2: Concurrency (THE Go Killer Feature)
Topics: goroutines, channels (buffered/unbuffered), select, sync.WaitGroup, sync.Mutex, context
```go
// The canonical worker pool pattern — memorize this
func workerPool(ctx context.Context, jobs <-chan Job, numWorkers int) <-chan Result {
    results := make(chan Result, numWorkers)
    var wg sync.WaitGroup
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                select {
                case results <- process(job):
                case <-ctx.Done():
                    return
                }
            }
        }()
    }
    go func() {
        wg.Wait()
        close(results)
    }()
    return results
}
```

### Week 3: HTTP + Database
Topics: net/http server, handlers, middleware, database/sql, transactions, context propagation
```go
// Middleware pattern — know this cold
type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
    for i := len(middlewares) - 1; i >= 0; i-- {
        h = middlewares[i](h)
    }
    return h
}

// Usage
handler := Chain(mux,
    loggingMiddleware,
    authMiddleware,
    recoveryMiddleware,
)
```

### Week 4: Production Patterns
Topics: graceful shutdown, pprof profiling, benchmarks, structured logging (slog), metrics
```go
// Graceful shutdown — every production Go service needs this
func run(ctx context.Context) error {
    srv := &http.Server{Addr: ":8080"}
    
    go func() {
        <-ctx.Done()
        shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()
        srv.Shutdown(shutdownCtx)
    }()
    
    if err := srv.ListenAndServe(); err != http.ErrServerClosed {
        return err
    }
    return nil
}
```

---

## Java → Go Translation Guide

| Java Concept | Go Equivalent |
|-------------|---------------|
| class | struct + methods |
| interface | interface (implicit) |
| extends | embedding |
| implements | automatic (structural typing) |
| null | nil (only for pointers, slices, maps, channels, functions, interfaces) |
| throws Exception | return error |
| try/catch | if err != nil |
| synchronized | sync.Mutex or channel |
| ThreadPoolExecutor | goroutine pool with channel |
| CompletableFuture | channel or goroutine |
| Optional<T> | pointer *T or (T, bool) return |
| ArrayList | slice []T |
| HashMap | map[K]V |
| final | const or convention |
| static | package-level functions/vars |
| @Autowired | constructor injection (manual in Go) |

---

## Go Programs to Write (Progressive)

1. **Week 1:** `hello_interfaces.go` — Animal interface, Dog/Cat implementations
2. **Week 1:** `custom_errors.go` — Custom error types with wrapping
3. **Week 2:** `goroutine_basics.go` — 100 goroutines with WaitGroup
4. **Week 2:** `channel_pipeline.go` — Generate → Transform → Collect pipeline
5. **Week 2:** `worker_pool.go` — Fixed worker pool processing jobs
6. **Week 3:** `http_server.go` — Server with middleware chain, health endpoint
7. **Week 3:** `db_repository.go` — CRUD repository with connection pool
8. **Week 4:** `ratelimiter_service.go` — Full observable rate limiter service
9. **Week 4:** `kafka_consumer.go` — Kafka consumer with manual offset commit
10. **Week 8:** Full microservice — order-service with REST API, Kafka pub, Redis cache, Prometheus metrics

---

## Critical Concepts for Go Interviews

### Goroutine Leak — Interviewers love this
```go
// LEAK: nobody closes the channel, goroutine blocks forever
func leak() {
    ch := make(chan int)
    go func() {
        val := <-ch  // blocks forever
        fmt.Println(val)
    }()
    // function returns, goroutine is still running
}

// FIX: use context for cancellation
func noLeak(ctx context.Context) {
    ch := make(chan int, 1)
    go func() {
        select {
        case val := <-ch:
            fmt.Println(val)
        case <-ctx.Done():
            return  // goroutine exits cleanly
        }
    }()
}
```

### Race Condition — go test -race catches it
```go
var counter int

func increment() {
    counter++  // NOT thread-safe — race condition
}

// Fix: atomic
var counter atomic.Int64
func increment() {
    counter.Add(1)
}

// Or mutex
var (
    mu      sync.Mutex
    counter int
)
func increment() {
    mu.Lock()
    defer mu.Unlock()
    counter++
}
```

### Context — propagation is critical in Go services
```go
// Context carries: deadlines, cancellation, request-scoped values
// Rule: always accept ctx as FIRST parameter
func FetchUser(ctx context.Context, id string) (*User, error) {
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    // If context is cancelled, this HTTP call is cancelled too
    resp, err := http.DefaultClient.Do(req)
    ...
}

// In your JM Financial Kafka consumer: context propagation for graceful shutdown
// is the Go equivalent of your Java service lifecycle management
```
