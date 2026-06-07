# Week 11 — Full Mock Week + Fraud Detection Design
**Dates:** 2026-08-17 to 2026-08-23
**Theme:** You should be getting interview calls by now. Simulate the full loop daily.

---

## Mock Interview Schedule (Full Loops)

| Day | Mock Format | Notes |
|-----|-------------|-------|
| Mon | DSA 2-problem 45-min + Behavioral 30-min | Record yourself |
| Tue | System Design full 60-min: Design fraud detection | Time strictly |
| Wed | Full loop: DSA + SD + Behavioral (90 min) | Treat as real interview |
| Thu | Company-specific: Razorpay mock (use their known questions) | |
| Fri | Company-specific: Meesho mock | |
| Sat | Review all weak areas from this week's mocks | Fix and re-practice |
| Sun | Negotiate: read offer evaluation guide | Plan Week 12 |

---

## System Design: Fraud Detection System

**This is asked at Razorpay, CRED, PhonePe.** Your fintech background + Kafka knowledge makes this a strong answer.

Design: Real-time payment fraud detection
- 50K transactions/second
- <100ms decision latency
- Rule-based + ML model (two-layer)

Architecture:
1. Transaction Ingestion: Kafka topic `raw-transactions`
2. Feature Extraction Service (Go — fast): extracts user history features, device fingerprint, geo, time patterns → stores in Redis (hot features, last 1h) + Cassandra (cold, last 30d)
3. Rule Engine: fast rule evaluation (velocity: >10 txns in 5 min → flag)
4. ML Scoring Service: Python + FastAPI, loads scikit-learn/XGBoost model, returns fraud probability
5. Decision Service: combines rule + ML score → allow/block/review
6. Feedback Loop: human review decisions → Kafka → retrain pipeline
7. Alerting: blocked transactions → Grafana alert → ops team

Write in: `SystemDesign/concepts/fraud_detection.md`

**Your angle:** "At JM Financial I built the rate limiter that enforced transaction velocity limits — the Rule Engine in fraud detection applies the same sliding window algorithm at larger scale."

---

## LeetCode: Final Review (Weak Areas)
Pick your 8 weakest problems from the past 10 weeks and redo them. No hints.

Common patterns to shore up:
- [ ] Monotonic stack (next greater element pattern)
- [ ] Union-Find (when to choose over BFS)
- [ ] Rolling hash for string problems
- [ ] Bit manipulation tricks

---

## Behavioral Interview STAR Bank
Practice these out loud. Record on phone. Listen back.

### Q1: Tell me about your biggest technical impact.
**Your answer:** "At JM Financial I identified a critical app-init API that was degrading from 800ms to over 2 seconds under market-open load. I profiled the query execution plan, found N+1 query issues and missing indexes, then optimized the SQL and added connection pool tuning via HikariCP. Result: 20-30ms response time — a 97% reduction — which directly prevented customer lockouts during the most critical trading window of the day."

### Q2: Tell me about a time you solved a production incident under pressure.
**Your answer:** "During high-volatility market hours, our order confirmation service started dropping Kafka messages — customers weren't seeing trade confirmations. I correlated Grafana metrics, Loki logs, and Prometheus consumer lag metrics across 3 services in under 5 minutes. Found the consumer group had rebalanced mid-batch due to a processing timeout, causing duplicate consumption and then a silent drop. I hot-patched the max.poll.interval.ms config and deployed. Customers restored within 10 minutes total."

### Q3: Tell me about a system you designed from scratch.
**Your answer:** Trading API Developer Portal — designed auth flow, schema, API versioning strategy. Be ready to go 3 levels deep on any technical decision.

### Q4: Tell me about a conflict with a teammate.
Framework: briefly describe disagreement → your approach to resolve → outcome → what you'd do differently

### Q5: Why are you leaving JM Financial?
"I've built strong fintech systems fundamentals — rate limiters, Kafka pipelines, batch processing at scale. I want to work at a company where I can own larger system design decisions and grow toward a Staff-level role. The Go ecosystem and distributed systems work at [Company] is exactly where I want to invest next."

---

## Offer Evaluation Framework (Prepare Now)
When an offer comes, evaluate on ALL dimensions:
1. Base salary (target: ₹25-40 LPA)
2. ESOPs: vesting schedule (4 years, 1-year cliff is standard), strike price vs FMV
3. Bonus: performance (10-20% of base is normal at unicorns)
4. Learning: Go exposure, system scale, team seniority
5. Growth: promotion timeline (target: 18 months to next level)
6. Culture: oncall burden, work hours, remote flexibility

---

## End-of-Week Self-Check
- [ ] 5 full mock interview sessions done?
- [ ] Fraud detection design written?
- [ ] All 5 STAR answers practiced out loud?
- [ ] Receiving interview calls yet? (If not: check LinkedIn headline, add "Open to Work", DM recruiters directly)
- [ ] Total applications: 55+?
