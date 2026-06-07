# System Design Mastery Plan
**Goal:** Extreme-level system design — able to out-design any candidate at your level.
**Timeline:** Weeks 3-12, parallel track.

---

## The Framework: How to Approach Every System Design Question

### Step 1: Requirements (5 min) — Never skip
```
Functional requirements:
  - What does the system DO?
  - What are the core user flows?

Non-functional requirements:
  - Scale: how many users? requests/sec? data volume?
  - Latency: p50? p99? (always distinguish)
  - Availability: 99.9%? 99.99%? (know what downtime that means)
  - Consistency: strong? eventual? read-your-writes?
  - Durability: can we lose data?
```

### Step 2: Capacity Estimation (5 min) — Do math, not hand-waving
```
Back-of-envelope numbers to memorize:
  Storage: 1 char = 1 byte, 1 int = 4 bytes, 1 UUID = 16 bytes
  Bandwidth: 1 Gbps = 125 MB/s
  Latency: L1 cache = 1ns, RAM = 100ns, SSD = 0.1ms, HDD = 10ms, 
           Same datacenter = 0.5ms, Cross-region = 50-150ms

For BlinkX (500K DAU):
  Peak RPS ≈ 500K * 10 requests/day / 86400 seconds * 10x peak factor = ~580 RPS
  Storage: 1M orders/day * 200 bytes/order = 200 MB/day → 72 GB/year
```

### Step 3: High-Level Design (10 min) — Draw the boxes
- Client → CDN → Load Balancer → API Gateway → Services → Database
- Start simple. Add complexity only when asked or needed.
- Use standard components: LB, cache, MQ, DB, CDN

### Step 4: Deep Dive (15-20 min) — This is where you win
- Pick the hardest sub-problem and go deep
- For fintech: usually consistency, exactly-once, idempotency
- Talk about failure modes: what breaks? how do we detect? how do we recover?

### Step 5: Bottlenecks + Tradeoffs (5 min)
- What breaks first at 10x scale?
- What consistency/availability tradeoff did you make?
- What would you do differently with 3x the engineering team?

---

## System Design Topics — Master List

### Foundation (Week 3-4)
- [ ] CAP Theorem and when to choose CP vs AP
- [ ] PACELC (extends CAP to include latency)
- [ ] Consistency models: strong, linearizable, sequential, causal, eventual
- [ ] Replication: leader-follower, multi-leader, leaderless
- [ ] Partitioning/Sharding: range, hash, consistent hash
- [ ] Indexes: B-tree, LSM tree, hash index — when to use what

### Distributed Systems (Week 5-7)
- [ ] Distributed transactions: 2PC, Saga, TCC
- [ ] Consensus: Raft, Paxos (understand conceptually)
- [ ] Distributed locks: Redis, ZooKeeper, fencing tokens
- [ ] Leader election
- [ ] Gossip protocol (used by Cassandra, Consul)
- [ ] Service discovery: DNS, Consul, etcd

### Caching (Week 4-5)
- [ ] Cache-aside (lazy loading)
- [ ] Write-through
- [ ] Write-behind (write-back)
- [ ] Read-through
- [ ] Cache invalidation strategies: TTL, event-driven, versioning
- [ ] Thundering herd / cache stampede — and solutions
- [ ] Redis vs Memcached: when to use each
- [ ] Redis data structures: string, hash, list, set, sorted set (ZSET), stream

### Message Queues (Week 6)
- [ ] Kafka: partitions, consumer groups, offsets, retention
- [ ] When Kafka vs RabbitMQ vs SQS
- [ ] Kafka exactly-once semantics: idempotent producer + transactional API
- [ ] Dead letter queues
- [ ] Consumer lag monitoring (Prometheus JMX exporter)

### Databases (Week 5-7)
- [ ] SQL vs NoSQL: when to choose what (not "NoSQL is better")
- [ ] PostgreSQL internals: MVCC, WAL, B-tree indexes, EXPLAIN ANALYZE
- [ ] Cassandra: wide-column, LSM tree, tunable consistency, token ring
- [ ] Redis: single-threaded, event loop, persistence (RDB vs AOF)
- [ ] MongoDB: document model, aggregation pipeline
- [ ] NewSQL: CockroachDB, TiDB, Spanner — distributed SQL
- [ ] Time series databases: InfluxDB, TimescaleDB (for trading data)

### API Design (Week 3-4)
- [ ] REST: idempotency, versioning, pagination, rate limiting
- [ ] gRPC: protobuf, streaming, vs REST tradeoffs
- [ ] GraphQL: N+1 problem, DataLoader pattern
- [ ] Idempotency keys: how to implement per-request deduplication
- [ ] API gateway patterns: auth, rate limiting, circuit breaking

### Observability (Your Strength — Go deeper)
- [ ] The three pillars: Metrics, Logs, Traces
- [ ] SLI/SLO/SLA: define them for a trading API (latency SLO: p99 < 100ms)
- [ ] Alerting: Prometheus alerting rules, Alertmanager routing
- [ ] Distributed tracing: OpenTelemetry, Jaeger, Tempo
- [ ] Log aggregation: Loki vs ELK vs Datadog
- [ ] Profiling in production: continuous profiling with pprof, Pyroscope

