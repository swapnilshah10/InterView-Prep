# Go Concurrency — Week 2 Guide

## The Mental Model Shift from Java
Java: threads are expensive (1-2MB stack). Use thread pools. Minimize threads.
Go: goroutines are cheap (2KB stack, grows as needed). Use freely. One goroutine per connection is fine.

## Core Programs to Write This Week

### 1. goroutine_basics.go
```go
package main

import (
    "fmt"
    "runtime"
    "sync"
    "time"
)

func main() {
    fmt.Printf("Goroutines before: %d\n", runtime.NumGoroutine())

    var wg sync.WaitGroup
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            // Simulate work
            time.Sleep(10 * time.Millisecond)
            if id%100 == 0 {
                fmt.Printf("Goroutine %d done, total running: %d\n", 
                    id, runtime.NumGoroutine())
            }
        }(i)
    }
    wg.Wait()
    fmt.Printf("Goroutines after: %d\n", runtime.NumGoroutine())
}
// 1000 goroutines use ~2MB total. 1000 Java threads = ~1-2GB.
```

### 2. channel_pipeline.go
```go
package main

import "fmt"

// Pipeline: generate squares of numbers
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for _, n := range nums {
            out <- n
        }
    }()
    return out
}

func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            out <- n * n
        }
    }()
    return out
}

func main() {
    // Set up the pipeline
    c := generate(2, 3, 4, 5)
    out := square(square(c))  // chain stages

    for v := range out {
        fmt.Println(v)  // 16, 81, 256, 625
    }
}
```

### 3. worker_pool.go — The most important pattern
```go
package main

import (
    "context"
    "fmt"
    "sync"
    "time"
)

type Job struct {
    ID   int
    Data string
}

type Result struct {
    JobID  int
    Output string
    Err    error
}

func workerPool(ctx context.Context, jobs <-chan Job, numWorkers int) <-chan Result {
    results := make(chan Result, numWorkers)
    var wg sync.WaitGroup

    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            for job := range jobs {
                // Respect context cancellation
                select {
                case <-ctx.Done():
                    return
                default:
                }

                // Process the job
                output, err := processJob(job)
                select {
                case results <- Result{JobID: job.ID, Output: output, Err: err}:
                case <-ctx.Done():
                    return
                }
            }
        }(i)
    }

    // Close results when all workers done
    go func() {
        wg.Wait()
        close(results)
    }()

    return results
}

func processJob(job Job) (string, error) {
    time.Sleep(10 * time.Millisecond) // simulate work
    return fmt.Sprintf("processed: %s", job.Data), nil
}

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // Send 100 jobs
    jobs := make(chan Job, 100)
    go func() {
        defer close(jobs)
        for i := 0; i < 100; i++ {
            jobs <- Job{ID: i, Data: fmt.Sprintf("data-%d", i)}
        }
    }()

    // Process with 10 workers
    results := workerPool(ctx, jobs, 10)

    for result := range results {
        if result.Err != nil {
            fmt.Printf("Job %d failed: %v\n", result.JobID, result.Err)
            continue
        }
        fmt.Printf("Job %d: %s\n", result.JobID, result.Output)
    }
}
```

### 4. concurrent_map.go
```go
package main

import (
    "fmt"
    "sync"
)

// Safe concurrent map using RWMutex
type SafeMap struct {
    mu   sync.RWMutex
    data map[string]interface{}
}

func NewSafeMap() *SafeMap {
    return &SafeMap{data: make(map[string]interface{})}
}

func (m *SafeMap) Set(key string, val interface{}) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.data[key] = val
}

func (m *SafeMap) Get(key string) (interface{}, bool) {
    m.mu.RLock()  // multiple readers allowed simultaneously
    defer m.mu.RUnlock()
    val, ok := m.data[key]
    return val, ok
}

func (m *SafeMap) Delete(key string) {
    m.mu.Lock()
    defer m.mu.Unlock()
    delete(m.data, key)
}

// Alternative: sync.Map (built-in, better for read-heavy workloads)
// Use sync.Map when: reads >> writes, or keys are stable
// Use RWMutex map when: you need Range, or need consistent snapshots
```

## Key Interview Concepts

### Done Channel Pattern (Cancellation)
```go
func doWork(done <-chan struct{}) {
    for {
        select {
        case <-done:
            fmt.Println("cancelled")
            return
        default:
            // do work
        }
    }
}
```

### Semaphore Pattern (Limit Concurrency)
```go
// Limit to 10 concurrent HTTP requests
sem := make(chan struct{}, 10)

for _, url := range urls {
    sem <- struct{}{}  // acquire
    go func(url string) {
        defer func() { <-sem }()  // release
        fetchURL(url)
    }(url)
}
```

### Once Pattern (Singleton Init)
```go
var (
    instance *Database
    once     sync.Once
)

func GetDB() *Database {
    once.Do(func() {
        instance = &Database{} // created exactly once
    })
    return instance
}
```
