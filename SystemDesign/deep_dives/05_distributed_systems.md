# Distributed Systems Deep Dive

## Raft Consensus (Must Know Cold)

### Why Raft Exists
Paxos is correct but notoriously hard to implement and understand.
Raft was designed to be understandable. Same safety properties, more readable.
Used by: etcd, CockroachDB, TiKV, Consul, many others.

### 3 Components of Raft
1. **Leader Election**
2. **Log Replication**
3. **Safety (committed entries never lost)**

### Leader Election
- Nodes start as Followers
- If no heartbeat received in election timeout (150-300ms randomized), become Candidate
- Candidate increments its term, votes for itself, requests votes from all others
- Win if majority votes received → become Leader
- **Terms:** monotonically increasing. Higher term always wins. Prevents split brain.
- **Randomized timeout:** prevents multiple simultaneous candidates

```
State machine:
Follower ──[timeout]──→ Candidate ──[majority votes]──→ Leader
    ↑                       │                               │
    └───────────────────────┘ (discovers leader/higher term) │
    └───────────────────────────────────────────────────────┘
```

### Log Replication
- Leader receives client request, appends to its log (not yet committed)
- Leader sends AppendEntries RPC to all followers
- Follower appends to its log, responds ACK
- Once majority ACK: leader commits entry, applies to state machine, responds to client
- Leader notifies followers of commit in next AppendEntries (they commit too)

### Safety Guarantees
- **Election Safety:** At most one leader per term
- **Log Matching:** If two logs have entry with same index+term, all prior entries match
- **Leader Completeness:** Elected leader has all committed entries
  (Candidate can only win if its log is at least as up-to-date as majority)
- **State Machine Safety:** Once entry applied, no other server applies different entry for same index

### What "Committed" Means
An entry is committed once it's stored on a majority of nodes.
Even if leader crashes after commit, next leader has the entry (by election safety).

---

## Distributed Transactions

### 2PC (Two-Phase Commit)
```
Phase 1 - Prepare:
  Coordinator → all participants: "Can you commit transaction X?"
  Participant: writes data to durable storage (WAL), responds PREPARED or ABORT

Phase 2 - Commit/Abort:
  If all said PREPARED → Coordinator → all: "COMMIT"
  If any said ABORT → Coordinator → all: "ABORT"
```

**Problems:**
- **Blocking:** If coordinator crashes after sending PREPARE but before COMMIT,
  participants are stuck holding locks. Cannot resolve without coordinator.
- **Slow:** 2 round trips required. Network latency amplified.
- **Coordinator is SPOF:** Even with HA coordinator (via Raft), still bottleneck.

**When 2PC is OK:** Within a single database (MySQL XA, PostgreSQL) where coordinator
is reliable and failures are rare. Not OK across microservices.

### Saga Pattern (Preferred for Microservices)

Replace distributed transaction with chain of local transactions.
Each step has a **compensating transaction** (undo) if step N fails.

**Example: Transfer ₹10,000 from Account A to Account B**
```
Step 1: Debit ₹10,000 from A     (compensate: Credit ₹10,000 to A)
Step 2: Credit ₹10,000 to B      (compensate: Debit ₹10,000 from B)
Step 3: Record transaction log    (compensate: Mark log as failed)
```

If Step 2 fails → run Step 1 compensation → credit A back.

**Choreography Saga:**
- No central coordinator
- Each service publishes events, next service listens and reacts
- `OrderService` → OrderPlaced event → `PaymentService` → PaymentProcessed event → `InventoryService`
- Harder to debug (event chain is implicit)
- Better for simple, linear flows

**Orchestration Saga:**
- Central orchestrator calls services in sequence, handles failures
- Easier to debug (orchestrator has full state)
- Orchestrator is additional service (potential SPOF — make it idempotent + HA)
- Better for complex flows with branching logic

### TCC (Try-Confirm-Cancel)
Application-level 2PC without blocking.

```
Try:    Reserve resources (but don't commit). Put account in "hold" state.
Confirm: Actually commit the reservation.
Cancel:  Release reserved resources.
```

Unlike 2PC: coordinator doesn't hold locks during Try → Confirm gap.
But: requires careful implementation of idempotent Try/Confirm/Cancel.

### Outbox Pattern (Critical — Know This)

**Problem:** Write to DB and publish to Kafka atomically. If you write to DB then Kafka crashes, you have state without event.

**Solution:** Write event to same DB as state (outbox table), separate process publishes.

```sql
-- In same transaction:
UPDATE accounts SET balance = balance - 10000 WHERE id = 'A';
INSERT INTO outbox (event_type, payload, status) 
  VALUES ('DEBIT_APPLIED', '{"account":"A","amount":10000}', 'PENDING');
```

Outbox publisher (separate process/thread):
```
Poll outbox WHERE status='PENDING'
→ Publish to Kafka
→ Update outbox SET status='PUBLISHED'
```

**CDC Variant:** Use Debezium to read outbox table changes from WAL → publish to Kafka.
No polling needed. Lower latency. Less load on DB.

---

## Distributed Locks

### Redis SETNX + EXPIRE
```
SET lock_key unique_value NX PX 30000
# NX: only set if not exists
# PX 30000: expire in 30 seconds (prevents deadlock if holder crashes)
```
**Problem:** Not safe if Redis master crashes before replication → two holders possible.

