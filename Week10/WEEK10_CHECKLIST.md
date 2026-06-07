# Week 10 — Company-Specific Prep: Meesho + Groww + Trading System Design
**Dates:** 2026-08-10 to 2026-08-16

---

## Meesho Interview Process (2024-2025 reports)

### Round 1: DSA Online Assessment
- 3 problems in 90 min
- Difficulty: 2 Medium + 1 Hard
- Heavy on: Graph algorithms, DP, Sliding Window
- Meesho uses Go extensively — Go solutions preferred if offered

### Round 2: Technical Interview 1 — DSA + Go/Java depth
- 1 coding problem + Go/Java internals
- They ask Go concurrency specifically: goroutine leaks, channel patterns, race conditions
- "Implement a thread-safe cache in Go" (very common)

### Round 3: Technical Interview 2 — System Design
- Scale: 10M+ users, 50M+ products
- Typical: Design Meesho's product catalog service (high read, low write)
- Or: Design their order management system (high write throughput)

### Round 4: Engineering Manager Round
- Behavioral, team fit, ownership

### Meesho-Specific Questions
1. "Design a system to handle 1M concurrent product views" (caching strategy)
2. "Implement a concurrent worker pool in Go" (literally asked in round 2)
3. "How would you design the product search index?"
4. "Write a goroutine that processes jobs with timeout and cancellation"

---

## Groww Interview Process

### Focus Areas
- Groww is a mutual fund + stock trading platform — YOUR domain
- They value fintech domain knowledge very highly
- Stack: Java + Kotlin backend, heavy Kafka usage

### Groww-Specific Questions
1. "Design a mutual fund NAV update system" (batch processing — like your BOD batch!)
2. "How do you ensure consistency between portfolio holdings and executed orders?"
3. "Design a real-time P&L calculation system"
4. "Implement rate limiting for their trading API"

Your angle: "My BOD batch job at JM Financial processed 3-6M customer holdings records daily — cutting execution from 40 min to 8 min. Groww's NAV update is the same problem class."

---

## LeetCode: Advanced Graph Algorithms
- [ ] #1091 Shortest Path in Binary Matrix — BFS
- [ ] #787 Cheapest Flights Within K Stops — Bellman-Ford variant
- [ ] #778 Swim in Rising Water — Dijkstra / binary search
- [ ] #1319 Number of Operations to Make Network Connected — Union-Find
- [ ] #332 Reconstruct Itinerary — Eulerian path, Hierholzer's algorithm

---

## System Design: Real-Time Trading Platform
**This is YOUR signature system design — you've built it.**

Design: A real-time stock trading platform (like BlinkX)
- 500K DAU, peak at market open (9:15 AM IST) and close
- Order types: market, limit, stop-loss
- Real-time portfolio P&L
- Historical charting data

Key components:
1. Order Gateway: rate-limited, authenticated (your JWT/OAuth work)
2. Matching Engine: single-threaded, in-memory order book, Kafka for persistence
3. Market Data Service: WebSocket broadcast to 500K clients
4. Portfolio Service: eventually consistent P&L (Kafka consumer)
5. Reporting Service: batch (your BOD batch insight — chunked multithreaded processing)
6. Observability: Prometheus + Grafana + Loki (your exact stack)

Write in: `SystemDesign/concepts/trading_platform_design.md`

**This is 100% drawn from your real experience. Own it.**

---

## Cloud: Service Mesh + Advanced Kubernetes
- Istio/Linkerd: service mesh for mTLS, traffic management, observability
- Helm: Kubernetes package manager — know `helm install`, `helm upgrade`
- ArgoCD/Flux: GitOps — declarative deployment from Git
- Horizontal vs Vertical scaling in K8s: HPA vs VPA

---

## End-of-Week Self-Check
- [ ] Studied Meesho and Groww interview patterns?
- [ ] Worker pool in Go implemented from memory?
- [ ] Trading platform design written up?
- [ ] Applied to Meesho and Groww?
- [ ] Total applications: 40+?
