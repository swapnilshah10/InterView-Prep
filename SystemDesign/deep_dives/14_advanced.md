# Advanced System Design Topics

## Multi-Region Architecture

### Active-Active vs Active-Passive

**Active-Passive (Disaster Recovery)**
```
Region A (Primary): Serves 100% traffic. Writes go here.
Region B (Standby): Replicates from A. Serves 0% traffic.

Failover: If A goes down, promote B. Update DNS.
RTO (Recovery Time Objective): Minutes (manual failover) to seconds (automated)
RPO (Recovery Point Objective): Minutes (async replication lag)

Use when: Cost > uptime SLA. Read-heavy workload. Simpler ops.
```

**Active-Active (High Availability)**
```
Region A (Mumbai): Serves 40% traffic. Writes go here.
Region B (Singapore): Serves 60% traffic. Writes also go here.

Replication: Bidirectional. Multi-leader.
Challenge: Write conflicts when same entity modified in both regions simultaneously.

Use when: Global user base. Need <50ms latency for all users. HA required.
```

### Conflict Resolution in Multi-Region Writes

**Last Write Wins (LWW):** Use HLC (Hybrid Logical Clock) timestamp. Highest timestamp wins.
Risk: Clock skew can cause recent write to lose.

**Application-Level Merge:** Application decides how to merge conflicts.
Example: User updates profile from two devices simultaneously.
Merge: Take union of changed fields. Flag manual review if same field changed.

**Operational Transformation:** CRDTs for collaborative editing.
Example: Two users edit same document simultaneously.
Google Docs uses OT. Figma uses CRDTs.

**Avoid conflicts by design:**
Best approach: Route all writes for same entity to same region.
Consistent hashing on user_id → user 123 always writes to Mumbai.
Only Mumbai → Singapore replication (active-passive per entity).

### Data Residency (RBI, GDPR)
- **RBI guidelines:** Payment data must be stored in India. Cannot send to foreign servers.
  Payment gateway: DB in Mumbai. Analytics can be global but anonymized.
- **GDPR:** EU user data must stay in EU (or countries with adequacy decision).
  Multi-region: eu-west-1 cluster for EU users. ap-south-1 cluster for India users.
  Cross-region analytics: anonymize before replicating.

---

## Scaling Patterns

### AKF Scale Cube (Powerful Framework)

```
Z-axis (Data Partition): Shard by user_id, merchant_id, geographic region
  - Different data for different instances
  - Each instance handles subset of customers
  - Example: Users 0-500K → DB Shard 1, Users 500K-1M → DB Shard 2

Y-axis (Functional Decomposition): Split into microservices
  - Payment Service, User Service, Notification Service
  - Each service scales independently
  - Example: Scale Payment Service 10x without scaling User Service

X-axis (Cloning): Horizontal scaling with same code + same data
  - Multiple identical instances behind load balancer
  - Stateless services scale this way trivially
  - Example: 50 API service instances
```

Apply all three axes for maximum scale.

### Little's Law (System Sizing)
```
L = λ × W

L = average number of items in system (threads in use, connections, etc.)
λ = average arrival rate (requests per second)
W = average time item spends in system (latency)

Example: Your BOD batch
  Processing rate: 3M records / 8 min = 6,250 records/sec
  If each record takes 10ms to process:
  L = 6,250 * 0.010 = 62.5 → need ~64 threads minimum
  
  Your optimization: reduce W (processing time per record) → can handle same λ with fewer threads
  OR increase thread count → reduce total time
```

### Database Connection Pool Sizing
```
HikariCP optimal formula:
  pool_size = (core_count × 2) + effective_spindle_count

Where:
  core_count = CPU cores of DB server
  effective_spindle_count = number of SSDs (usually 1 for NVMe)

Example: 8-core DB with NVMe SSD:
  pool_size = (8 × 2) + 1 = 17

Why: At 17 connections, DB CPU is fully utilized without context-switch overhead.
More connections = more context switches = lower throughput.

For your BOD batch (I/O bound, not CPU bound):
  Use async batch fetching + smaller per-thread pool
  Or: increase pool temporarily for batch, restore after
```

---

## Performance Optimization (Your Competitive Advantage)

### Profiling Strategy
```
1. Don't guess. Profile first.
   Java: async-profiler (CPU) + JVM heap dumps (memory) + VisualVM
   Go: pprof (CPU, memory, goroutines, mutex, block)

2. Find the bottleneck (usually one thing dominates)
   Amdahl's Law: if 95% of time is in one function, optimizing rest gives <5% gain

3. Fix, re-profile, verify improvement
   Never ship "optimization" without measuring before/after

4. Document what you changed and why
```

### JVM GC Tuning (For Interview — Know Key Collectors)
```
G1GC (Default since Java 9):
  -XX:+UseG1GC
  -XX:MaxGCPauseMillis=200  # target pause time (best effort)
  -XX:G1HeapRegionSize=16m  # for large heaps (> 4GB)
  Good for: general purpose, large heaps, balanced throughput/latency

ZGC (Java 15+, Low Latency):
  -XX:+UseZGC
  Concurrent GC — pauses always < 1ms regardless of heap size
  Good for: trading systems, anything needing <1ms latency guarantee
  Trade-off: 10-20% throughput reduction vs G1

Shenandoah (RedHat, similar to ZGC):
  -XX:+UseShenandoahGC
  Similar goals to ZGC

For your BOD batch (throughput > latency):
  -XX:+UseG1GC
  -Xms8g -Xmx8g  # set min=max to prevent heap resizing during batch
  -XX:MaxGCPauseMillis=500  # relax pause target for throughput
```