### Cloud Architecture (Week 3-6)
- [ ] Multi-region deployment: active-active vs active-passive
- [ ] CDN: edge caching, cache invalidation, geo routing
- [ ] Load balancing: L4 vs L7, ALB vs NLB, session affinity
- [ ] Service mesh: Istio/Linkerd — mTLS, traffic management, circuit breaking
- [ ] Serverless: Lambda/Cloud Run — cold start, concurrency limits
- [ ] Infrastructure as Code: Terraform (know the basics)
- [ ] GitOps: ArgoCD — declarative deployment

---

## Fintech-Specific Designs (Your Competitive Advantage)

These questions come up at Razorpay, CRED, Groww, PhonePe, Juspay. Your background gives you an edge.

### Design 1: Payment Gateway
Key concerns: idempotency, exactly-once, PCI compliance, failure handling, webhooks
File: `SystemDesign/concepts/payment_gateway_design.md`

### Design 2: Rate Limiter
Algorithms: fixed window, sliding window log, sliding window counter, token bucket, leaky bucket
Your resume item — know it at PhD level.
File: `SystemDesign/concepts/rate_limiter_design.md`

### Design 3: Trading Order Book
Data structures: sorted map, price-time priority, matching engine
Your domain — you've seen the consumer side via Kite Connect + Dhan
File: `SystemDesign/concepts/order_book_design.md`

### Design 4: Fraud Detection
Rule engine + ML scoring, feature store, real-time decisioning
File: `SystemDesign/concepts/fraud_detection.md`

### Design 5: Ledger System (Double-Entry Accounting)
Immutable append-only ledger, balance calculation, idempotency
File: `SystemDesign/concepts/ledger_system_design.md`

---

## Books + Resources

### Books (Priority Order)
1. **"Designing Data-Intensive Applications"** (Kleppmann) — The definitive book. Read all 12 chapters.
2. **"System Design Interview Vol 1 & 2"** (Alex Xu) — Great for interview-specific practice.
3. **"Software Architecture Patterns"** (Mark Richards) — Free O'Reilly PDF online.
4. **"Database Internals"** (Alex Petrov) — Deep dive on storage engines.
5. **"The Art of Scalability"** (Abbott & Fisher) — Scale cube and organizational patterns.

### YouTube
- ByteByteGo (Alex Xu) — https://www.youtube.com/@ByteByteGo (watch all)
- System Design Interview with Gaurav Sen — old but gold
- Confluent's Kafka tutorials — official and deep

### Blogs
- https://engineering.razorpay.com — directly relevant to your target company
- https://engineering.cred.club — fintech systems blog
- https://highscalability.com — real architecture teardowns
- https://www.allthingsdistributed.com — Werner Vogels (AWS CTO) blog
- Martin Kleppmann's blog — DDIA author, distributed systems research

### Practice Platforms
- https://www.pramp.com — free mock interviews (use heavily in week 8+)
- https://interviewing.io — paid but highest quality
- https://excalidraw.com — whiteboard for system design diagrams
- https://drawio.com — more structured diagrams

---

## Cloud Architecture Deep Dive Track

### GCP (Your Stack — Go Deeper)
Week 3-4:
- Cloud Run: containerized services, auto-scaling, cold start behavior
- GKE: Autopilot vs Standard, node pools, autoscaling
- Cloud SQL: connection pooling with Cloud SQL Auth Proxy, read replicas
- Memorystore: Redis Cluster vs standalone, eviction policies

Week 5-6:
- Pub/Sub: exactly-once delivery, ordering keys, dead letter topics
- Cloud Spanner: globally distributed, external consistency (strong), expensive
- Cloud Bigtable: wide-column, HBase API, time-series use case
- Cloud Storage: object lifecycle, signed URLs, CORS
- Cloud Armor: DDoS protection, WAF rules

Week 7-8:
- VPC Service Controls: protect data perimeter
- Cloud IAM: service accounts, workload identity, least privilege
- Binary Authorization: deploy-time container attestation
- Cloud Build: CI/CD pipelines
- Artifact Registry: container and package registry

Certification target: **Google Cloud Professional Cloud Architect** (attempt at week 10-12)

### AWS (Breadth — for companies using AWS)
Week 5-6:
- EC2: instance types (compute vs memory optimized), placement groups
- RDS: Multi-AZ, read replicas, connection pooling with RDS Proxy
- ElastiCache: Redis cluster mode, sharding, replication groups
- SQS: standard vs FIFO, visibility timeout, DLQ
- SNS: fan-out pattern, SQS+SNS for guaranteed + multiple consumers
- Lambda: concurrency limits, provisioned concurrency, cold starts
- EKS: managed Kubernetes, node groups, Fargate mode

Week 7-8:
- VPC: subnets, security groups, NACLs, VPC peering, Transit Gateway
- ALB/NLB: target groups, health checks, WAF integration
- CloudFront: distributions, origins, cache behaviors
- Route 53: routing policies — weighted, latency, failover, geolocation
- IAM: policies, roles, assume-role, cross-account access

Certification target: **AWS Solutions Architect Associate** (attempt after GCP)

---

## Mock Session Template

For each mock session in `SystemDesign/mock_sessions/`:
```
Date: YYYY-MM-DD
Question: [e.g., "Design Razorpay Payment Gateway"]
Time: 45 minutes
Interviewer: [self / friend / platform]

Requirements gathered:
- Functional: ...
- Non-functional: ...

Capacity estimate:
- RPS: ...
- Storage: ...

Components designed:
1. ...
2. ...

Bottlenecks identified:
- ...

Tradeoffs made:
- ...

Score (1-5): __/5
What to improve:
- ...
```
