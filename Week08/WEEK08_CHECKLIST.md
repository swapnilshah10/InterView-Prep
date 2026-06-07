# Week 08 — First Mock Interview Week + Backtracking
**Dates:** 2026-07-27 to 2026-08-02
**Theme:** Stop studying. Start performing. Mock interviews every day.

---

## Weekly Goals
- [ ] Complete 5 full mock interview sessions (coding + system design)
- [ ] Solve 8 backtracking problems
- [ ] System Design: Design a trading order book
- [ ] Complete Go project: full observable microservice
- [ ] Referral outreach: reach out to 10 people at target companies on LinkedIn
- [ ] Submit 7 applications

---

## Mock Interview Schedule

| Day | Mock Type | Duration | Platform |
|-----|-----------|----------|---------|
| Mon | DSA only — 2 problems, 45 min | 45 min | Pramp.com or with a friend |
| Tue | System Design: Design Razorpay payment gateway | 45 min | Self (write on paper/Excalidraw) |
| Wed | DSA + Behavioral | 60 min | Interviewing.io (free trial) |
| Thu | System Design: Design BlinkX trading platform | 45 min | Self — time yourself strictly |
| Fri | Full loop: DSA + System Design + Behavioral | 90 min | Pramp |
| Sat | Review all mock feedback. Fix weak areas. | 2h | — |
| Sun | Redo worst-performing problem. Submit applications. | — | — |

---

## Backtracking Problems

Backtracking template:
```go
func backtrack(path []int, choices []int) {
    if isComplete(path) {
        result = append(result, append([]int{}, path...))
        return
    }
    for _, choice := range choices {
        if isValid(choice, path) {
            path = append(path, choice)
            backtrack(path, nextChoices(choices, choice))
            path = path[:len(path)-1]  // undo
        }
    }
}
```

### Problems
- [ ] #78 Subsets — generate all subsets
- [ ] #77 Combinations
- [ ] #46 Permutations
- [ ] #39 Combination Sum — unlimited use
- [ ] #40 Combination Sum II — no duplicates
- [ ] #79 Word Search — DFS on grid (asked at Zepto/Meesho)
- [ ] #131 Palindrome Partitioning
- [ ] #51 N-Queens (Hard — asked at CRED, Google)

---

## System Design: Trading Order Book

**This is your most powerful system design — it's literally what BlinkX does.**

Requirements:
- Match buy/sell orders in real-time
- Price-time priority (FIFO at same price)
- 100K orders/second peak
- Sub-millisecond matching latency
- Persistent order history

Design:
1. Order Book data structure: sorted map (price → queue of orders)
   - Buy side: max heap (highest price first)
   - Sell side: min heap (lowest price first)
2. Matching engine: single-threaded (no locks needed for matching), separate from I/O
3. Storage: orders in Kafka (source of truth), Redis for live book state, MySQL for history
4. Market data feed: Kafka topic → WebSocket server → clients
5. Your talking point: "At JM Financial I worked with the Zerodha Kite Connect API and Dhan SDK — I've seen the consumer side of order execution systems."

---

## LinkedIn Referral Outreach Template

Message to send to engineers at target companies:
```
Hi [Name],

I'm a backend engineer (2 YOE) at JM Financial, where I've built trading 
microservices for BlinkX (500K+ DAU) in Java/Spring Boot and Go. I noticed 
[Company] is hiring for backend roles and I'm very interested.

Would you be open to a quick 10-min chat about the engineering culture there? 
I'd especially love to hear about the Go/Java split in your backend stack.

Either way, happy to share what I know about fintech infra if useful to you.

Thanks,
Swapnil
```

**Target people:** Engineers with 2-4 YOE at your target companies. They're close to your level, more likely to respond, and often can refer.

---

## End-of-Week Self-Check
- [ ] 5 mock interviews done?
- [ ] N-Queens solved (even if took hints)?
- [ ] Order book design written up?
- [ ] 10 LinkedIn outreach messages sent?
- [ ] 7 applications submitted?
