# System Design Master Curriculum
# Goal: Zero gaps. Every concept. Dominate every interview.

---

## HOW TO USE THIS

Every topic has a checkbox. Check only when you can:
1. Explain it without notes (rubber duck test)
2. Draw the diagram from memory
3. State when to use it AND when NOT to use it
4. Give a real production example
5. Explain failure modes

**Do NOT check until all 5 conditions met.**

---

## PHASE 1 — FOUNDATIONS (Week 1-2)
*Without these, everything else is hollow.*

### 1.1 Networking Fundamentals
File: `deep_dives/01_networking.md`
- [ ] OSI model — 7 layers, what happens at each, why it matters for SD
- [ ] TCP vs UDP — handshake, reliability, ordering, use cases
- [ ] HTTP/1.1 — persistent connections, pipelining, head-of-line blocking
- [ ] HTTP/2 — multiplexing, header compression (HPACK), server push, streams
- [ ] HTTP/3 / QUIC — UDP-based, 0-RTT, no HOL blocking at transport layer
- [ ] TLS/SSL — handshake, symmetric vs asymmetric, certificate chain, mTLS
- [ ] DNS — recursive vs iterative, TTL, A/CNAME/MX/TXT records, DNS-based load balancing
- [ ] CDN — PoP, edge caching, origin pull vs origin push, cache-control headers
- [ ] WebSockets — upgrade handshake, full-duplex, connection management at scale
- [ ] Server-Sent Events (SSE) — unidirectional, reconnection, event IDs
- [ ] Long polling vs short polling vs SSE vs WebSocket — when each
- [ ] gRPC — HTTP/2 based, protobuf wire format, 4 streaming modes
- [ ] TCP connection pooling — TIME_WAIT, keepalive, why it matters

### 1.2 Load Balancing
File: `deep_dives/02_load_balancing.md`
- [ ] L4 vs L7 load balancing — what information each has, tradeoffs
- [ ] Algorithms: round robin, weighted round robin, least connections, IP hash, random
- [ ] Consistent hashing — virtual nodes, why it minimizes redistribution
- [ ] Session affinity / sticky sessions — when needed, how to implement, problems
- [ ] Health checks — passive vs active, grace periods
- [ ] Global load balancing — GeoDNS, anycast, latency-based routing
- [ ] Nginx vs HAProxy vs AWS ALB — when each
- [ ] Load balancer itself as SPOF — how to make it HA

### 1.3 Proxies
- [ ] Forward proxy vs reverse proxy — use cases, security implications
- [ ] API Gateway — auth, rate limiting, request transformation, routing
- [ ] Service mesh sidecar — Envoy, how it differs from API gateway
- [ ] Nginx as reverse proxy — upstream blocks, proxy_pass, buffering

### 1.4 CAP Theorem (Deep)
File: `deep_dives/03_cap_pacelc.md`
- [ ] CAP — what Consistency, Availability, Partition Tolerance actually mean
- [ ] Why you can only pick 2 (and why P is non-negotiable in distributed systems)
- [ ] CP systems: ZooKeeper, HBase, Redis (strict)
- [ ] AP systems: Cassandra, CouchDB, DynamoDB
- [ ] CA systems: single-node PostgreSQL (only works without network partitions)
- [ ] PACELC — extends CAP: during Partitions (AP/CP) AND during Else (L/C tradeoff)
- [ ] Real examples: what does Cassandra sacrifice? what does ZooKeeper sacrifice?

### 1.5 Consistency Models
- [ ] Strong / Linearizability — after write returns, all reads see it. Most expensive.
- [ ] Sequential consistency — all nodes see same order, not necessarily real-time
- [ ] Causal consistency — causally related ops seen in order; unrelated can diverge
- [ ] Eventual consistency — all replicas converge given no new writes. Fastest.
- [ ] Read-your-writes consistency — you always see your own writes
- [ ] Monotonic reads — if you read version N, never read version < N after
- [ ] Bounded staleness — read data that is at most T seconds or K versions stale
- [ ] Session consistency — guarantees within a single session
- [ ] When to choose each: OLTP payments (strong), social feed (eventual), user profile (read-your-writes)

---

## PHASE 2 — STORAGE LAYER (Week 2-3)
File: `deep_dives/04_databases.md`

