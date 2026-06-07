# Data Pipelines Deep Dive

## Batch Processing

### Your BOD Batch — The Technical Story
Your biggest resume item: 40 min → 8 min (3-6M records).
Know this at PhD level. Every interviewer will dig into it.

```
Original architecture (40 min):
  Single thread, sequential processing
  For each customer:
    SELECT holdings WHERE customer_id = X  → N+1 query pattern
    Compute derived fields
    INSERT/UPDATE results
  3M customers × ~800ms per customer (including DB roundtrips) = 40 min

Optimized architecture (8 min):
  ThreadPoolExecutor with N=16 threads
  Split 3M customer IDs into 16 equal chunks
  Each thread:
    Batch SELECT: WHERE customer_id IN (chunk of 10,000 IDs)  → bulk fetch
    Compute derived fields in memory
    Batch INSERT/UPDATE: batch size 1000 records per statement
  
  Threading model:
    I/O bound (DB reads/writes): N = 2 × CPU_cores = 16 threads
    HikariCP pool: maximumPoolSize = 16 (one per thread)
    
  Time reduction:
    16× parallelism: 40/16 = 2.5 min baseline
    N+1 → batch query: 10× fewer DB roundtrips
    Batch write: 5× fewer write roundtrips
    Result: ~8 min (better than 2.5 min due to query optimization savings)
```

### ETL Pattern (Extract, Transform, Load)
```
Extract: Read from source (DB, S3, Kafka, API)
Transform: Business logic (validation, enrichment, aggregation)
Load: Write to destination (DB, S3, data warehouse, search index)

For your BOD batch:
  Extract: PostgreSQL holdings + customer master data
  Transform: Compute portfolio value, unrealized P&L, sector allocation
  Load: Write back to reporting DB + push to Redis for dashboard
```

### Idempotent Batch Jobs (Critical)
```
Batch jobs fail. Hardware fails. Network fails. Budget is exhausted.
Job must be safe to re-run without corrupting data.

Techniques:
1. Upsert instead of insert:
   INSERT INTO holdings_snapshot ... ON CONFLICT (customer_id, date) DO UPDATE SET ...

2. Write to staging table first, swap atomically:
   INSERT INTO holdings_snapshot_staging ...
   BEGIN;
   DROP TABLE holdings_snapshot;
   ALTER TABLE holdings_snapshot_staging RENAME TO holdings_snapshot;
   COMMIT;

3. Track job state:
   batch_runs: { id, date, status, last_processed_customer_id }
   On restart: continue from last_processed_customer_id
```

---

## Stream Processing

### Event Time vs Processing Time
```
Event time: when the event actually occurred (in the source system)
Ingestion time: when the event arrived at Kafka
Processing time: when the stream processor processes the event

Problem: events arrive out of order due to network delays, mobile offline sync, etc.
Example: User makes trade at 10:00:00 (event time).
         Mobile app offline, syncs at 10:05:00 (ingestion time).
         Processor running at 10:06:00 (processing time).

If you aggregate by processing time window: this trade appears in 10:05 window.
If you aggregate by event time window: this trade appears in 10:00 window (correct).
```

### Watermarks (Handling Late Data)
```
Watermark: "I believe all events before time T have been received."
           All events with event_time < T can be finalized.

Conservative watermark: max(event_time seen) - 5 minutes
  → Wait 5 min for late arrivals before finalizing window
  → More complete, higher latency

Aggressive watermark: max(event_time seen) - 10 seconds
  → Only wait 10s for late arrivals
  → Lower latency, some late data dropped or goes to late data stream

Late data: events arriving after watermark passed their window
  → Option 1: drop silently
  → Option 2: update the window result (allowed in Flink)
  → Option 3: route to separate "late events" topic for manual handling
```

### Windowing Types
```
Tumbling window (fixed, non-overlapping):
  |--1min--|--1min--|--1min--|
  Events: [T0-T60), [T60-T120), [T120-T180)
  Use: hourly aggregations, billing periods

Sliding window (overlapping):
  |----5min----|
       |----5min----|
            |----5min----|
  Events at T=1min included in windows starting at T=-4m, -3m, -2m, -1m, 0
  Use: rolling averages, moving metrics

Session window (activity-based):
  |----session----|gap|---session---|
  Session ends after N minutes of inactivity
  Use: user session analytics, behavioral segmentation

Global window:
  All events in one window, never closes
  Use with custom trigger (e.g., fire every N events, or on external trigger)
```

