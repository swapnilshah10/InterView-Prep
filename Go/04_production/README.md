# Go Production Patterns — Week 4 Guide

## What "Production-Ready" Means in Go

A production Go service must have:
1. Graceful shutdown (no dropped requests on deploy)
2. Structured logging with trace IDs
3. Prometheus metrics (latency histograms, error rates)
4. Health check endpoint
5. Connection pool tuning
6. pprof endpoint (debug only, behind auth)
7. Context propagation throughout
8. Panic recovery middleware

---

## Graceful Shutdown (Non-Negotiable)

```go
package main

import (
    "context"
    "log/slog"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
)

func main() {
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

    mux := http.NewServeMux()
    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"status":"ok"}`))
    })

    srv := &http.Server{
        Addr:         ":8080",
        Handler:      mux,
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  120 * time.Second,
    }

    // Start server in goroutine
    go func() {
        logger.Info("server starting", "addr", srv.Addr)
        if err := srv.ListenAndServe(); err != http.ErrServerClosed {
            logger.Error("server error", "err", err)
            os.Exit(1)
        }
    }()

    // Wait for OS signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    sig := <-quit
    logger.Info("shutdown signal received", "signal", sig.String())

    // Graceful shutdown: give in-flight requests 30s to complete
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        logger.Error("shutdown error", "err", err)
    }
    logger.Info("server stopped")
}
```

---

## Structured Logging (slog — Go 1.21+)

```go
// Setup once at startup
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelInfo,
}))
slog.SetDefault(logger)

// Usage — structured fields, not printf strings
slog.Info("order created",
    "order_id", orderID,
    "user_id", userID,
    "amount", amount,
    "latency_ms", elapsed.Milliseconds(),
)

// In a request handler — add request context
func handler(w http.ResponseWriter, r *http.Request) {
    reqLogger := slog.With(
        "trace_id", r.Header.Get("X-Trace-ID"),
        "method", r.Method,
        "path", r.URL.Path,
    )
    reqLogger.Info("request received")
    // ... handle ...
    reqLogger.Info("request completed", "status", 200, "latency_ms", 45)
}
```

---

## Prometheus Metrics

```go
import "github.com/prometheus/client_golang/prometheus"

var (
    httpRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total HTTP requests",
        },
        []string{"method", "path", "status"},
    )

    httpRequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request duration",
            Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
        },
        []string{"method", "path"},
    )
)

func init() {
    prometheus.MustRegister(httpRequestsTotal, httpRequestDuration)
}

// Middleware
func metricsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        rw := &statusRecorder{ResponseWriter: w, status: 200}
        next.ServeHTTP(rw, r)
        duration := time.Since(start).Seconds()

        httpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, 
            strconv.Itoa(rw.status)).Inc()
        httpRequestDuration.WithLabelValues(r.Method, r.URL.Path).
            Observe(duration)
    })
}
```

---

## Database Connection Pool

```go
import "database/sql"

func setupDB(dsn string) (*sql.DB, error) {
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        return nil, err
    }

    // Critical settings — tune based on load testing
    db.SetMaxOpenConns(25)                  // max concurrent DB connections
    db.SetMaxIdleConns(25)                  // keep idle connections open (= MaxOpen)
    db.SetConnMaxLifetime(5 * time.Minute)  // rotate connections (prevents stale)
    db.SetConnMaxIdleTime(5 * time.Minute)  // release idle connections

    // Verify connection
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := db.PingContext(ctx); err != nil {
        return nil, fmt.Errorf("db ping failed: %w", err)
    }

    return db, nil
}
```

**Interview talking point:** "At JM Financial I tuned HikariCP for our Spring Boot services — SetMaxOpenConns in Go is the equivalent of maximumPoolSize. I know not to set MaxIdleConns < MaxOpenConns because that causes unnecessary connection cycling."

---

## pprof Profiling in Production

```go
import (
    _ "net/http/pprof"  // blank import registers handlers
)

// Add to your admin/debug server (NOT the main server — security risk)
debugMux := http.NewServeMux()
debugMux.Handle("/debug/pprof/", http.DefaultServeMux)

go http.ListenAndServe("localhost:6060", debugMux)
// Only accessible from localhost — not exposed externally
```

### Usage
```bash
# CPU profile (30 seconds)
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# Memory heap
go tool pprof http://localhost:6060/debug/pprof/heap

# Goroutine dump (check for leaks)
curl http://localhost:6060/debug/pprof/goroutine?debug=1

# In pprof interactive mode:
(pprof) top10        # top 10 CPU consumers
(pprof) web          # flame graph in browser (needs graphviz)
(pprof) list FuncName  # show source with annotations
```

---

## Benchmarks

```go
// bench_test.go
func BenchmarkRateLimiter(b *testing.B) {
    rl := NewRateLimiter(1000, time.Second)

    b.ResetTimer()  // exclude setup time
    b.RunParallel(func(pb *testing.PB) {
        i := 0
        for pb.Next() {
            rl.Allow(fmt.Sprintf("client:%d", i%100))
            i++
        }
    })
}

// Run:
// go test -bench=BenchmarkRateLimiter -benchmem -count=3 -benchtime=10s
// Output:
// BenchmarkRateLimiter-8   1234567   945 ns/op   64 B/op   2 allocs/op
```

**What interviewers want:** "I measured my rate limiter at ~945ns per Allow() call under concurrent load. That's well under our 5ms budget."
