# CAP Theorem + PACELC + Consistency Models

## CAP Theorem

**You can only guarantee 2 of 3:**
- **C**onsistency — every read sees the most recent write (or an error)
- **A**vailability — every request gets a response (not guaranteed to be latest data)
- **P**artition Tolerance — system works despite network partition between nodes

**Critical insight:** In any distributed system, network partitions WILL happen.
You cannot opt out of P. So the real choice is: **CP or AP during a partition**.

### When Network Partition Occurs:
**Choose CP:** Refuse to serve stale data. Return error. Wait for partition to heal.
- ZooKeeper, HBase, Redis (strict), etcd
- **For:** financial systems, leader election, anything requiring correctness

**Choose AP:** Serve possibly stale data. Stay available.
- Cassandra, CouchDB, DynamoDB, CouchDB
- **For:** social media, search, analytics, anything where freshness < availability

### What CAP Does NOT Tell You:
- Does not apply to single-node systems (no partition to tolerate)
- Does not tell you what to do when there's NO partition (PACELC covers this)
- C in CAP = linearizability, not SQL ACID consistency

---

## PACELC Theorem (Extends CAP)

**During Partition (P):** Choose between Availability (A) and Consistency (C) — same as CAP
**During Else (E) — normal operation:** Choose between Latency (L) and Consistency (C)

```
System      | Partition | Normal Operation
------------|-----------|------------------
Cassandra   | PA        | EL (low latency, eventual consistency)
DynamoDB    | PA        | EL (configurable, default eventual)
PostgreSQL  | PC        | EC (wait for sync, consistent)
CockroachDB | PC        | EC (Raft consensus, linearizable)
MongoDB     | PA/PC*    | EL/EC* (configurable)
ZooKeeper   | PC        | EC (sequential consistency)
```

*Configurable write concern

### Why This Matters in Interviews
You'll be asked: "Why did you choose Cassandra for X?"
Wrong answer: "It scales."
Right answer: "The read pattern is time-series, write throughput is >100K/s, and we can tolerate
eventual consistency. Cassandra's LSM tree write path and tunable consistency (QUORUM writes
for important data, ONE for analytics) fits. We accept the tradeoff that a read might not see
the absolute latest write by milliseconds."

---

## Consistency Models (Strength Order: Strongest → Weakest)

### 1. Linearizability (Strongest)
- Once a write completes, all subsequent reads across all nodes see it
- Operations appear instantaneous at some point between start and end
- Most expensive — requires coordination (Raft, Paxos, 2PC)
- **Example:** etcd, ZooKeeper, single-node PostgreSQL
- **Use for:** distributed locks, leader election, financial balances

### 2. Sequential Consistency
- All nodes see operations in the same order
- That order doesn't have to match real time (write at T=10 might appear before write at T=5)
- Cheaper than linearizability — no need for real-time coordination
- **Example:** Multi-player game state (order matters, exact time less so)

### 3. Causal Consistency
- Causally related operations seen in order by all nodes
- Concurrent (unrelated) operations can be seen in different orders
- "If you see my comment, you'll see the post I was commenting on"
- **Example:** Chat messages — your reply must appear after the message you replied to

### 4. Read-Your-Writes
- After you write, you always read your own write
- Others might see stale data, but YOU never do
- **Example:** Profile updates — user updates avatar, immediately sees new avatar
- Implementation: route user's reads to same replica as their writes (session affinity)
  or use a token with the write's timestamp, route reads to replica that's caught up

### 5. Monotonic Reads
- If you read version N, you'll never read version < N afterward
- Prevents "time going backward" — seen newer data, then older data
- Implementation: always route same user to same replica

### 6. Monotonic Writes
- Your writes complete in the order you issued them
- Write A before Write B → all nodes see A committed before B

### 7. Eventual Consistency (Weakest)
- Given no new writes, all replicas will converge to same value... eventually
- No time bound on "eventually"
- **Example:** DNS propagation, Cassandra default, DynamoDB default
- **Use for:** social feeds, analytics, search indexes, any read-heavy data

---

## Conflict Resolution (for Eventual Consistency)

When two nodes accept writes to same key concurrently, conflict must be resolved on merge:

### Last Write Wins (LWW)
- Use wall clock timestamp to pick winner
- **Problem:** Clock skew — you can't trust distributed clocks
- Cassandra default (unless you use CAS). Data loss possible.

### Version Vectors
- Each node tracks own version number
- [A:2, B:1] vs [A:1, B:2] — concurrent writes, conflict!
- [A:2, B:1] vs [A:1, B:1] — first dominates, no conflict
- Requires application to merge conflicts

### CRDTs (Conflict-free Replicated Data Types)
- Data structures that always resolve conflicts the same way
- G-Counter (increment only), PN-Counter, OR-Set, MV-Register
- **Example:** Shopping cart as OR-Set — add items from multiple devices, set union always works
- Redis, Riak use CRDTs for specific data types

### Operational Transformation (OT)
- Google Docs uses this for collaborative editing
- Transform concurrent operations to make them commutative

---

## Real-World Consistency Choices

### Financial Transactions (Razorpay, CRED)
**Must have:** Linearizability for balance, idempotency for payments
**How:** Raft-based DB (CockroachDB/Spanner) OR single-leader PostgreSQL with sync replication
**Why not Cassandra:** "The customer said payment failed but money was deducted" = eventual consistency failure

### User Profile (Any app)
**Good enough:** Read-your-writes + eventual consistency
**How:** Write to primary, read from primary for 5s after write (sticky routing), then replica OK
**Acceptable:** User updates name, sees old name for 100ms on another tab

### Social Feed (Twitter, Instagram)
**Good enough:** Eventual consistency
**How:** Fan-out to followers (Kafka), aggregated by CDN, cache-heavy
**Acceptable:** Post visible to different followers at slightly different times

### Trading Order Book
**Must have:** Linearizability within same instrument
**How:** Single-threaded matching engine per instrument, total ordering by sequence number
**Why:** Price-time priority — two orders at same price must be ordered by exact arrival time

### Distributed Counter (view counts, likes)
**Good enough:** Approximate counts, eventual consistency
**How:** Redis with INCR (single node), or HyperLogLog, or approximate counter with merge
**Strong alternative:** Kafka + Flink for exactly-once counting with windowing

---

## Interview Questions on This Topic

**Q: "Why does ZooKeeper sometimes reject reads even when it's running?"**
A: ZooKeeper is CP. During a network partition where a node can't verify quorum membership,
it refuses to serve reads to prevent returning stale data. It prioritizes consistency over availability.

**Q: "Cassandra advertises strong consistency with QUORUM. Isn't it CP then?"**
A: No. QUORUM gives you a stronger guarantee than ONE, but Cassandra's failure model is AP.
With QUORUM writes (W) and QUORUM reads (R) where W + R > N, you get linearizability in
the common case, BUT: if a node is down and you can't achieve quorum, Cassandra uses sloppy
quorum (writes to hint-store, replays later). During partition, it accepts writes on a non-quorum
node, sacrificing consistency for availability. It's architecturally AP; tunable consistency is
an application-level approximation.

**Q: "How does DynamoDB achieve single-digit millisecond reads?"**
A: It's AP with eventual consistency as default. Leader exists per partition key
(Raft-based internally), but reads can be served from any replica without waiting for
replication to complete. Strong consistent reads route to leader, cost 2x read capacity units.
The speed comes from in-memory caching (DAX layer) + SSD + predictable access patterns.