### Redlock (Controversial)
- 5 independent Redis nodes (not replicated)
- Acquire lock on majority (3 of 5) within timeout
- Lock valid for min(acquired times) - clock drift
- **Martin Kleppmann's critique:** Clock jumps, GC pauses, and network delays make
  this unsafe without fencing tokens. Cannot guarantee mutual exclusion.
- **Use only for:** best-effort locking, not safety-critical

### ZooKeeper Ephemeral Nodes (Correct)
- Create ephemeral sequential node `/locks/lock-0000000001`
- Watch previous sequential node — get notified when it's deleted
- If your node has smallest sequence number, you hold the lock
- When holder disconnects, ephemeral node automatically deleted → next holder notified
- **Safe:** ZooKeeper itself uses Zab (Paxos variant), consistent

### Fencing Tokens (Correct Approach for Safety)
```
1. Client acquires lock, gets fencing token (monotonically increasing integer)
2. Client writes to storage: "write X, token=47"
3. Storage checks: reject if last-seen token ≥ 47
```
Even if:
- Client GC pauses for 30 seconds (lock expires, someone else gets token 48)
- Client resumes, tries to write with token 47
- Storage rejects it (48 is higher, 47 is stale)

**This is the only correct distributed lock mechanism.**
Requires storage layer to support fencing (most don't — you implement it).

### When NOT to Use Distributed Locks
- If you can use idempotency keys instead — much simpler
- If you can use database row-level locking for the critical section
- If Saga pattern achieves the same safety

---

## Time in Distributed Systems

### Why Physical Clocks Fail
- **Clock drift:** quartz oscillator drifts ~10 ppm → 1 second per day
- **NTP sync:** corrects drift but:
  - Steps clock backward (violates monotonicity)
  - Has uncertainty (±1-500ms depending on network)
  - Two machines synchronized to NTP can still differ by tens of milliseconds

### Logical Clocks (Lamport Timestamps)
- Each process has a counter
- On event: increment counter
- On send: include counter in message
- On receive: counter = max(local, received) + 1

**What it gives you:** happen-before ordering (if A→B, then timestamp(A) < timestamp(B))
**What it doesn't give:** concurrent events can have any order

### Vector Clocks
- Each process tracks a vector of all processes' counters
- `[P1:2, P2:1, P3:0]` means: "I've seen 2 events from P1, 1 from P2, 0 from P3"
- A dominates B if every element ≥ (and at least one is strictly >)
- If neither dominates the other → concurrent writes → conflict!

Used by: DynamoDB, Cassandra (internally), Riak.

### Google TrueTime
- Atomic clocks + GPS receivers in every datacenter
- Returns [earliest, latest] interval with guarantee: true time is in interval
- When Spanner wants to commit: waits until earliest > previous commit's latest
  (commit-wait) — guarantees external consistency (linearizability across regions)
- External consistency at global scale. Extremely expensive to build.

### HLC (Hybrid Logical Clocks)
- Combines physical time and logical clock
- l.e = max(l.j, l.m, pt) on message receive
- Provides: causality, close to physical time, handles clock skew
- Used by: CockroachDB, TrueTime-inspired but practical

---

## Failure Detection

### Heartbeat
- Leader sends heartbeat every 100-500ms
- Follower declares leader dead if no heartbeat in 2-3x interval
- **Problem:** GC pause causes false positive (JVM GC can pause for seconds)
- **Problem:** Network congestion, not node death

### Phi Accrual Failure Detector (Cassandra)
- Tracks historical inter-arrival times of heartbeats
- Computes phi = probability that node is dead given current silence duration
- Adaptive: longer silence needed if historically unreliable network
- Cassandra uses phi_convict_threshold = 8 (default, adjust based on network)

### SWIM Protocol
- Scalable: each node directly probes random other nodes (not all)
- If direct probe fails → ask K other nodes to probe indirectly
- Only mark dead if indirect probes also fail
- Gossip-based membership — failure info propagates
- Used by: Consul, Kubernetes node health

### Split Brain Prevention
Network partition → two sides think they're each the leader.
- **Quorum:** Both sides need majority. Minority side goes read-only/unavailable.
- **Fencing:** Distributed lock with incrementing token — old leader's writes rejected.
- **STONITH (Shoot The Other Node In The Head):** Power off the other node. Extreme but works.

---

## Gossip Protocol

### How It Works
- Each node maintains membership list with heartbeat counter
- Every T seconds: pick random peer, exchange membership lists
- Merge: for each node, keep entry with highest heartbeat counter
- Failed nodes detected when heartbeat counter stops incrementing

### Properties
- O(log N) time for information to reach all N nodes
- No central coordinator
- Self-healing: new nodes learned automatically
- **Used by:** Cassandra (membership), Consul (service registry), Redis Cluster

---

## Leader Election (Beyond Raft)

### Bully Algorithm
- Node notices leader is dead → sends election message to all with higher ID
- Higher-ID nodes reply "OK" (you are not leader)
- If no replies → you are leader → broadcast victory
- Highest-ID node always wins
- **Problem:** New highest-ID node must immediately take over → not great if it's recovering

### ZooKeeper-Based Leader Election
```
1. All nodes create ephemeral sequential znode: /election/leader-0000000001
2. List all children, find node with smallest sequence number
3. If yours is smallest → you are leader
4. If not → watch the node with sequence just before yours
5. When watched node deleted → repeat from step 2
```

Safe because ephemeral nodes disappear on disconnect (no manual cleanup needed).