---

## Apache Kafka Streams

### Stateful vs Stateless Processing
```java
// Stateless: map each event independently
KStream<String, Order> orders = builder.stream("orders");
KStream<String, EnrichedOrder> enriched = orders.mapValues(order -> enrich(order));

// Stateful: aggregate with state stored in local RocksDB
KTable<String, Long> orderCountPerUser = orders
    .groupBy((key, order) -> order.getUserId())
    .count(Materialized.as("order-count-store"));

// Join stream with table (enrich stream with reference data)
KTable<String, UserProfile> userProfiles = builder.table("user-profiles");
KStream<String, EnrichedOrder> enriched = orders.join(userProfiles,
    (order, user) -> new EnrichedOrder(order, user),
    Joined.with(Serdes.String(), orderSerde, userSerde));
```

### KTable vs KStream
```
KStream: unbounded sequence of events (each record is independent)
KTable: changelog stream that represents current state (each record is an update to same key)

KTable is like a replicated DB table.
KStream is like a log of events.

KTable in memory: backed by RocksDB (disk), can be queried (Interactive Queries).
KTable store: each partition's state owned by one Kafka Streams instance.
```

---

## Apache Flink

### Why Flink over Kafka Streams
```
Kafka Streams: library in your Java app. No separate cluster. Good for moderate scale.
Flink: separate distributed compute cluster. Better for:
  - Sub-second latency requirements
  - Complex stateful operations (joins across streams)
  - Exactly-once processing guarantees (Chandy-Lamport checkpointing)
  - Very high throughput (100K+ events/sec per task)
  - SQL on streams (Flink SQL)
```

### Flink Exactly-Once (Checkpointing)
```
Chandy-Lamport distributed snapshot algorithm:
1. Job Manager triggers checkpoint (every N seconds)
2. Source operators inject barrier into stream (special marker)
3. Operators receiving barrier take snapshot of their state to durable storage (S3/HDFS)
4. Sink operators commit to output (Kafka transactional commit)
5. Job Manager records checkpoint as complete

On failure:
  Restart from last complete checkpoint
  All operators restore state from checkpoint
  Source seeks Kafka offset back to checkpoint position
  Reprocess from that offset

Exactly-once: event processed exactly once (state updated once, output committed once)
At-least-once: may process and output multiple times (simpler, lower latency)
```

---

## Lambda Architecture vs Kappa Architecture

### Lambda Architecture
```
         ┌─────────────────────────────────────────┐
Input → Kafka ──→ Batch Layer (Spark, nightly) ──→ Batch View
                │                                        ↓
                └──→ Speed Layer (Flink, real-time) → Serving DB ← Query
                                                    Speed View ↗
```

- Batch layer: accurate, high latency (hourly/nightly)
- Speed layer: approximate, low latency (seconds)
- Serving layer: merges both views for queries

**Problems:**
- Two codebases: same logic implemented in Spark and Flink. Bugs in one not in other.
- Operational complexity: two separate systems to maintain, monitor, scale.
- Eventual consistency: batch layer corrects speed layer errors, but delay.

### Kappa Architecture (Preferred Today)
```
Input → Kafka (long retention) ──→ Stream Processor (Flink) ──→ Serving Store
                                                                      ↑
For reprocessing: create new consumer group, replay from beginning ───┘
```

- One codebase: stream processor only
- Reprocessing: replay Kafka from beginning with new consumer group
- Correct output replaces old output in serving store

**Why Kappa wins today:**
- Kafka now supports long retention (TB-scale with tiered storage)
- Flink handles both batch and streaming (same API)
- Less operational complexity

### When Lambda Is Still Used
- Historical data predates Kafka (data in HDFS/S3, cannot replay from Kafka)
- Regulatory requirement: batch reconciliation run must use batch compute
- Team has deep Spark expertise, streaming is new

---

## Change Data Capture (CDC)

### What CDC Is
```
Instead of polling DB (SELECT WHERE updated_at > last_run):
  → Read DB transaction log (WAL in PostgreSQL, binlog in MySQL)
  → Get row-level changes in real time

Events emitted:
  { op: "c", table: "orders", after: {id: 123, status: "COMPLETED", ...} }  // create
  { op: "u", table: "orders", before: {...}, after: {id: 123, status: "SHIPPED", ...} }  // update
  { op: "d", table: "orders", before: {id: 123, ...} }  // delete
```