### SQL Query Optimization (Your Actual Experience)
```sql
-- N+1 Problem (anti-pattern you fixed)
-- WRONG:
SELECT id FROM customers WHERE batch_id = 1;  -- returns 1M IDs
-- Then for each ID:
SELECT * FROM holdings WHERE customer_id = ?;  -- 1M queries!

-- RIGHT: JOIN or batch fetch
SELECT c.id, h.symbol, h.quantity, h.value
FROM customers c
JOIN holdings h ON h.customer_id = c.id
WHERE c.batch_id = 1;

-- Or if JOIN is too large, batch:
SELECT * FROM holdings WHERE customer_id IN (id1, id2, ..., id1000);  -- batches of 1000

-- EXPLAIN ANALYZE to diagnose
EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON)
  SELECT * FROM holdings WHERE customer_id = 123;

-- Look for:
  Seq Scan → missing index
  Nested Loop → N+1 problem
  Hash Join → usually good
  Index Scan → good if selective
  "rows=1000 actual=1M" → stale statistics, run ANALYZE
```

### Redis Optimization
```
Memory optimization:
  - Use appropriate data type: ZSET for sorted, Hash for objects (more memory efficient than multiple strings)
  - Set TTL on all keys (prevent unbounded growth)
  - Use maxmemory-policy allkeys-lru for cache, noeviction for primary store

Throughput optimization:
  - Pipeline: send multiple commands in one TCP round trip
    redis.pipeline() → queue 100 commands → execute → get all responses
  - Avoid blocking commands (KEYS, SMEMBERS on large sets) in production
  - Monitor: redis-cli --latency, redis-cli info stats

Connection optimization:
  - Pool connections (Jedis pool, Lettuce auto-pool)
  - lettuce > Jedis: async, reactive, single connection per physical connection
```

---

## Reliability Engineering

### Error Budget and Burn Rate

```
SLO: 99.9% availability (target)
Error budget: 0.1% of time = 43.8 minutes per month

Burn rate: how fast you consume error budget
  1x burn rate = budget exhausted exactly at month end
  5x burn rate = alert! exhausting budget 5x faster than normal
  14x burn rate = page immediately! budget gone in 2 hours

Alerting:
  Fast burn (short window): 14.4x burn rate over 1 hour → page
  Slow burn (long window): 3x burn rate over 6 hours → ticket
```

### Chaos Engineering (Netflix Style)

```
Level 1 — Instance failures:
  Kill random pod in staging every day.
  Does the system recover? Is there an alert? Does on-call know?

Level 2 — Dependency failures:
  Add random 1s delay to DB calls.
  Does the circuit breaker open? Does the system degrade gracefully?

Level 3 — Region failures:
  Disable traffic to region A.
  Does region B take over automatically? How long does it take?

For your context (fintech):
  Inject 500ms latency to bank API → does circuit breaker open?
  Kill one Kafka broker → does consumer lag spike? Does it recover?
  Fill Redis to maxmemory → does eviction work? Do cache misses spike?
```

### Runbooks

Template for every critical system component:
```markdown
## Component: Payment Kafka Consumer
### Symptoms: Consumer lag > 10,000 messages for > 5 minutes
### Severity: P1

### Immediate Actions (first 5 minutes)
1. Check consumer group status: `kafka-consumer-groups.sh --describe --group payment-processor`
2. Check for consumer pod crashes: `kubectl logs -l app=payment-consumer --previous`
3. Check if Kafka brokers are healthy: `kafka-broker-api-versions.sh`

### If consumer crashed
1. Pod will restart automatically (Kubernetes). Check if restart loop.
2. If CrashLoopBackOff: `kubectl describe pod <pod-name>` → check resource limits/OOM
3. Check for poison pill message in DLQ

### If consumer is running but slow
1. Check external dependency latency (DB, Redis) - Grafana dashboard
2. If DB slow: check for long-running queries
3. Increase consumer parallelism: `kubectl scale deployment payment-consumer --replicas=10`

### Escalation
After 15 minutes with no resolution → page engineering lead
```

---

## Interviewer Traps and How to Avoid Them

### "Scale this to 10x"
Don't say: "Add more servers."
Say: "Let me first identify the current bottleneck. At current scale of X RPS:
- DB is at Y% utilization → DB is bottleneck
- To 10x: add read replicas for reads (most queries), shard writes by merchant_id
- Cache layer reduces DB load by 80% (Pareto) — add Redis cluster first
- Monitor, then scale the actual bottleneck"

### "What database would you use?"
Don't say: "PostgreSQL/MongoDB is always good."
Say: "Depends on access patterns. For payment ledger: PostgreSQL — ACID, immutable entries,
complex queries. For user sessions: Redis — simple K/V, TTL, sub-millisecond. For time-series
metrics: TimescaleDB or InfluxDB — columnar compression, time-range queries. Can you tell me
more about the query patterns?"

### "How do you handle failures?"
Don't say: "Retry the request."
Say: "Several layers: (1) Idempotency on all state-changing operations — safe to retry.
(2) Circuit breaker to fast-fail when dependency is unhealthy. (3) Fallback: serve cached/degraded
response. (4) DLQ for failed async operations. (5) Reconciliation job to catch missed events.
(6) Alerting when DLQ has messages. Which failure scenario specifically concerns you?"

### "How do you ensure data consistency?"
Don't say: "Use transactions."
Say: "Define what consistency means for this use case. For payment recording: strong consistency
via single PostgreSQL leader — cannot afford stale reads. For merchant dashboard: eventual
consistency is fine — dashboard can be 30s stale. For rate limiting: we use Redis with Lua for
atomic check-and-increment — no distributed transaction needed."
