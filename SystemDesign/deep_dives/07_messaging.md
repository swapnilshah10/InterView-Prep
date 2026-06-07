# Messaging & Event Streaming Deep Dive

## Kafka Internals (Go PhD Level)

### Core Architecture
```
Producer → [Topic: orders, Partitions: 0,1,2] → Consumer Group A
                                               → Consumer Group B (independent)

Broker 1: Partition 0 (Leader), Partition 1 (Follower)
Broker 2: Partition 1 (Leader), Partition 0 (Follower)  
Broker 3: Partition 2 (Leader)
```

**Key invariants:**
- One partition = one leader broker at any time (Raft since Kafka 3.x, ZooKeeper before)
- Messages within a partition are totally ordered (by offset)
- Ordering across partitions: NOT guaranteed
- Consumers within a group: each partition → exactly one consumer
- Consumers across groups: independent, each group has its own offsets

### Producer Deep Dive

**acks setting — durability vs throughput:**
```
acks=0   # fire and forget. No wait for any ACK. Highest throughput, can lose data.
acks=1   # wait for leader to write to its log. Loss if leader fails before replication.
acks=all # wait for all ISR replicas to write. No data loss if ISR contains majority.
         # (set min.insync.replicas=2 to prevent single-node "all")
```

**Batching (critical for throughput):**
```
linger.ms=5         # wait up to 5ms to batch more messages
batch.size=16384    # 16KB batch (default). Larger = better throughput, more latency.
compression.type=snappy  # compress batch. snappy=fast, lz4=faster, zstd=best ratio
```

**Idempotent Producer:**
```java
props.put("enable.idempotence", true);
// Producer gets unique ProducerID (PID)
// Each message has sequence number per partition
// Broker deduplicates: if same PID + sequence received twice, drop duplicate
// Safe to retry on timeout without duplicate messages
```

**Transactional Producer (exactly-once):**
```java
props.put("transactional.id", "payment-processor-1");
producer.initTransactions();
producer.beginTransaction();
producer.send(new ProducerRecord<>("payments", key, value));
producer.send(new ProducerRecord<>("audit-log", key, auditValue));
producer.commitTransaction(); // atomic — both topics get both messages, or neither
```

### Consumer Deep Dive

**Consumer group rebalancing triggers:**
- Member joins group (new consumer instance starts)
- Member leaves group (graceful shutdown)
- Member crashes (heartbeat timeout — session.timeout.ms, default 45s)
- Partition count changes
- Subscription pattern change

**Rebalancing types:**
- **Eager (Stop the World):** All consumers revoke all partitions → rebalance → reassign
  Gap in processing during rebalance. Old default.
- **Cooperative (Incremental):** Only move partitions that need to move. No full stop.
  Kafka 2.4+, enable with `partition.assignment.strategy=CooperativeStickyAssignor`

**Offset management:**
```
auto.offset.reset=earliest  # start from beginning (replay all history)
auto.offset.reset=latest    # start from now (miss historical messages)
enable.auto.commit=true     # commit every auto.commit.interval.ms (at-least-once)
enable.auto.commit=false    # manual commit after processing (exactly-once pattern)
```

**Exactly-once processing pattern:**
```java
while (true) {
    ConsumerRecords<String, String> records = consumer.poll(Duration.ofMillis(100));
    for (ConsumerRecord<String, String> record : records) {
        process(record);  // idempotent processing logic
    }
    consumer.commitSync(); // only commit after processing succeeds
}
// If crash between process() and commitSync(): reprocess on restart (idempotency required)
```

### Log Compaction

Normal retention: delete messages after retention.ms or retention.bytes.
Compaction: keep only **last value per key** forever (or until null tombstone).

```
Log before compaction:  K1:V1, K2:V2, K1:V3, K3:V4, K2:null
Log after compaction:   K1:V3, K3:V4   (K2 deleted via tombstone, K1 latest value kept)
```

**Use cases:**
- Event sourcing snapshots (last state per entity)
- Kafka as database replica (CDC from MySQL → Kafka compacted topic = eventually consistent replica)
- User preferences / settings topics

### Kafka Consumer Lag Monitoring

```bash
kafka-consumer-groups.sh --bootstrap-server localhost:9092 \
  --describe --group payment-processor

GROUP           TOPIC     PARTITION  CURRENT-OFFSET  LOG-END-OFFSET  LAG
payment-proc    payments  0          1234            1250            16
payment-proc    payments  1          988             988             0
```

Alert when LAG > threshold. Monitor with Kafka JMX exporter → Prometheus → Grafana.

### Partition Count Selection

**Rules:**
- Cannot decrease partition count after creation
- Increasing causes rebalance (acceptable downtime or use cooperative rebalancer)
- Each partition = one consumer in a group → partitions ≥ max consumers you'll ever want
- Partitions per broker: keep < 4000 for stability (controller load)

**Sizing formula:**
```
target throughput per topic (MB/s) ÷ throughput per partition (MB/s) = partition count
Example: 500 MB/s target, 50 MB/s per partition → 10 partitions
Add buffer: 15-20 partitions
```

---

## Exactly-Once Semantics: The Full Picture

| Guarantee | How | Trade-off |
|-----------|-----|-----------|
| At-most-once | Don't retry on failure | Can lose messages |
| At-least-once | Retry on failure, idempotent consumer | Can process duplicate |
| Exactly-once | Idempotent producer + transactional + idempotent consumer | Complexity, 2x latency |