### 2.1 Relational Databases (Deep)
- [ ] ACID — Atomicity, Consistency, Isolation, Durability: what each means exactly
- [ ] Isolation levels: READ UNCOMMITTED, READ COMMITTED, REPEATABLE READ, SERIALIZABLE
- [ ] Phenomena: dirty read, non-repeatable read, phantom read — which level prevents what
- [ ] MVCC — how PostgreSQL and MySQL implement optimistic concurrency
- [ ] WAL (Write-Ahead Log) — crash recovery, replication, point-in-time recovery
- [ ] B-tree indexes — structure, why writes are expensive, when to use
- [ ] Hash indexes — O(1) lookup, no range queries, only in-memory (InnoDB doesn't use)
- [ ] Composite indexes — column order matters: (a,b,c) serves queries on a, (a,b), (a,b,c)
- [ ] Covering indexes — index includes all columns the query needs (no table lookup)
- [ ] Partial indexes — index only rows matching a condition (WHERE active = true)
- [ ] Index-only scans vs heap scans — vacuum, visibility map
- [ ] EXPLAIN ANALYZE — seq scan vs index scan vs bitmap scan, cost model
- [ ] N+1 problem — what it is, how to detect (slow query log), how to fix (JOIN / batch)
- [ ] Connection pooling — PgBouncer session vs transaction vs statement mode
- [ ] Replication: synchronous vs asynchronous, replication lag, read replicas
- [ ] PostgreSQL vs MySQL: MVCC differences, JSON support, full-text search

### 2.2 Sharding / Partitioning
- [ ] Vertical partitioning — split columns across tables (separate blob storage)
- [ ] Horizontal partitioning (sharding) — split rows across nodes
- [ ] Range sharding — easy range queries, hot partition problem
- [ ] Hash sharding — even distribution, range queries expensive
- [ ] Consistent hashing for sharding — virtual nodes, rebalancing
- [ ] Directory-based sharding — lookup table, flexible, lookup is a bottleneck
- [ ] Shard key selection — avoid hotspots (never use timestamp as shard key for writes)
- [ ] Cross-shard queries — scatter-gather, why they're expensive
- [ ] Cross-shard transactions — 2PC, Saga
- [ ] Resharding — moving data while serving traffic (double-write pattern)

### 2.3 NoSQL Families
- [ ] Key-Value: Redis, DynamoDB — simple, fast, limited query patterns
- [ ] Document: MongoDB, Firestore — flexible schema, rich queries, joins are expensive
- [ ] Wide-column: Cassandra, HBase — sorted by partition+clustering key, excellent for time-series
- [ ] Graph: Neo4j, Amazon Neptune — relationship-first, terrible for non-graph queries
- [ ] Time-series: InfluxDB, TimescaleDB, Prometheus — specialized for time-ordered data
- [ ] Search: Elasticsearch, OpenSearch — inverted index, full-text, faceted search
- [ ] When NoSQL over SQL: flexible schema, horizontal scale, specific access pattern fits

### 2.4 Redis Deep Dive
- [ ] Single-threaded event loop — why it's fast despite being single-threaded
- [ ] Data types: String, Hash, List, Set, Sorted Set (ZSET), HyperLogLog, Bloom Filter, Stream
- [ ] ZSET internals — skiplist + hashtable hybrid, O(log N) operations
- [ ] Persistence: RDB (snapshot) vs AOF (append-only log) vs RDB+AOF
- [ ] Eviction policies: LRU, LFU, random, volatile vs allkeys variants
- [ ] Redis Cluster — hash slots (16384), gossip, failover, limitation: no multi-key cross-slot
- [ ] Redis Sentinel — monitoring, notification, automatic failover for non-cluster
- [ ] Pub/Sub vs Streams — Streams have consumer groups, persistence, backpressure
- [ ] Lua scripting — atomic execution, replicated to replicas, EVALSHA
- [ ] Redis as cache vs primary store — different eviction/persistence settings
- [ ] Cache stampede / thundering herd — Redis lock (SET NX PX), probabilistic early expiry
- [ ] Pipelining — send multiple commands without waiting for each response

### 2.5 Cassandra Deep Dive
- [ ] Wide-column model — partition key + clustering columns + regular columns
- [ ] LSM tree write path: MemTable → SSTable → Compaction
- [ ] Compaction strategies: STCS, LCS, TWCS (for time-series)
- [ ] Read path: MemTable → Bloom filter → Partition index → SSTable
- [ ] Bloom filter — probabilistic, no false negatives, configurable false positive rate
- [ ] Tunable consistency: ONE, QUORUM, ALL on reads and writes (R + W > N = strong)
- [ ] Hinted handoff — node down, hints stored, replayed on recovery
- [ ] Read repair — inconsistency detected during read, background reconciliation
- [ ] Anti-entropy / Merkle trees — detect inconsistency, repair during node sync
- [ ] Tombstones — deleted data = tombstone, must expire before compaction removes
- [ ] Cassandra data modeling: model for queries, not for normalization
- [ ] Secondary indexes in Cassandra — local, not global: scatter-gather, avoid for high cardinality
- [ ] Materialized views — maintained by Cassandra, read overhead on write

### 2.6 Elasticsearch Deep Dive
- [ ] Inverted index — term → list of document IDs (posting list)
- [ ] Shards and replicas — primary shard (write) + replica shards (read/failover)
- [ ] Mapping — explicit vs dynamic, field types: text vs keyword vs integer
- [ ] Analyzers — tokenizer + token filters + char filters
- [ ] Query types: term, match, bool (must/should/filter/must_not), range, fuzzy
- [ ] Relevance scoring — TF-IDF, BM25
- [ ] Aggregations — bucket, metric, pipeline — for analytics
- [ ] Near real-time (NRT) — 1 second refresh interval, not instantly visible
- [ ] Index lifecycle management — hot/warm/cold/delete phases
- [ ] Elasticsearch as primary store — DO NOT. Use as secondary index synced from DB.
- [ ] Change data capture → Elasticsearch — Debezium + Kafka → ES

---

## PHASE 3 — DISTRIBUTED SYSTEMS (Week 3-4)
File: `deep_dives/05_distributed_systems.md`

### 3.1 Replication
- [ ] Leader-follower (master-replica) — synchronous vs async, replication lag
- [ ] Multi-leader — conflict detection, last-write-wins, CRDTs
- [ ] Leaderless (Dynamo-style) — quorum (R + W > N), sloppy quorum, version vectors
- [ ] Replication log types: statement-based (bad), WAL shipping, row-based, trigger-based

### 3.2 Consensus Algorithms
- [ ] Why consensus is hard — network partition + crash failures
- [ ] Paxos — prepare/promise/accept/commit. Leader election. Hard to implement correctly.
- [ ] Raft — leader election, log replication, safety. Understandable Paxos.
  - [ ] Leader election: term, timeout, vote request
  - [ ] Log replication: AppendEntries RPC, commit index
  - [ ] Cluster membership changes: joint consensus
- [ ] Zab (ZooKeeper Atomic Broadcast) — Paxos variant, primary-backup
- [ ] Where each is used: etcd (Raft), ZooKeeper (Zab), CockroachDB (Raft per range)
- [ ] Byzantine fault tolerance — different threat model, blockchain uses it

### 3.3 Distributed Transactions
- [ ] 2PC (Two-Phase Commit) — prepare + commit, blocking on coordinator failure
- [ ] 3PC — adds pre-commit phase, non-blocking but still slow
- [ ] Saga pattern — chain of local transactions + compensating transactions
  - [ ] Choreography saga — event-driven, no central coordinator
  - [ ] Orchestration saga — central orchestrator, easier to debug
- [ ] TCC (Try-Confirm-Cancel) — reserve resource, confirm, or cancel. Like 2PC but app-level.
- [ ] Outbox pattern — write event to same DB as state, separate process publishes
- [ ] Transactional outbox vs CDC — polling vs Debezium CDC with WAL

### 3.4 Distributed Locks
- [ ] Redis SETNX — simple, not safe across Redis restarts
- [ ] Redlock — 5 node majority, controversial (Martin Kleppmann critique)
- [ ] ZooKeeper ephemeral nodes — disappear on disconnect, safe leader election
- [ ] Fencing tokens — monotonically increasing, storage layer rejects stale tokens
- [ ] When to use distributed locks vs other patterns — usually Saga/idempotency is better

### 3.5 Time in Distributed Systems
- [ ] Physical clocks — drift, NTP sync, cannot rely on for ordering
- [ ] Logical clocks (Lamport timestamps) — happen-before relationship, no causality across processes
- [ ] Vector clocks — track causality per process, detect concurrent events
- [ ] Hybrid Logical Clocks (HLC) — physical time + logical clock, CockroachDB uses this
- [ ] Google TrueTime — atomic clocks + GPS, commit-wait for external consistency
- [ ] Why you cannot use timestamps for ordering across nodes

### 3.6 Failure Detection
- [ ] Heartbeat — simple, fixed timeout, false positives during GC pauses
- [ ] Phi Accrual Failure Detector — Cassandra uses, adaptive timeout based on history
- [ ] SWIM protocol — gossip-based, scalable membership
- [ ] Split brain — network partition causes 2 leaders. Prevention: quorum, fencing.
- [ ] Thundering herd on recovery — stagger reconnections, jitter in retry backoff

---

## PHASE 4 — CACHING (Week 3)
File: `deep_dives/06_caching.md`

### 4.1 Caching Strategies
- [ ] Cache-aside (lazy loading) — app manages cache, read miss loads from DB
- [ ] Read-through — cache manages DB reads, transparent to app
- [ ] Write-through — write to cache and DB synchronously, no stale data
- [ ] Write-behind (write-back) — write to cache, async flush to DB. Risk: data loss.
- [ ] Refresh-ahead — predict what will be needed, pre-populate before expiry

### 4.2 Cache Invalidation
- [ ] TTL-based — simple, stale window proportional to TTL
- [ ] Event-driven invalidation — DB event triggers cache delete (via Kafka/CDC)
- [ ] Version-based / key versioning — embed version in key, old key just expires
- [ ] Write-invalidate vs write-update — update vs delete on write
- [ ] Cache stampede / thundering herd — many requests hit DB simultaneously after expiry
  - Solution: mutex lock (only one request refills), probabilistic early expiry, background refresh

### 4.3 Cache Placement
- [ ] Client-side cache — browser, mobile. HTTP Cache-Control headers.
- [ ] CDN cache — edge nodes, static assets, geo-distributed
- [ ] Application-level (in-process) — Guava Cache, Caffeine. JVM heap. No network hop.
- [ ] Distributed cache — Redis, Memcached. Shared across instances.
- [ ] Database query cache — MySQL had it, removed in 8.0 (too many problems)
- [ ] Multi-level caching — L1 in-process + L2 Redis + L3 DB

### 4.4 Cache Sizing & Eviction
- [ ] LRU — evict least recently used. Good general purpose.
- [ ] LFU — evict least frequently used. Better for skewed access patterns.
- [ ] FIFO — evict oldest. Simple but ignores access patterns.
- [ ] ARC (Adaptive Replacement Cache) — self-tuning LRU/LFU hybrid
- [ ] Cache hit ratio — target >95% for hot data. Monitor with Prometheus.

---

## PHASE 5 — MESSAGE QUEUES & EVENT STREAMING (Week 4)
File: `deep_dives/07_messaging.md`

### 5.1 Kafka Deep Dive
- [ ] Core concepts: topic, partition, offset, producer, consumer, consumer group, broker
- [ ] Partition assignment — range, round robin, sticky (default since 2.4)
- [ ] Replication factor and ISR (In-Sync Replicas) — acks=all means all ISR replicas
- [ ] Producer acks: 0 (fire and forget), 1 (leader only), all (ISR) — durability tradeoff
- [ ] Consumer lag — offset difference, monitor with kafka-consumer-groups.sh or Prometheus
- [ ] At-most-once, at-least-once, exactly-once semantics
- [ ] Idempotent producer — dedup by producer ID + sequence number
- [ ] Transactional API — atomic write across multiple partitions/topics
- [ ] Consumer group rebalancing — triggers: member join/leave, partition count change
- [ ] Partition count selection — cannot decrease, increasing causes rebalance
- [ ] Log compaction — retain last value per key, used for event sourcing / CDC
- [ ] Retention: time-based vs size-based. Compaction vs deletion.
- [ ] Kafka Streams — stateful stream processing, KTable, windowing
- [ ] Kafka Connect — source/sink connectors, Debezium for CDC
- [ ] Schema registry — Avro/Protobuf schemas, backward/forward compatibility

### 5.2 RabbitMQ vs Kafka vs SQS
- [ ] RabbitMQ — push model, smart broker, exchanges (direct/topic/fanout/headers), dead letter exchange
- [ ] Kafka — pull model, dumb broker smart consumer, replay, high throughput
- [ ] SQS — managed, at-least-once, visibility timeout, FIFO option, DLQ
- [ ] When Kafka: event sourcing, audit log, replay, high throughput, multiple consumers
- [ ] When RabbitMQ: complex routing, low latency, task queues, priority queues
- [ ] When SQS: AWS ecosystem, simplicity, serverless triggers (Lambda)

### 5.3 Pub/Sub Patterns
- [ ] Fan-out — one event, multiple consumers (SNS → multiple SQS)
- [ ] Dead letter queue — failed messages, visibility timeout exhausted
- [ ] Outbox pattern — write event and state atomically, separate publisher
- [ ] Event-driven architecture — loose coupling, eventual consistency, harder to debug
- [ ] CQRS — Command Query Responsibility Segregation (write path vs read path separate)
- [ ] Event sourcing — store events not state, rebuild state by replaying events

---

## PHASE 6 — API DESIGN (Week 3-4)
File: `deep_dives/08_api_design.md`

### 6.1 REST Design
- [ ] HTTP verbs: GET (idempotent, safe), POST (not idempotent), PUT (idempotent), PATCH, DELETE
- [ ] Idempotency — same request N times = same result as 1 time. Why PUT is idempotent, POST is not.
- [ ] Idempotency keys — client-generated UUID in header, server deduplicates
- [ ] HTTP status codes — 2xx, 3xx, 4xx (client error), 5xx (server error). Know 200/201/204/400/401/403/404/409/422/429/500/502/503/504.
- [ ] Pagination: cursor-based vs offset-based — cursor stable on insert/delete, offset is not
- [ ] API versioning: URL path (/v1/), header, query param — tradeoffs
- [ ] Rate limiting headers: X-RateLimit-Limit, X-RateLimit-Remaining, Retry-After
- [ ] HATEOAS — hypermedia links in response. Rarely used in practice.
- [ ] REST vs CRUD — REST is not CRUD. Actions can be resources too (/payments/123/refund)

### 6.2 gRPC
- [ ] Protobuf — binary wire format, schema-first, backward/forward compatible rules
- [ ] 4 streaming modes: unary, server streaming, client streaming, bidirectional
- [ ] HTTP/2 multiplexing — multiple RPCs on one connection, no HOL blocking
- [ ] gRPC vs REST: performance (binary vs JSON), strict contracts, less human-readable
- [ ] gRPC-web — browser support via proxy (Envoy)
- [ ] Interceptors — middleware for auth, logging, tracing (like HTTP middleware)
- [ ] Health check protocol — grpc.health.v1 standard
- [ ] When gRPC: internal microservices, low latency, streaming, polyglot

### 6.3 GraphQL
- [ ] Schema definition — types, queries, mutations, subscriptions
- [ ] N+1 problem — resolver fetches 1 parent + N children separately. DataLoader batches.
- [ ] DataLoader — batch + cache within a request, deduplicates
- [ ] Persisted queries — client sends hash, server looks up query. Reduces payload.
- [ ] When GraphQL: mobile clients (request exactly what you need), multiple clients, BFF
- [ ] GraphQL vs REST: flexibility vs simplicity, N+1 risk, tooling maturity

### 6.4 Webhooks
- [ ] Push vs pull — webhook is push (server calls client), polling is pull
- [ ] Delivery guarantees — at-least-once. Client must be idempotent.
- [ ] Retry with exponential backoff + jitter
- [ ] HMAC signature verification — prevent forged events
- [ ] Fan-out with Kafka → webhook workers — decouple delivery from business logic
- [ ] Webhook debugging — DLQ for failed deliveries, manual replay

---

## PHASE 7 — SECURITY (Week 5)
File: `deep_dives/09_security.md`

### 7.1 Authentication & Authorization
- [ ] Authentication (who are you) vs Authorization (what can you do)
- [ ] JWT — header.payload.signature, stateless, cannot revoke without blocklist
- [ ] JWT attacks: alg:none, RS256→HS256 confusion, weak secret brute force
- [ ] OAuth2 flows: Authorization Code, Client Credentials, Implicit (deprecated), PKCE
- [ ] OpenID Connect — OAuth2 + identity layer (ID token in addition to access token)
- [ ] Session-based auth — server-side session store (Redis), stateful, easy revoke
- [ ] API key authentication — HMAC-SHA256 signing (your Trading API Portal!)
- [ ] mTLS — both sides present certificates, mutual authentication
- [ ] RBAC (Role-Based) vs ABAC (Attribute-Based) — ABAC more flexible, harder to manage

### 7.2 Common Attacks (Know Defenses)
- [ ] SQL injection — parameterized queries / prepared statements
- [ ] XSS — Content-Security-Policy, escape output, httpOnly cookies
- [ ] CSRF — SameSite cookie, CSRF token in form
- [ ] SSRF — validate/whitelist outbound URLs, don't forward user-supplied URLs
- [ ] Path traversal — canonicalize paths, whitelist extensions
- [ ] Mass assignment — explicit field whitelisting, never bind raw request body to model
- [ ] Timing attacks on comparison — constant-time comparison for secrets
- [ ] DDoS — rate limiting, CDN/Cloudflare (your homelab uses this!), anycast

### 7.3 Secrets Management
- [ ] Never in code or environment variables in plaintext
- [ ] Vault (HashiCorp) — dynamic secrets, lease/renewal, audit log
- [ ] Cloud-native: GCP Secret Manager, AWS Secrets Manager
- [ ] Secret rotation — dynamic credentials from Vault (DB user created on demand)
- [ ] Encryption at rest — AES-256, key management with KMS
- [ ] Encryption in transit — TLS 1.3, no self-signed certs in production

---

## PHASE 8 — OBSERVABILITY (Week 5 — Your Strength)
File: `deep_dives/10_observability.md`

### 8.1 The Three Pillars
- [ ] Metrics — aggregated numerical measurements. Low storage, high cardinality problem.
- [ ] Logs — structured events. High storage. Key for debugging individual requests.
- [ ] Traces — request flow across services. Distributed context propagation.
- [ ] Why you need all three — metrics alert you, logs explain what, traces show where

### 8.2 Metrics Deep Dive
- [ ] Prometheus data model — metric name + labels (key=value pairs)
- [ ] Metric types: Counter (monotonically increasing), Gauge (up/down), Histogram (buckets), Summary (quantiles)
- [ ] Histogram vs Summary — histogram server-side aggregatable, summary is not
- [ ] PromQL — rate(), irate(), increase(), histogram_quantile(), by/without, recording rules
- [ ] Cardinality — high cardinality labels blow up Prometheus memory. Never use user_id as label.
- [ ] Push vs pull — Prometheus pulls (scrape), Graphite/InfluxDB push. Pushgateway for batch jobs.
- [ ] Alerting rules — FIRING vs PENDING, for: duration, severity labels
- [ ] Alertmanager — routing, inhibition, grouping, silences
- [ ] Thanos / Cortex / Mimir — long-term storage and global query for Prometheus
- [ ] RED method: Rate, Errors, Duration (for request-driven services)
- [ ] USE method: Utilization, Saturation, Errors (for resources like CPU/disk)
- [ ] Four Golden Signals: Latency, Traffic, Errors, Saturation

### 8.3 Logging Deep Dive
- [ ] Structured logging — JSON logs, not plaintext. Machine parseable.
- [ ] Log levels: TRACE < DEBUG < INFO < WARN < ERROR < FATAL — when to use each
- [ ] Correlation IDs — propagate across services via headers (X-Request-ID)
- [ ] Loki — label-based, store logs alongside Prometheus. LogQL queries.
- [ ] ELK stack — Elasticsearch (store) + Logstash (parse) + Kibana (viz). Expensive but powerful.
- [ ] Sampling — trace all errors, sample 1% of success. Not for logs.
- [ ] Log aggregation patterns: agent (Promtail/Fluent Bit) → aggregator → storage
- [ ] Structured logging in Go: slog (stdlib since 1.21), zerolog, zap

### 8.4 Distributed Tracing
- [ ] Trace → Spans → Parent-Child relationships
- [ ] Context propagation — W3C TraceContext headers (traceparent, tracestate)
- [ ] OpenTelemetry — vendor-neutral SDK, OTLP protocol
- [ ] Jaeger / Zipkin / Grafana Tempo — trace backends
- [ ] Sampling strategies: head-based (decided at entry), tail-based (decided after seeing full trace)
- [ ] Baggage — key-value pairs propagated through trace context
- [ ] Instrumentation: auto-instrumentation vs manual spans

### 8.5 SLO/SLA/SLI
- [ ] SLI (Service Level Indicator) — what you measure (p99 latency, error rate)
- [ ] SLO (Service Level Objective) — target (p99 < 100ms, error rate < 0.1%)
- [ ] SLA (Service Level Agreement) — contractual commitment with penalty
- [ ] Error budget — 100% - SLO = budget for risk. SRE concept.
- [ ] Burn rate — how fast you consume error budget. Alert at 5x burn rate.
- [ ] Define SLOs for trading API: p50 < 20ms, p99 < 100ms, availability > 99.95%

---

## PHASE 9 — MICROSERVICES PATTERNS (Week 5-6)
File: `deep_dives/11_microservices.md`

### 9.1 Service Communication
- [ ] Synchronous (HTTP/gRPC) — simpler, tighter coupling, cascading failures risk
- [ ] Asynchronous (Kafka/RabbitMQ) — decoupled, harder to debug, eventual consistency
- [ ] Service discovery: DNS (simple), Consul, etcd, Kubernetes Service DNS
- [ ] Circuit breaker — CLOSED → OPEN → HALF-OPEN. Resilience4j, Hystrix.
- [ ] Retry with exponential backoff + jitter — prevent thundering herd on recovery
- [ ] Timeout — always set timeouts on every outbound call. Prevent resource exhaustion.
- [ ] Bulkhead — isolate failures with thread pool per dependency. Titanic analogy.
- [ ] Fallback — graceful degradation when dependency fails

### 9.2 Data Management Patterns
- [ ] Database per service — service owns its data, no shared DB
- [ ] CQRS — separate command (write) and query (read) models
- [ ] Event sourcing — audit log as source of truth, rebuild state from events
- [ ] Outbox pattern — atomic write of state + event, separate publisher
- [ ] Saga — distributed transaction without 2PC. Choreography vs Orchestration.
- [ ] API composition — aggregate data from multiple services in API gateway / BFF
- [ ] Shared database anti-pattern — tightly coupled, schema changes break other services

### 9.3 Deployment Patterns
- [ ] Blue-green deployment — two identical environments, instant rollback
- [ ] Canary deployment — route small % to new version, monitor, gradually increase
- [ ] Feature flags — deploy code without enabling feature, toggle per user/% traffic
- [ ] Rolling deployment — replace instances one by one
- [ ] Kubernetes rolling update — maxSurge, maxUnavailable, readiness probes

### 9.4 API Gateway Patterns
- [ ] Authentication — centralized JWT/OAuth2 verification
- [ ] Rate limiting — per user/IP/API key
- [ ] Request routing — path-based, header-based
- [ ] Request transformation — header injection, body transformation
- [ ] Circuit breaking at gateway level
- [ ] BFF (Backend for Frontend) — dedicated gateway per client type (mobile/web)

---

## PHASE 10 — DATA PIPELINES (Week 6-7)
File: `deep_dives/12_data_pipelines.md`

### 10.1 Batch Processing
- [ ] ETL — Extract, Transform, Load. Nightly batch jobs (you do this at JM Financial).
- [ ] Spark — in-memory distributed processing, RDD, DataFrame, Dataset API
- [ ] Hadoop MapReduce — fault-tolerant, slower than Spark, HDFS storage
- [ ] Partitioning for batch — process data in parallel chunks, avoid skew
- [ ] Checkpointing — resume failed jobs without reprocessing everything
- [ ] Idempotent batch jobs — safe to re-run on failure

### 10.2 Stream Processing
- [ ] Event time vs processing time — watermarks handle late arrivals
- [ ] Windowing: tumbling, sliding, session windows
- [ ] Kafka Streams — stateful stream processing in Java, KTable
- [ ] Apache Flink — true streaming, low latency, stateful, exactly-once
- [ ] Spark Structured Streaming — micro-batch (default) or continuous mode
- [ ] State store — persistent state in stream processor, backed by Kafka

### 10.3 Lambda and Kappa Architecture
- [ ] Lambda: batch layer (slow, accurate) + speed layer (fast, approximate) + serving layer
- [ ] Kappa: stream-only, reprocess by replaying Kafka from beginning
- [ ] Why Kappa is preferred today — one codebase, simpler ops, Kafka retention makes replay possible

### 10.4 Change Data Capture (CDC)
- [ ] What CDC is — capture row-level changes from DB transaction log
- [ ] Debezium — Kafka Connect source connector for MySQL/PostgreSQL WAL
- [ ] Use cases: sync to Elasticsearch, invalidate cache, audit log, event sourcing
- [ ] Outbox pattern + CDC — write to outbox table, Debezium publishes to Kafka

---

## PHASE 11 — INFRASTRUCTURE (Week 7-8)
File: `deep_dives/13_infrastructure.md`

### 11.1 Containers & Docker
- [ ] Container vs VM — namespaces, cgroups, shared kernel
- [ ] Docker layers — copy-on-write, why small images matter
- [ ] Multi-stage builds — separate build and runtime layers
- [ ] Docker networking: bridge, host, overlay
- [ ] Container resource limits — CPU (shares/quota), memory (OOM killer)

### 11.2 Kubernetes
- [ ] Pod — smallest deployable unit, one or more containers, shared network/storage
- [ ] Deployment → ReplicaSet → Pods — desired state, reconciliation loop
- [ ] Service types: ClusterIP, NodePort, LoadBalancer, ExternalName
- [ ] Ingress — L7 routing, TLS termination, host/path routing
- [ ] ConfigMap and Secret — configuration injection
- [ ] PersistentVolume / PersistentVolumeClaim — storage lifecycle
- [ ] Horizontal Pod Autoscaler (HPA) — scale on CPU/memory/custom metrics
- [ ] Vertical Pod Autoscaler (VPA) — right-size requests/limits
- [ ] KEDA — event-driven autoscaling (scale on Kafka lag, queue depth)
- [ ] DaemonSet — one pod per node (log agents, monitoring)
- [ ] StatefulSet — stable network identity, ordered pod management (DBs)
- [ ] Resource requests vs limits — scheduler uses requests, OOM kills on limit exceed
- [ ] Liveness vs readiness vs startup probes — what each controls
- [ ] Pod disruption budgets — minimum available during rolling updates
- [ ] Taints and tolerations / Node affinity — pod placement control
- [ ] RBAC in K8s — ServiceAccount, Role, ClusterRole, RoleBinding

### 11.3 Service Mesh
- [ ] Sidecar pattern — Envoy proxy alongside every service
- [ ] Istio — control plane (Istiod), data plane (Envoy), service registry
- [ ] mTLS everywhere — automatic certificate management
- [ ] Traffic management — virtual services, destination rules, canary via weight
- [ ] Observability — automatic metrics, logs, traces without code changes
- [ ] Service mesh vs API gateway — internal vs external traffic

### 11.4 Infrastructure as Code
- [ ] Terraform — declarative HCL, plan/apply, state management, providers
- [ ] Terraform modules — reusable components, remote state in GCS/S3
- [ ] Helm — Kubernetes package manager, templates, values files
- [ ] GitOps (ArgoCD / Flux) — Git as source of truth, automatic reconciliation
- [ ] Immutable infrastructure — never modify in place, replace instead

---

## PHASE 12 — REAL SYSTEM DESIGNS (Week 8-12)
File: `real_systems/` — one file per system

### Tier 1 — Must Know Cold (No notes, 45 min, full design)
- [ ] Design URL Shortener — hashing, 301 vs 302, analytics, custom aliases
- [ ] Design Rate Limiter — 5 algorithms, Redis+Lua, distributed, sliding window
- [ ] Design Chat System — WebSocket, fan-out, offline messages, read receipts
- [ ] Design Notification System — Kafka fan-out, push/email/SMS adapters, user preferences
- [ ] Design Feed System (Twitter/Instagram) — push vs pull vs hybrid fan-out
- [ ] Design Payment Gateway — idempotency, exactly-once, webhooks, PCI, retry
- [ ] Design Key-Value Store — consistent hashing, replication, CRDT
- [ ] Design Search Autocomplete — trie vs inverted index, prefix caching, ranking
- [ ] Design Web Crawler — politeness, BFS, dedup, URL frontier, robots.txt
- [ ] Design YouTube/Netflix — CDN, adaptive bitrate streaming, video processing pipeline

### Tier 2 — Know Well (45 min design, may use notes for edge cases)
- [ ] Design Distributed Cache (Redis) — eviction, consistency, cluster
- [ ] Design Ride-Sharing (Uber/Ola) — geo-hashing, matching, surge pricing
- [ ] Design Hotel Booking — concurrency, double booking prevention, distributed lock
- [ ] Design Stock Exchange / Order Book — matching engine, price-time priority, low latency
- [ ] Design Fraud Detection — rule engine + ML, feature store, real-time scoring
- [ ] Design Ledger / Accounting System — double-entry, immutable, idempotency
- [ ] Design Distributed Message Queue (Kafka) — know the internal design
- [ ] Design Google Drive / Dropbox — chunking, dedup, sync conflict, delta sync
- [ ] Design Instagram — photo upload, CDN, feed generation, story expiry
- [ ] Design Metrics Monitoring (Prometheus) — time-series DB, scrape model, alerting

### Tier 3 — Awareness Level (can discuss tradeoffs, not full design)
- [ ] Design Google Maps — graph shortest path, tile rendering, ETA
- [ ] Design Typeahead / Autocomplete — tries, consistent hashing for query routing
- [ ] Design API Gateway — routing, auth, rate limiting, transformation
- [ ] Design Distributed Job Scheduler — task assignment, exactly-once execution
- [ ] Design Recommendation System — collaborative filtering, content-based, model serving
- [ ] Design Ad Click Aggregation — exactly-once counting, time windowing, Flink

---

## PHASE 13 — FINTECH SPECIFICS (Your Moat — Week 9-10)
File: `concepts/` — one deep file per system

### Fintech System Designs (You have real experience — use it)
- [ ] Payment Gateway (Razorpay-level) — deep_dives/fintech_payment_gateway.md
- [ ] Rate Limiter (Your resume item) — concepts/rate_limiter_design.md (exists)
- [ ] Trading Order Book — concepts/order_book_design.md
- [ ] Fraud Detection System — concepts/fraud_detection.md
- [ ] Double-Entry Ledger — concepts/ledger_system_design.md
- [ ] KYC/AML Pipeline — concepts/kyc_pipeline.md
- [ ] Portfolio Valuation Engine — concepts/portfolio_valuation.md (your BOD batch!)
- [ ] Real-time P&L calculation — concepts/realtime_pnl.md
- [ ] Market Data Feed distribution — concepts/market_data_feed.md
- [ ] Risk Engine — margin calculation, circuit breakers, position limits

### Fintech-Specific Concepts (Must know if applying to fintech)
- [ ] Idempotency in payments — exactly-once, client-generated key, DB unique constraint
- [ ] Double-entry bookkeeping — every debit = credit, immutable entries, balance = sum of entries
- [ ] T+1 / T+2 settlement — trade vs settlement date, implications for system state
- [ ] SEBI regulations for trading platforms — order validation, circuit breakers
- [ ] PCI-DSS compliance — cardholder data, never store CVV, tokenization
- [ ] UPI / NPCI integration — VPA resolution, mandate, collect flow
- [ ] Reconciliation — daily matching of internal records vs exchange/bank records

---

## PHASE 14 — ADVANCED TOPICS (Week 10-12)
File: `deep_dives/14_advanced.md`

### 14.1 Multi-Region Architecture
- [ ] Active-active vs active-passive vs active-active-active
- [ ] Data residency requirements — GDPR, RBI data localization
- [ ] Cross-region replication latency — light travels at ~200ms across globe
- [ ] Conflict resolution in multi-region writes — LWW, CRDTs, application-level merge
- [ ] Global load balancing — Route53 latency routing, Cloudflare Argo

### 14.2 Scaling Patterns
- [ ] Vertical scaling (scale-up) — bigger machine, limited ceiling, no downtime risk
- [ ] Horizontal scaling (scale-out) — add machines, stateless preferred
- [ ] Scale cube (AKF) — X-axis (clone), Y-axis (functional decomposition), Z-axis (data partition)
- [ ] Read replicas — scale reads, not writes
- [ ] CQRS for scale — read model optimized separately
- [ ] Database proxies (ProxySQL, PgBouncer) — connection multiplexing

### 14.3 Performance Optimization (Your Strength)
- [ ] Profiling — CPU (sampling/instrumentation), memory (heap dump), goroutine (Go pprof)
- [ ] Flamegraph — visualize CPU hotspots
- [ ] Query optimization — EXPLAIN ANALYZE, missing indexes, N+1, batch fetch
- [ ] Caching strategy for your bottleneck — L1/L2/L3 hierarchy
- [ ] Connection pool tuning — HikariCP maximumPoolSize = (CPU cores * 2) + effective spindle count
- [ ] Thread pool sizing — CPU-bound: cores+1; I/O-bound: Little's Law (λ * W)
- [ ] GC tuning — G1GC vs ZGC vs Shenandoah for low latency
- [ ] Async vs sync I/O — Java NIO, Go goroutines, Node event loop

### 14.4 Reliability Engineering
- [ ] Chaos engineering — Netflix Chaos Monkey, controlled failure injection
- [ ] Game day exercises — simulate outages, test runbooks
- [ ] Runbooks — step-by-step incident response, automate where possible
- [ ] Post-mortems — blameless, 5 whys, action items with owners
- [ ] SLO-based alerting — burn rate alerts, not threshold alerts
- [ ] Graceful degradation — what features to disable when downstream is slow

---

## MASTERY CHECKLIST — When You're Ready to Dominate

You're ready when you can:

### Core Questions (All Must Be Yes)
- [ ] Explain why Cassandra chooses A over C in CAP, and when that's wrong for your use case
- [ ] Design a payment system with exactly-once semantics, from scratch, in 45 minutes
- [ ] Explain the difference between linearizability and sequential consistency with examples
- [ ] Design a system that processes 1M events/sec using Kafka, Flink, and Redis
- [ ] Explain why Raft uses term numbers and what happens when two candidates both get 50% of votes
- [ ] Implement a distributed rate limiter that works across 100 instances using Redis+Lua
- [ ] Explain HikariCP tuning parameters and derive the correct pool size for your BOD batch
- [ ] Design observability for a new microservice from day 0 (metrics, logs, traces, alerts, SLOs)
- [ ] Explain the tradeoff between read-your-writes and eventual consistency for a trading app
- [ ] Design a system that never loses a financial transaction even if 2 of 3 nodes die simultaneously

### System Design Speed Test (No Notes)
Can you complete these in 45 minutes with all tradeoffs:
- [ ] Design Twitter feed
- [ ] Design Razorpay
- [ ] Design Zepto (dark store logistics)
- [ ] Design Groww (mutual fund platform)
- [ ] Design CRED (credit card bill payment)

---

## STUDY SCHEDULE WITHIN THIS CURRICULUM

| Week | Focus | Files to Create/Study |
|------|-------|----------------------|
| 1 | Networking + CAP + Consistency | deep_dives/01-03 |
| 2 | Databases (SQL+NoSQL deep) | deep_dives/04 |
| 3 | Caching + API Design + Redis | deep_dives/05,06,08 |
| 4 | Kafka + Distributed Systems | deep_dives/07,05 |
| 5 | Security + Observability | deep_dives/09,10 |
| 6 | Microservices + Data Pipelines | deep_dives/11,12 |
| 7 | Infrastructure (K8s deep) | deep_dives/13 |
| 8 | Real Systems Tier 1 | real_systems/ |
| 9 | Real Systems Tier 2 | real_systems/ |
| 10 | Fintech Specifics | concepts/ (fintech files) |
| 11 | Advanced + Multi-Region | deep_dives/14 |
| 12 | Mock sessions + Gaps | mock_sessions/ |

**Daily habit:** 1 concept deep-dive + 1 system design (timed 45 min) starting Week 8.

---

## RESOURCES (Priority Order)

### Books
1. **Designing Data-Intensive Applications** (Kleppmann) — Read every page. The Bible.
2. **System Design Interview Vol 1** (Alex Xu) — Interview-format practice
3. **System Design Interview Vol 2** (Alex Xu) — Advanced systems
4. **Database Internals** (Petrov) — Storage engines deep dive
5. **Understanding Distributed Systems** (Roberto Vitillo) — Free online, modern and practical
6. **The Art of Scalability** (Abbott & Fisher) — Scale cube and org patterns

### Online
- ByteByteGo newsletter + YouTube — Alex Xu's weekly system design
- highscalability.com — Real architecture teardowns (Slack, Discord, Notion)
- Martin Kleppmann's blog — DDIA author, bleeding-edge distributed systems
- Confluent blog — Kafka internals and patterns
- AWS Architecture Blog — real-world patterns
- Google SRE Book (free online) — SLO/error budget/reliability engineering

### Practice
- excalidraw.com — whiteboard (use for every mock session)
- pramp.com — free peer mock interviews
- interviewing.io — paid, highest quality
- systemdesign.one — newsletter with real-world design breakdowns
