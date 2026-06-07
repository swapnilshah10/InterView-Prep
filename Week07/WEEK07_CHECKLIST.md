# Week 07 — Distributed Systems Theory + Sliding Window + Database Design
**Dates:** 2026-07-20 to 2026-07-26
**Theme:** Distributed systems theory separates mid from senior. Master it.

---

## Weekly Goals
- [ ] DDIA Ch 5-7: Replication, Partitioning, Transactions
- [ ] Understand 2-phase commit, Saga pattern, distributed locks
- [ ] System Design: Design a distributed database (sharding strategy)
- [ ] Go: Connection pool implementation + Redis client with retries
- [ ] AWS: VPC, subnets, security groups, load balancers (ALB/NLB)
- [ ] Submit 5-7 applications

---

## Distributed Systems Must-Know Concepts

### Consensus and Leader Election
- **Raft:** Leader election + log replication. Used by etcd, CockroachDB, TiKV.
- **Paxos:** Academic foundation. Hard to implement.
- **Zookeeper (ZAB):** Used by older Kafka for leader election.

### Distributed Transactions
```
2-Phase Commit (2PC):
  Phase 1 — Prepare: coordinator asks all participants to prepare
  Phase 2 — Commit: if all say yes, send commit; else abort

Problem: coordinator crashes after Phase 1 → participants stuck
Solution: Saga Pattern

Saga Pattern (used in microservices):
  Series of local transactions
  Each has a compensating transaction (undo)
  Choreography (events) or Orchestration (central coordinator)

Your JM Financial Kafka order flow IS a saga:
  1. Order accepted → publish to Kafka
  2. Risk check service consumes → validates
  3. Order execution service consumes → executes
  4. Confirmation service consumes → notifies user
  If step 3 fails → publish compensation event → step 2 reverses
```

### Distributed Locks
```
With Redis (your domain):
  SET lock_key client_id NX PX 30000  (NX=only if not exists, PX=expire 30s)
  
  Problems:
  - Clock skew: if server clock jumps, lock expires early
  - GC pause: Java GC stops the world → lock expires while holding
  - Network partition: two clients think they have the lock

  Redlock (Antirez): acquire lock on 5+ Redis nodes, majority wins
  Fencing tokens: each lock acquisition gets an incrementing token
  → Storage system rejects writes with old token (Martin Kleppmann's critique of Redlock)

Your rate limiter at JM used Redis+Lua — that's atomic, not a distributed lock.
Know the difference.
```

---

## LeetCode Problems This Week

### Two Pointers / Sliding Window
- [ ] #424 Longest Repeating Character Replacement
- [ ] #567 Permutation in String
- [ ] #904 Fruit Into Baskets
- [ ] #930 Binary Subarrays with Sum

### Linked Lists (often paired with two pointer)
- [ ] #206 Reverse Linked List — iterative + recursive
- [ ] #21 Merge Two Sorted Lists
- [ ] #141 Linked List Cycle — Floyd's algorithm
- [ ] #19 Remove Nth Node from End
- [ ] #143 Reorder List — find middle + reverse + merge

---

## System Design: Sharded Database for Trading Platform
Write in `SystemDesign/concepts/sharded_db_trading.md`:

1. Why shard: 500K DAU, 1M+ orders/day — single MySQL can't handle writes
2. Shard key: userID (range shard) or hash(userID) % N (hash shard)
3. Cross-shard queries: avoid or use scatter-gather
4. Hotspot problem: active traders all on same shard → consistent hash with vnodes
5. Rebalancing: add shard → redistribute vnodes
6. Your JM experience: mention how you handled 3-6M records in BOD batch

---

## Cloud: AWS Core Networking
- VPC: isolated network, subnets (public/private), route tables
- ALB vs NLB: ALB for HTTP/HTTPS (L7), NLB for TCP/UDP (L4), NLB for lower latency
- Security Groups: stateful firewall — think of as instance-level rules
- NAT Gateway: private subnet instances access internet without being public

**System design relevance:** Every system design answer needs a network layer. Know: public subnet (load balancer), private subnet (app servers + DB), DB in isolated subnet with no internet access.

---

## End-of-Week Self-Check
- [ ] Can explain Saga pattern vs 2PC?
- [ ] Can explain Redlock and its critique?
- [ ] Can solve Reverse Linked List iteratively AND recursively?
- [ ] Can design sharded DB with hotspot handling?
- [ ] Total applications submitted so far: target 15+