**In practice: at-least-once + idempotent consumer is sufficient for most systems.**
True exactly-once only needed for financial transactions where double-processing = double charge.

---

## Kafka Schema Registry

**Problem:** Producer sends schema v1, consumer expects v1. Schema changes break consumers.

**Solution:** Schema registry stores schemas (Avro/Protobuf/JSON Schema).
Message format: `[magic byte][schema ID 4 bytes][serialized data]`

**Compatibility rules:**
- **Backward:** New schema can read data written with old schema (add optional fields with defaults)
- **Forward:** Old schema can read data written with new schema (add only optional fields)
- **Full:** Both backward and forward

**Rule for safe evolution:**
- Add fields: always optional with default value
- Remove fields: never remove required fields
- Change types: never (breaking change even with registry)

---

## Kafka vs RabbitMQ vs SQS — Decision Matrix

### When Kafka
- Replay required (new consumer needs historical messages)
- Multiple independent consumer groups (each gets all messages)
- High throughput (>100K msg/s)
- Ordered processing per key
- Stream processing (Kafka Streams/Flink reads from Kafka)
- Event sourcing / audit log

### When RabbitMQ
- Complex routing (topic exchanges with wildcard patterns, headers exchange)
- Priority queues (AMQP supports message priority)
- Push model (broker pushes to consumer, consumer controls prefetch)
- Per-message acknowledgement / negative acknowledgement (nack + requeue)
- Mature dead letter exchange configuration
- Lower throughput, higher routing complexity

### When SQS
- Already in AWS ecosystem (Lambda triggers, IAM integration)
- Serverless (Lambda scales consumers automatically based on queue depth)
- Visibility timeout model (message hidden during processing, auto-returned on failure)
- FIFO guaranteed order within message group
- Simple fan-out: SNS → multiple SQS queues

### When Google Pub/Sub
- GCP ecosystem
- At-least-once delivery, global topics
- No ordering within topic (unless ordering keys)
- Managed, no ops

---

## Dead Letter Queue (DLQ)

Message cannot be processed → goes to DLQ for investigation.

### When a Message Goes to DLQ
1. Max delivery attempts exceeded (e.g., 3 retries with backoff)
2. Message processing threw unrecoverable exception (deserialization failure)
3. Visibility timeout expired multiple times (SQS)

### DLQ in Kafka
```java
// Catch processing exception, publish to DLQ topic
try {
    process(record);
} catch (UnrecoverableException e) {
    producer.send(new ProducerRecord<>("payments.DLQ", record.key(), record.value()));
    consumer.commitSync(); // don't reprocess this message
}
```

### DLQ Monitoring & Replay
- Alert when DLQ has messages (should always be empty in healthy system)
- Manual inspection → fix bug → replay from DLQ back to main topic
- Or: automated replay with rate limiting

---

## Event-Driven Architecture Patterns

### Fan-Out Pattern
```
OrderPlaced event → Kafka
  → Consumer Group: InventoryService (reserve stock)
  → Consumer Group: NotificationService (email confirmation)
  → Consumer Group: AnalyticsService (update dashboards)
  → Consumer Group: LoyaltyService (award points)
```

Each service is independent. Adding new consumer requires zero changes to producer.

### CQRS (Command Query Responsibility Segregation)

Separate write model (commands) from read model (queries).

```
Command side:  POST /orders → OrderService → writes to PostgreSQL → publishes OrderCreated event
Query side:    OrderProjectionService → consumes OrderCreated → writes to Elasticsearch read model
               GET /orders/{id} → reads from Elasticsearch (optimized for queries)
```

**Why:** Write model normalized for integrity. Read model denormalized for performance.
Multiple read models for different query patterns. Scale independently.

### Event Sourcing

Store sequence of events (not current state). Rebuild state by replaying events.

```
Events stored:
1. AccountOpened { customerId: 123, timestamp: T1 }
2. DepositMade { amount: 10000, timestamp: T2 }
3. WithdrawalMade { amount: 3000, timestamp: T3 }
4. DepositMade { amount: 5000, timestamp: T4 }

Current balance = 10000 - 3000 + 5000 = 12000

Audit log: free (events are the log)
Time travel: replay up to any point in history
Debugging: exact sequence of what happened
```

**Problems:**
- Eventually consistent read models (event processing has lag)
- Schema evolution (old events must still be processable)
- Snapshots needed for long event histories (don't replay 10M events to get balance)

**Snapshot pattern:**
```
Every N events, write snapshot: { balance: 12000, as_of_event_id: 4 }
On read: load latest snapshot + replay events since snapshot
```

---

## Backpressure

When consumer is slower than producer → buffer fills → OOM → crash.

### Kafka Native Backpressure
- Consumer controls its own polling rate (`poll()` is pull-based)
- If consumer is slow, it just doesn't poll — producer sees no effect
- Messages accumulate in Kafka's durable log (limited by retention config)
- No OOM on consumer side (pull model naturally handles backpressure)

### RabbitMQ / Push-Based Backpressure
```java
channel.basicQos(prefetchCount: 10); // consumer gets max 10 unacked messages
// If 10 unacked, broker stops sending. Automatic backpressure.
```

### Application-Level Backpressure
Reactive Streams (Project Reactor, RxJava): `request(n)` — consumer requests N items.
Go channels: buffered channel — sender blocks when buffer full (natural backpressure).
