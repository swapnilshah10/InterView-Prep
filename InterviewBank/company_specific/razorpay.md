# Razorpay Interview Prep
**Role Target:** Software Engineer 2 — Backend
**Est. CTC:** ₹28-38 LPA
**Stack they use:** Java, Go, Kafka, MySQL, Redis, Kubernetes, GCP

---

## Interview Rounds (5 rounds total, ~3-4 weeks process)

### Round 1: Online Assessment
- Platform: HackerRank or CodeSignal
- 2-3 problems, 90 minutes
- Difficulty: 1 Easy + 2 Medium, sometimes 1 Hard
- Common topics from reports: Arrays, Strings, Two Pointers, Sliding Window

**Problems seen at Razorpay (LeetCode Discuss):**
- Sliding Window Maximum (#239)
- Minimum Window Substring (#76)
- 3Sum (#15)
- Word Search (#79)
- Top K Frequent Elements (#347)

### Round 2: Technical Phone Screen (60 min)
- 1 medium coding problem (~20 min)
- Project deep dive: they pick one resume item and go DEEP
- **They will ask about your rate limiter. Practice the answer.**
- Java/Go internals: threading, GC, Spring internals
- Typical questions:
  - "Implement LRU Cache"
  - "Design a thread-safe data structure"
  - "Explain @Transactional rollback behavior"

### Round 3: System Design 1 (60 min)
**Most common design questions:**
1. **Design a payment gateway** — their core product
   - Focus: idempotency, exactly-once, PCI DSS compliance, webhook delivery
   - They specifically ask about idempotency key implementation
   - Database schema for transactions, refunds, settlements
   
2. **Design Razorpay Payment Links**
   - Short URL generation, payment status polling vs webhook
   - Expiry, single-use vs multi-use links
   - Real-time payment confirmation

3. **Design a webhook delivery system**
   - Guaranteed delivery (at-least-once)
   - Retry with exponential backoff
   - Ordering: webhook events must arrive in order per merchant
   - Dead letter + manual trigger

### Round 4: System Design 2 / Deep Technical (60 min)
- Deep dive into one of your past projects
- Or: a more advanced system design (distributed cache, fraud detection)
- **They go 3-4 levels deep on your claims**
- "You said 97% latency reduction — show me the query before and after"

### Round 5: Hiring Manager + Bar Raiser
- Behavioral (STAR format)
- Why Razorpay specifically
- How you handle ambiguity
- Team conflicts and resolution

---

## Razorpay-Specific Technical Depth

### Idempotency (Their #1 concern)
```
Problem: Customer hits "Pay" twice due to network retry.
         Payment processed twice → double charge.

Solution: Idempotency Key
  Client generates UUID for each payment intent.
  Header: Idempotency-Key: <UUID>
  
  Server:
    1. Check Redis/DB for this key
    2. If exists: return cached response (DO NOT reprocess)
    3. If not: process, store result with key (TTL: 24h)
    4. Return result
  
  Key insight: must store BOTH success and failure responses.
  If payment failed: return same failure, don't retry.
  
  Race condition: two simultaneous requests with same key?
    → Distributed lock on the key before processing
    → Or: INSERT IGNORE with unique constraint on key
```

Your talking point: "My rate limiter at JM Financial solved a similar atomicity problem — Redis + Lua for atomic check-and-set. Idempotency keys use the same Redis NX (set if not exists) pattern."

### Webhook Delivery
```
Requirements: at-least-once, ordered per merchant, retry on failure

Design:
  Producer: on payment event → write to outbox table (transactional)
  Poller: reads outbox → publishes to Kafka topic (partitioned by merchantID)
  Consumer: reads Kafka → HTTP POST to merchant URL
  On failure: retry with exponential backoff (1s, 2s, 4s, 8s, max 1h)
  After max retries: move to DLQ, alert merchant dashboard
  
  Ordering: Kafka partition by merchantID → events for same merchant
           are in order within partition
  
  Exactly-once: use Kafka offset + idempotency key on webhook body
```

### Double-Entry Ledger
```
Every financial transaction = debit one account + credit another.
They always balance. This is the foundation of Razorpay's settlement system.

Table: ledger_entries
  id, txn_id, account_id, amount, direction (DEBIT/CREDIT), created_at

Rule: for every txn_id, SUM(DEBIT) == SUM(CREDIT)
Check: SELECT txn_id, SUM(CASE WHEN direction='DEBIT' THEN amount ELSE -amount END) 
       FROM ledger_entries GROUP BY txn_id HAVING SUM(...) != 0
       → Should return empty set always
```

---

## Cold Outreach Template for Razorpay

Find engineers on LinkedIn: search "Razorpay backend engineer" or "Razorpay software engineer"

Message:
```
Hi [Name],

I came across your profile while researching Razorpay's engineering team. 
I'm a backend engineer at JM Financial (BlinkX trading platform) with 2 years 
building distributed fintech systems in Java/Spring Boot and Go — including 
Kafka-based event pipelines, distributed rate limiters, and trading APIs for 500K+ DAU.

I'm actively exploring senior backend opportunities and Razorpay is at the top 
of my list — the payments infrastructure problems you're solving are exactly 
the kind of work I want to do.

Would you be open to a quick 10-min chat about the team's engineering culture? 
Happy to share notes on fintech backend patterns if useful back.

Thanks,
Swapnil
```

---

## Apply Here
- Careers page: https://razorpay.com/jobs/
- LinkedIn: search "Razorpay Software Engineer"
- Instahyre: search "Razorpay"
- Referral: reach out on LinkedIn (see template above) — referrals skip OA round at Razorpay
