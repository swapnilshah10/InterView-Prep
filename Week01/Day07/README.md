# Week 01 Day 07 — Review + First Go Program (Rate Limiter Stub)
**Date:** 2026-06-14 (Sunday) — Extended session
**Time Budget:** 4.5 hours

---

## Schedule
| Time | Activity |
|------|----------|
| 0:00 - 1:30 | DSA: Redo 3 problems without hints. Timed. |
| 1:30 - 3:30 | Go: Build sliding-window rate limiter in Go |
| 3:30 - 4:00 | Week review + checklist audit |
| 4:00 - 4:30 | Plan Week 02 |

---

## DSA Review (1.5 hours)
Redo these WITHOUT looking at your notes. Time yourself.
- [ ] Two Sum — target: < 5 min
- [ ] Longest Substring Without Repeating — target: < 10 min
- [ ] 3Sum — target: < 15 min

If you can't do any of these in time, mark them for re-study before Week 05 mock interviews.

---

## Go Project: Sliding Window Rate Limiter (2 hours)
**This directly maps to your resume bullet: "Engineered a thread-safe sliding-window rate limiter using Redis + Lua"**
**In interviews, you'll be asked to code a simplified version. Here's the Go implementation.**

Create `Go/projects/ratelimiter/main.go`:

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

// SlidingWindowRateLimiter — in-memory version (no Redis)
// Interview version: demonstrate the algorithm
type SlidingWindowRateLimiter struct {
    mu       sync.Mutex
    windows  map[string][]time.Time // clientID -> request timestamps
    limit    int                    // max requests per window
    window   time.Duration          // window size
}

func NewRateLimiter(limit int, window time.Duration) *SlidingWindowRateLimiter {
    return &SlidingWindowRateLimiter{
        windows: make(map[string][]time.Time),
        limit:   limit,
        window:  window,
    }
}

func (rl *SlidingWindowRateLimiter) Allow(clientID string) bool {
    rl.mu.Lock()
    defer rl.mu.Unlock()

    now := time.Now()
    windowStart := now.Add(-rl.window)

    // Get existing timestamps for this client
    timestamps := rl.windows[clientID]

    // Remove timestamps outside the window (slide the window)
    valid := timestamps[:0]
    for _, t := range timestamps {
        if t.After(windowStart) {
            valid = append(valid, t)
        }
    }

    // Check if limit exceeded
    if len(valid) >= rl.limit {
        rl.windows[clientID] = valid
        return false
    }

    // Allow and record this request
    rl.windows[clientID] = append(valid, now)
    return true
}

func main() {
    // 5 requests per 10 seconds
    rl := NewRateLimiter(5, 10*time.Second)

    clientID := "user:swapnil"
    for i := 0; i < 8; i++ {
        allowed := rl.Allow(clientID)
        fmt.Printf("Request %d: allowed=%v\n", i+1, allowed)
        time.Sleep(500 * time.Millisecond)
    }
}
```

**What to say in interviews:**
"At JM Financial, I implemented this using Redis + Lua scripts for atomic operations across distributed microservice instances. The in-memory version uses a mutex, but in production you need the atomicity guarantee — Redis EVAL executes Lua as a single atomic transaction, which eliminates the race condition between reading the count and incrementing it."

**Follow-up questions you'll get:**
1. "Why Lua and not a Redis transaction (MULTI/EXEC)?" — Lua is atomic server-side. MULTI/EXEC can fail if watched key changes (optimistic locking). Lua never sees partial state.
2. "How would you handle this at 10M requests/second?" — Shard by clientID hash, use Redis Cluster, consider token bucket instead (lower memory per client).
3. "What's the difference between fixed window, sliding window, and token bucket?"

---

## Week Review Checklist
- [ ] All 12 LeetCode problems solved?
- [ ] Go Tour: Basics + Methods/Interfaces completed?
- [ ] 3 Go programs written from scratch?
- [ ] Can explain Go interfaces vs Java interfaces?
- [ ] Rate limiter compiles and runs?
- [ ] 5 company JDs saved in tracker?

## Week 02 Preview
- DSA: Binary Trees (BFS/DFS, diameter, path sum) — Razorpay phone screen staple
- Go: Goroutines and channels — the most important Go feature for interviews
- First system design concept: caching strategies (directly relates to your Redis work)
