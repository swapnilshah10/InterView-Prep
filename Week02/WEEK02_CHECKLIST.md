# Week 02 Checklist — Go Concurrency + Binary Trees
**Dates:** 2026-06-15 to 2026-06-21
**Theme:** Goroutines + channels are Go's killer feature. Binary trees are the #1 DS in coding interviews.

---

## Weekly Goals
- [ ] Understand goroutines vs threads deeply (this is the #1 Go interview topic)
- [ ] Master channel patterns: pipeline, fan-out, fan-in, done channel
- [ ] Solve 10 binary tree problems (BFS + DFS)
- [ ] Read: "The Go Programming Language" Ch 8 (Goroutines and Channels)
- [ ] Read: "100 Go Mistakes" — Mistakes #56-68 (concurrency section)

---

## Day-by-Day Plan

| Day | DSA (1h) | Go (1h) | Reading (30min) |
|-----|----------|---------|-----------------|
| Mon | Trees: Invert Binary Tree, Max Depth | Goroutines: go keyword, scheduler, M:N model | TGL Ch 8 intro |
| Tue | Trees: Level Order Traversal (BFS) | Channels: unbuffered vs buffered, deadlocks | TGL Ch 8 channels |
| Wed | Trees: Validate BST, Lowest Common Ancestor | Select statement, timeout patterns, done channel | TGL Ch 8 select |
| Thu | Trees: Binary Tree Path Sum, Diameter | sync.WaitGroup, sync.Mutex, sync.RWMutex | 100 Go Mistakes #56-60 |
| Fri | Trees: Serialize/Deserialize BT | sync.Once, sync.Map, atomic operations | 100 Go Mistakes #61-68 |
| Sat | Trees: Right Side View, Zigzag traversal + review | Build concurrent URL checker (real program) | Go Blog: pipelines |
| Sun | Redo 3 tree problems timed | Channel pipeline exercise | Plan Week 03 |

---

## LeetCode Problems This Week

### Binary Trees
- [ ] #226 Invert Binary Tree — recursive + iterative
- [ ] #104 Maximum Depth of Binary Tree
- [ ] #102 Binary Tree Level Order Traversal — BFS with queue (VERY common)
- [ ] #98 Validate Binary Search Tree — inorder traversal trick
- [ ] #235 Lowest Common Ancestor of BST
- [ ] #112 Path Sum
- [ ] #543 Diameter of Binary Tree
- [ ] #297 Serialize and Deserialize Binary Tree (Hard — asked at Razorpay/CRED)
- [ ] #199 Binary Tree Right Side View
- [ ] #103 Binary Tree Zigzag Level Order Traversal

---

## Go Concurrency Programs to Write
1. `Go/02_concurrency/goroutine_basics.go` — 100 goroutines, WaitGroup, demonstrate they're cheap
2. `Go/02_concurrency/channel_pipeline.go` — Pipeline: generate → square → print
3. `Go/02_concurrency/concurrent_map.go` — Safe map using mutex vs sync.Map
4. `Go/02_concurrency/worker_pool.go` — Fixed goroutine pool processing jobs from channel

---

## Key Goroutine Concepts for Interviews

### Goroutines vs Threads
- Goroutines start at 2KB stack (threads: 1-2MB)
- Go runtime multiplexes goroutines onto OS threads (M:N scheduling)
- GOMAXPROCS controls number of OS threads for Go code (default = CPU count)
- Context switching is user-space — no kernel call needed

### Common Goroutine Leak (Meesho/Zepto ask this)
```go
// LEAK: goroutine blocks forever on channel nobody reads
func leaky() {
    ch := make(chan int)
    go func() {
        ch <- 1  // blocks forever if nobody reads
    }()
    // function returns, ch goes out of scope, goroutine is stuck
}

// FIX: use buffered channel or context with cancel
func fixed(ctx context.Context) {
    ch := make(chan int, 1)  // buffered — send won't block
    go func() {
        select {
        case ch <- 1:
        case <-ctx.Done():  // bail out if context cancelled
        }
    }()
}
```

---

## End-of-Week Self-Check
- [ ] Can explain goroutine scheduler (M:N model)?
- [ ] Can write a worker pool from memory?
- [ ] Can solve Level Order Traversal in < 10 min?
- [ ] Can explain when to use buffered vs unbuffered channel?
- [ ] Can identify a goroutine leak in a code snippet?