### Debezium Architecture
```
PostgreSQL → Debezium Connector (Kafka Connect) → Kafka topic (orders.public.orders)
                                                         ↓
                                             Elasticsearch Sync Consumer
                                             Cache Invalidation Consumer
                                             Audit Log Consumer
```

### PostgreSQL Logical Replication Setup
```sql
-- PostgreSQL side:
ALTER SYSTEM SET wal_level = logical;
-- Restart PostgreSQL

CREATE PUBLICATION debezium_pub FOR TABLE orders, customers, payments;

-- Debezium connector config:
{
  "name": "postgres-connector",
  "config": {
    "connector.class": "io.debezium.connector.postgresql.PostgresConnector",
    "database.hostname": "postgres",
    "database.dbname": "trading_db",
    "database.user": "debezium",
    "table.include.list": "public.orders,public.payments",
    "plugin.name": "pgoutput",
    "slot.name": "debezium_slot",
    "publication.name": "debezium_pub",
    "topic.prefix": "trading"
  }
}
```

### Outbox Pattern + CDC
```
Problem: Write to DB and publish to Kafka atomically.

Solution:
1. Write business state + event to outbox table in same DB transaction:
   BEGIN;
   UPDATE orders SET status='COMPLETED' WHERE id=123;
   INSERT INTO outbox_events (aggregate_id, event_type, payload) 
     VALUES (123, 'ORDER_COMPLETED', '{"orderId":123,...}');
   COMMIT;

2. Debezium monitors outbox_events table via CDC
3. On INSERT: Debezium publishes to Kafka
4. No dual-write problem. Kafka gets every committed event exactly once.
```

---

## Data Warehousing

### OLTP vs OLAP
```
OLTP (Online Transaction Processing) — your PostgreSQL:
  - Many small transactions
  - Row-oriented storage (fast for single row reads/writes)
  - High write throughput
  - Normalized schema

OLAP (Online Analytical Processing) — reporting, analytics:
  - Few large aggregation queries
  - Columnar storage (fast for column scans: SUM(revenue) reads only revenue column)
  - Read-heavy, batch writes
  - Denormalized star/snowflake schema
  - Examples: ClickHouse, BigQuery, Redshift, Snowflake
```

### Columnar Storage (Why OLAP is Fast)
```
Row storage (OLTP): [id=1, name="Alice", revenue=100, date=2024-01-01] [id=2, ...]
  Full row must be read even if you only want revenue column.

Column storage (OLAP): [1, 2, 3, ...] [Alice, Bob, ...] [100, 200, ...] [2024-01-01, ...]
  SELECT SUM(revenue) reads only the revenue column.
  Excellent compression (same-type values, sorted = RLE encoding).
  
For 1B rows, SELECT SUM(revenue):
  Row storage: read 1B × 200 bytes = 200 GB
  Columnar: read 1B × 8 bytes = 8 GB (25× less I/O)
```

### ClickHouse (Common in Indian Fintech)
```sql
-- MergeTree family: the primary table engine
CREATE TABLE orders (
    order_id    UUID,
    user_id     UInt64,
    amount      Decimal(18, 2),
    created_at  DateTime,
    status      LowCardinality(String)
) ENGINE = MergeTree()
  PARTITION BY toYYYYMM(created_at)    -- partition by month
  ORDER BY (user_id, created_at)       -- sort key (affects compression, query speed)
  TTL created_at + INTERVAL 2 YEAR;   -- auto-delete old data

-- ReplacingMergeTree: deduplication by key (eventual, not immediate)
-- AggregatingMergeTree: pre-aggregate on merge (for materialized views)
-- ReplicatedMergeTree: ClickHouse's replication (ZooKeeper-based)

-- Materialized view (continuously aggregated):
CREATE MATERIALIZED VIEW daily_revenue
ENGINE = SummingMergeTree()
ORDER BY (date, user_id)
AS SELECT
    toDate(created_at) as date,
    user_id,
    sum(amount) as total_revenue,
    count() as order_count
FROM orders
GROUP BY date, user_id;
```
