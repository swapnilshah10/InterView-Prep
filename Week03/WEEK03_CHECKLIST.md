# Week 03 Checklist — Go HTTP Servers + Graphs + System Design Intro
**Dates:** 2026-06-22 to 2026-06-28
**Theme:** Build real Go HTTP services. Graphs for interviews. Start system design foundations.

---

## Weekly Goals
- [ ] Build a working HTTP server in Go with middleware chain
- [ ] Master BFS/DFS graph traversal + topological sort
- [ ] Understand CAP theorem, consistency models, replication
- [ ] Start "Designing Data-Intensive Applications" (DDIA) — Chapter 1-2
- [ ] GCP: Complete "Google Cloud Fundamentals: Core Infrastructure" (Coursera — free audit)

---

## Day-by-Day Plan

| Day | DSA (1h) | Go (1h) | SD/Cloud (30min) |
|-----|----------|---------|-----------------|
| Mon | Graphs: Number of Islands, Clone Graph | net/http server, handlers, ServeMux | DDIA Ch 1: Reliability, Scalability, Maintainability |
| Tue | Graphs: Course Schedule (topological sort) | Middleware: logging, auth, recovery | DDIA Ch 2: Data Models |
| Wed | Graphs: Word Ladder (BFS shortest path) | database/sql, prepared statements, transactions | CAP Theorem deep dive |
| Thu | Graphs: Pacific Atlantic Water Flow | sqlx or pgx driver, connection pooling | Replication: leader-follower, multi-leader |
| Fri | Graphs: Alien Dictionary (topological) | Unit testing in Go: testing package, table tests | Partitioning/sharding strategies |
| Sat | Graph review + Number of Connected Components | Build REST API: CRUD for /orders endpoint | GCP: Compute Engine, Cloud Run, GKE overview |
| Sun | Redo 3 graph problems | Add middleware to REST API | Plan Week 04 |

---

## LeetCode Problems This Week

### Graphs
- [ ] #200 Number of Islands — BFS/DFS on grid (UNIVERSAL — asked everywhere)
- [ ] #133 Clone Graph — DFS with hashmap
- [ ] #207 Course Schedule — detect cycle in directed graph
- [ ] #210 Course Schedule II — topological sort (Kahn's algorithm)
- [ ] #127 Word Ladder — BFS shortest path (Hard — asked at Groww)
- [ ] #417 Pacific Atlantic Water Flow — reverse DFS
- [ ] #269 Alien Dictionary — topological sort on strings (Hard)
- [ ] #547 Number of Provinces — Union-Find
- [ ] #684 Redundant Connection — Union-Find cycle detection
- [ ] #743 Network Delay Time — Dijkstra

---

## Go HTTP Server to Build

### Minimal Production-Ready HTTP Server
```go
// cmd/server/main.go
package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
)

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/health", healthHandler)
    mux.HandleFunc("/orders", ordersHandler)

    // Wrap with middleware
    handler := loggingMiddleware(recoveryMiddleware(mux))

    srv := &http.Server{
        Addr:         ":8080",
        Handler:      handler,
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Graceful shutdown — critical for production
    go func() {
        if err := srv.ListenAndServe(); err != http.ErrServerClosed {
            log.Fatalf("server error: %v", err)
        }
    }()
    log.Println("Server started on :8080")

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        log.Fatalf("shutdown error: %v", err)
    }
    log.Println("Server stopped gracefully")
}
```

---

## Cloud Learning Track — Week 03 Start

### GCP Priority (your current stack — leverage it)
Resources:
- "Google Cloud Fundamentals: Core Infrastructure" — Coursera (free audit)
- GCP Documentation: Cloud Run, GKE, Pub/Sub, Cloud SQL
- Your existing GCP experience at JM Financial is a talking point — expand it

### Core GCP Services to Know for Interviews
| Service | AWS Equivalent | When to Use |
|---------|---------------|-------------|
| Cloud Run | Lambda/Fargate | Stateless containers, auto-scale to zero |
| GKE | EKS | Orchestrated containers, long-running services |
| Cloud SQL | RDS | Managed MySQL/Postgres |
| Memorystore | ElastiCache | Managed Redis |
| Pub/Sub | SQS/SNS | Event streaming (like Kafka) |
| Cloud Storage | S3 | Object storage |
| Cloud Spanner | Aurora | Globally distributed SQL |

---

## End-of-Week Self-Check
- [ ] Go HTTP server running with middleware?
- [ ] Number of Islands solved in Go?
- [ ] Can explain CAP theorem with fintech examples?
- [ ] Know difference between horizontal and vertical partitioning?
- [ ] Started GCP fundamentals course?
