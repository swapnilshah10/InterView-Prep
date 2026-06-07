# Week 09 — Company-Specific Prep: Razorpay + Zepto
**Dates:** 2026-08-03 to 2026-08-09
**Theme:** Stop general prep. Study what these specific companies ask.

---

## Razorpay Interview Process (from Glassdoor/LeetCode Discuss/Blind 2024-2025)

### Round 1: Online Assessment (90 min)
- 2-3 LeetCode Medium/Hard problems
- Focus: Arrays, Strings, Trees, Graphs
- Time limit enforced strictly
- Common problems seen: Sliding Window, Two Pointers, BFS/DFS on matrix

### Round 2: Technical Phone Screen (60 min)
- 1 DSA problem (Medium)
- Discussion about past projects
- They WILL ask about your rate limiter and Kafka flow
- Expect: "Walk me through the technical decisions behind your rate limiter"

### Round 3: System Design (60 min)
- Typical: Design a payment gateway OR Design Razorpay's payment links feature
- They want: idempotency, retry logic, webhook delivery, failure handling
- Fintech knowledge is heavily valued — you have this advantage

### Round 4: System Design 2 / Deep Dive (60 min)
- Deep dive into past work: expect to go 3-4 levels deep on any claim
- "You reduced latency 97% — show me the before/after code"
- "How did you ensure thread safety in your rate limiter?"

### Round 5: Hiring Manager / Bar Raiser
- Behavioral: STAR format
- Culture fit: ownership, impact, initiative
- Compensation discussion

### Razorpay-Specific Questions Seen Online
1. "Design an idempotent payment API" (asked in 80%+ of system design rounds)
2. "How would you handle a payment that was charged but order not confirmed?"
3. "Design webhook delivery with guaranteed at-least-once semantics"
4. "Implement LRU cache" (basic but always asked)
5. "Given a list of transactions, detect fraudulent patterns" (data-heavy)

---

## Zepto Interview Process

### Round 1: Machine Coding (90 min)
Zepto is known for machine coding rounds. You build a mini-system:
- Typical: Implement an inventory management system OR a ride-pricing engine
- Must write production-quality code with proper OOP, error handling, tests
- Evaluate: clean code, separation of concerns, extensibility

### Round 2: DSA (45 min)
- 2 problems: usually one Medium, one Hard
- Heavy on: Graph problems (they run delivery routing), DP, Sliding Window

### Round 3: System Design
- Typical: Design Zepto's order allocation system (nearest warehouse, inventory)
- Or: Design their real-time inventory update system

### Zepto-Specific Questions
1. "Design a system to assign orders to dark stores in real-time"
2. "How do you handle concurrent inventory updates without overselling?"
3. "Design rate limiting for their vendor API"
4. "Implement a priority queue for order fulfillment" (coding)

---

## This Week's DSA: Review Weak Areas
Based on mock interviews from Week 08, identify and drill weak patterns.
Default if all equal:
- [ ] #146 LRU Cache — HashMap + Doubly Linked List (Razorpay staple)
- [ ] #460 LFU Cache (Hard)
- [ ] #295 Find Median from Data Stream — two heaps
- [ ] #42 Trapping Rain Water — two pointer (asked everywhere)
- [ ] #84 Largest Rectangle in Histogram — stack (Hard)
- [ ] #85 Maximal Rectangle (Hard)

---

## System Design: Notification System for Fintech
Design: Send trade confirmation notifications (your actual JM work — scale it)
- 1M notifications/day
- Channels: Push, SMS, Email, WhatsApp
- Priority: high (trade exec) > medium (portfolio update) > low (marketing)
- Guaranteed delivery
- User preference management (opt-in/out per channel)

Write up in: `SystemDesign/concepts/notification_system.md`

---

## Cloud: Observability Stack Deep Dive
**Your Grafana/Prometheus/Loki experience is a strong differentiator. Go deeper.**

### Metrics → Prometheus + Grafana
- Counter: always increasing (requests total)
- Gauge: can go up and down (memory usage, active connections)
- Histogram: bucketed distribution (request latency — this is what you used for API latency)
- Summary: quantiles (p50, p95, p99)

Your talking point: "At JM Financial I used Prometheus histograms to track API latency, which led me to identify the app-init API degradation that I then reduced by 97%."

### Logs → Loki + Promtail
- Structured logging: JSON logs with fields (trace_id, user_id, order_id)
- Log correlation: same trace_id across all services for a single request
- Alerting: Loki alert rules → Alertmanager → PagerDuty

### Traces → OpenTelemetry (add this to your resume)
- Distributed tracing: follow a request across 15+ microservices
- Auto-instrumentation for Java (OpenTelemetry Java agent)
- Go: manual instrumentation with go.opentelemetry.io/otel

---

## End-of-Week Self-Check
- [ ] Studied all 5 Razorpay rounds?
- [ ] LRU Cache implemented cleanly from memory?
- [ ] Notification system design written?
- [ ] Applied to Razorpay and Zepto directly?
- [ ] Total applications: 30+?
