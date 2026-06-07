# PhonePe / Juspay / Fi Money — Interview Guide

---

## PhonePe

### Company Context
- UPI leader, ~48% market share
- Backend: Java (Spring Boot), Go for high-throughput services
- Scale: 200M+ registered users, peak 500M+ transactions/month
- Tech blog: tech.phonepe.com

### Interview Process (4-5 rounds)
1. Online assessment: 2 DSA problems (45 min), 1 SQL query (medium)
2. Technical Round 1: DSA (trees/graphs, medium-hard)
3. Technical Round 2: System design
4. Technical Round 3: Java/system depth
5. HR: offer discussion

### Commonly Asked Technical Questions (from Glassdoor/Blind)

**DSA:**
- Design LRU Cache (LC 146) — asked very frequently
- Merge K sorted lists (LC 23)
- Find median from data stream (LC 295)
- Word ladder / BFS problems
- DP: coin change, word break

**System Design:**
- Design UPI payment system (their core product — research UPI flow before)
- Design notification system for 200M users
- Design fraud detection
- Design rate limiter

**Java Depth:**
- ConcurrentHashMap internals — how does it differ from HashMap in concurrency?
- ThreadPoolExecutor parameters — what happens when queue is full?
- Spring @Transactional — propagation levels, isolation levels, what happens with exceptions?
- Kafka — how do you ensure exactly-once processing?

**UPI-Specific (must know before interview):**
- UPI flow: NPCI, PSP, beneficiary bank, VPA resolution
- 2-factor authentication (PIN + device binding)
- Mandate payments (recurring UPI)
- UPI Lite (offline payments)

### Key Things PhonePe Values
- Experience with high-throughput, low-latency systems
- Knowledge of payments domain (UPI, IMPS, NEFT)
- Strong distributed systems fundamentals
- Kafka and messaging experience

---

## Juspay

### Company Context
- Payment infrastructure SaaS — powers payments for Amazon, Swiggy, CRED, etc.
- Haskell + Java backend (unique — mention interest in functional programming)
- Deep payments expertise, not a consumer product

### Interview Process (3-4 rounds)
1. Coding round: 2-3 problems (data structures focus)
2. System design: payments-focused
3. Technical depth: concurrency, distributed systems, databases

### Commonly Asked Questions

**Payments-Specific:**
- Design a payment router (route to cheapest/fastest payment gateway)
- How do you handle partial failures in payment flow?
- Idempotency in payment processing — deep dive
- Webhook retry strategy

**System Design:**
- Design checkout flow for e-commerce (select payment method → process → confirm)
- Design merchant dashboard with real-time transaction visibility
- Design payment retry orchestration

**Technical:**
- Distributed transactions without 2PC
- How would you implement a transaction outbox pattern?
- Explain CAP theorem with concrete payment examples

### Juspay Values
- Deep understanding of payments domain
- Functional programming interest (mention if you know any FP concepts)
- Reliability engineering (payments = zero tolerance for data loss)

---

## Fi Money

### Company Context
- Neo-bank (Federal Bank partnership)
- Go-heavy backend
- Strong engineering culture, Zerodha-like thoughtfulness

### Interview Process (4 rounds)
1. Coding: 2 medium DSA problems
2. Go technical round: Go concurrency, idiomatic Go
3. System design
4. Culture/values round (important at Fi)

### Commonly Asked Questions

**Go-Specific (very important for Fi):**
- Write a concurrent rate limiter using channels/goroutines
- Explain goroutine leak — how to detect, how to prevent
- What's the difference between `chan T`, `chan<- T`, `<-chan T`?
- When to use sync.Mutex vs channel?
- How does context.Context propagate cancellation?
- What's the zero value of a channel? (nil — sends/receives block forever)
- Explain the Go memory model briefly.

**System Design:**
- Design a transaction categorization system (ML tagging + rules)
- Design spend analytics (aggregations on transaction history)
- Design budget alerts (notify when spending category exceeds budget)

**Banking Domain:**
- Account aggregation (AA framework — pull bank data with user consent)
- UPI payments via NPCI
- FD/loan product integration

### Sample Go Code Fi Might Ask You to Write
```go
// "Write a pipeline that reads from a channel, processes, and writes to another channel"
func process(ctx context.Context, in <-chan Job) <-chan Result {
    out := make(chan Result, 10)
    go func() {
        defer close(out)
        for {
            select {
            case job, ok := <-in:
                if !ok { return }
                result := doWork(job)
                select {
                case out <- result:
                case <-ctx.Done(): return
                }
            case <-ctx.Done(): return
            }
        }
    }()
    return out
}

// Common mistake: forgetting ctx.Done() in inner select → goroutine leak on cancel
```

### Fi Values
- Write clean, idiomatic Go (not Java-style Go)
- Care about user experience (it's a consumer product)
- Strong opinions about engineering practices

---

## Common Thread Across All Three

**What to prepare specifically for these companies:**

1. **UPI flow** — draw it from memory: User → PhonePe app → NPCI → beneficiary bank. Know IMPS, NEFT, RTGS differences.

2. **Idempotency in payments** — this comes up in every fintech interview. Know your implementation cold.

3. **Distributed transaction patterns** — Saga, outbox, 2PC tradeoffs. Pick one and explain deeply.

4. **Your rate limiter** — Redis + Lua sliding window. Why Lua? Why not MULTI/EXEC? Have this explanation ready.

5. **Go concurrency** — for Fi especially. Goroutine leaks, context propagation, channel patterns.
