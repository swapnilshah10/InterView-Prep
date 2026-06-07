# Database Deep Dive

## ACID Properties (Exact Definitions Matter)

**A — Atomicity:** All operations in a transaction succeed, or none of them do. 
No partial updates. If step 3 of 5 fails, steps 1-2 are rolled back.

**C — Consistency:** Transaction brings DB from one valid state to another valid state.
Constraints, triggers, cascades must all hold. (Note: C in ACID is different from C in CAP.)

**I — Isolation:** Concurrent transactions appear to run serially.
Degree of isolation is configurable (isolation levels).

**D — Durability:** Committed transaction survives system failure.
Implemented via WAL (Write-Ahead Log) — commit written to durable storage before returning success.

---

## Isolation Levels and Phenomena

### Phenomena
| Phenomenon | Description | Example |
|------------|-------------|---------|
| Dirty Read | Read uncommitted data from another transaction | T1 writes ₹100, T2 reads ₹100, T1 rolls back, T2 has wrong data |
| Non-Repeatable Read | Read same row twice, get different values | T1 reads balance=500, T2 updates to 600, T1 reads again: 600 |
| Phantom Read | Read returns different set of rows | T1 counts orders: 10. T2 inserts order. T1 counts again: 11. |
| Lost Update | Two transactions update same row, one overwrites other | T1: read 500, T2: read 500, T1: write 600, T2: write 700 (T1's write lost) |

### Isolation Levels (Weakest → Strongest)

**READ UNCOMMITTED:** See all phenomena. Allows dirty reads. Almost never used.
```sql
SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED;
```

**READ COMMITTED (PostgreSQL default):** Prevents dirty reads. Still allows non-repeatable and phantom.
Each statement sees snapshot of data as of statement start time.
```sql
-- T1:
SELECT balance FROM accounts WHERE id=1; -- returns 500

-- T2 (concurrent): UPDATE accounts SET balance=600 WHERE id=1; COMMIT;

-- T1 (same transaction, next statement):
SELECT balance FROM accounts WHERE id=1; -- returns 600 (non-repeatable read!)
```

**REPEATABLE READ (MySQL default):** Prevents dirty reads + non-repeatable reads. Phantoms can still occur.
Transaction sees snapshot as of its start time. Same query returns same data within transaction.

**SERIALIZABLE:** Prevents all phenomena. Transactions appear to run one-at-a-time.
Most expensive. Row-level locking + predicate locking (locks ranges, not just rows).

### PostgreSQL MVCC (Multi-Version Concurrency Control)

```
Every row has: xmin (created by transaction ID), xmax (deleted by transaction ID)

On UPDATE: mark old row xmax = current_txn_id, insert new row with xmin = current_txn_id
On DELETE: mark row xmax = current_txn_id
On SELECT: return rows where xmin committed before snapshot AND xmax not committed or absent

No readers block writers. No writers block readers. Writers block writers (same row).
VACUUM removes dead row versions (old xmax entries).
```

### Lost Update — How to Prevent

**Atomic operations (best):**
```sql
UPDATE accounts SET balance = balance + 100 WHERE id = 1;
-- DB handles the read-modify-write atomically. No application-level read needed.
```

**Explicit locking (SELECT FOR UPDATE):**
```sql
BEGIN;
SELECT balance FROM accounts WHERE id = 1 FOR UPDATE;  -- acquires row lock
-- other transactions trying to SELECT FOR UPDATE same row will wait
UPDATE accounts SET balance = balance + 100 WHERE id = 1;
COMMIT;
```

**Optimistic locking (version column):**
```sql
-- Read
SELECT balance, version FROM accounts WHERE id = 1;  -- returns balance=500, version=5

-- Write (only succeeds if version hasn't changed)
UPDATE accounts SET balance = 600, version = 6 
WHERE id = 1 AND version = 5;
-- If 0 rows affected: concurrent update won, retry
```

---

## B-Tree Index (Default Index Type)

### Structure
```
Root node → Branch nodes → Leaf nodes (sorted values + row pointers)

Height: O(log N) for N rows. For 1M rows: ~4 levels.
Each page: 8KB (PostgreSQL), can hold ~100-400 entries depending on key size.

Insert/Delete: O(log N), may cause page splits/merges
Range scan: O(log N + K) where K = rows in range
Point lookup: O(log N)
```

### When B-Tree is NOT Ideal
- Columns with very few distinct values (gender, status) → use partial index instead
- Full-text search → use GIN (inverted index) or GiST
- Geometric/array data → use GiST or GIN
- Exact hash lookups only → use Hash index (PostgreSQL 10+), but cannot survive crash pre-WAL

### Composite Index Column Order

```sql
-- Index on (a, b, c)
-- Can serve queries on: a, (a,b), (a,b,c) — must use leftmost prefix
-- Cannot serve: b alone, c alone, (b,c)

-- Rule: most selective column first? NO.
-- Rule: most frequently used in WHERE first.
-- Rule: equality conditions before range conditions.

-- Example: WHERE status = 'ACTIVE' AND created_at > '2024-01-01'
-- Index: (status, created_at) ← status is equality, created_at is range
-- NOT: (created_at, status) ← range on first column kills selectivity
```

### Covering Index

```sql
-- Query:
SELECT email, name FROM users WHERE user_id = 123;

-- Without covering index: index on user_id → find page pointer → fetch page (heap) → get email, name
-- With covering index (user_id, email, name): all data in index. No heap access.

CREATE INDEX idx_covering ON users(user_id) INCLUDE (email, name);
-- INCLUDE columns are stored in leaf nodes but not in branch nodes
```

### Partial Index

```sql
-- Only index rows where condition is true
CREATE INDEX idx_active_users ON users(email) WHERE is_active = TRUE;
-- Smaller index (only active users). Faster for active user queries.
-- Queries must include the WHERE condition to use index.
```

---

## PostgreSQL WAL (Write-Ahead Log)

### How It Works
```
1. Transaction writes data to shared buffer (in-memory)
2. Before commit: WAL record written to WAL buffer
3. On commit: WAL buffer flushed to WAL files on disk (fsync)
4. After commit returns: shared buffer pages flushed to data files asynchronously

Crash recovery:
  1. Read last checkpoint from pg_control
  2. Replay WAL from checkpoint → redo all committed transactions
  3. Rollback incomplete transactions (undo via WAL rollback records)
```

### Why WAL Enables Replication
WAL is shipped to replica → replica replays WAL → same state as primary.
Streaming replication: WAL segments sent immediately (not on file rotation).
Logical replication: row-level changes decoded from WAL → more flexible consumer options.

---

## Database Sharding Patterns

### Hash Sharding
```
shard = hash(user_id) % num_shards

Pros: Even distribution, predictable
Cons: Range queries require scatter-gather, resharding requires moving half the data
```

### Range Sharding
```
Shard 1: user_id 0 - 1,000,000
Shard 2: user_id 1,000,001 - 2,000,000

Pros: Range queries efficient (one shard), easy to add shards at end
Cons: Hot partitions if IDs are sequential and new records are hot
```

### Consistent Hashing for Sharding
```
Virtual ring: hash space 0 to 2^32
Each shard owns a range of the ring
Each key hashed → falls on ring → assigned to nearest shard (clockwise)

Adding a shard: only neighbor shards affected (move ~K/N keys where N=shards, K=total keys)
Removing a shard: only successor shard receives the load

Virtual nodes: each physical shard = multiple virtual nodes
Prevents uneven distribution when few shards
```

### Cross-Shard Queries (The Hard Part)

**Scatter-Gather:**
```
Query for "all orders in last 24h across all users":
1. Send query to all shards in parallel
2. Collect results from all shards
3. Merge/sort results

Problems: Expensive, all shards must respond, complex error handling
```

**Denormalized aggregates:**
```
Maintain aggregated tables that don't need cross-shard joins.
Run aggregation job per shard, merge results into analytics DB.
```

**Shard by query pattern:**
```
Design shard key = most common query dimension.
If queries are always "by merchant_id": shard by merchant_id.
All data for merchant 123 on shard 2 → no cross-shard needed.
```

---

## NewSQL Databases

### CockroachDB
- Distributed PostgreSQL-compatible SQL
- Raft consensus per data range (~64MB)
- External consistency (linearizability) via HLC
- Horizontal scale with strong consistency
- Multi-region tables: pin rows to regions by column value
- **When:** Need PostgreSQL semantics + horizontal scale + multi-region

### Google Spanner
- Globally distributed, externally consistent
- Uses TrueTime (atomic clocks + GPS) for commit timestamps
- Commit-wait ensures global ordering
- SQL + strong ACID across multiple regions
- **When:** Truly global scale, unlimited budget, need serializable across continents

### TiDB
- MySQL-compatible
- TiKV (Raft-based KV) + TiDB SQL layer
- HTAP: TiFlash columnar engine for analytics on same data
- **When:** MySQL users wanting horizontal scale + analytics

---

## Time-Series Databases

### Why Not Regular DB for Time-Series
- High write throughput (metrics every 15s per node × 1000 nodes = 66K writes/sec)
- Queries are always time-range based, mostly recent data
- Old data can be downsampled (keep 1min resolution for last week, 1hr for last year)
- Regular SQL DB: slow range queries without careful partitioning, no compression

### TimescaleDB
- PostgreSQL extension
- Automatic time-based partitioning (hypertables)
- Columnar compression for old data (90% compression typical)
- Full SQL on time-series
- Continuous aggregates (materialized views that auto-update)

### InfluxDB
- Purpose-built time-series
- Line protocol for writes: `measurement,tag_key=tag_val field_key=value timestamp`
- Flux query language
- Built-in downsampling + retention policies
- **For your metrics data:** Either works. TimescaleDB if you already use PostgreSQL.

### Apache Druid
- Real-time analytics on event data
- Sub-second queries on billions of events
- Columnar storage, bitmap indexes, roll-up (pre-aggregation)
- **When:** High-cardinality analytics, interactive dashboards on raw event data

---

## EXPLAIN ANALYZE — Reading the Output

```sql
EXPLAIN (ANALYZE, BUFFERS) 
SELECT * FROM holdings h 
JOIN customers c ON c.id = h.customer_id
WHERE c.batch_id = 1 AND h.value > 10000;

-- Sample output:
Hash Join  (cost=1234.56..5678.90 rows=1000 width=200) (actual time=23.456..156.789 rows=987 loops=1)
  Hash Cond: (h.customer_id = c.id)
  Buffers: shared hit=1234 read=567
  ->  Seq Scan on holdings h  (cost=0..4321.00 rows=50000 width=150) (actual time=0.123..89.456 rows=50000 loops=1)
        Filter: (value > 10000)
        Rows Removed by Filter: 150000
        Buffers: shared hit=890 read=456
  ->  Hash  (cost=1000.00..1000.00 rows=1900 width=50) (actual time=12.345..12.345 rows=1900 loops=1)
        Buckets: 2048  Batches: 1  Memory Usage: 234kB
        Buffers: shared hit=344 read=111
        ->  Seq Scan on customers c  (cost=0..1000.00 rows=1900 width=50) (actual time=0.045..8.901 rows=1900 loops=1)
              Filter: (batch_id = 1)
              Rows Removed by Filter: 98100
              Buffers: shared hit=344 read=111

-- Reading this:
-- "Seq Scan on holdings" → missing index on holdings.customer_id or holdings.value
-- "rows=1000 actual rows=987" → good estimate (planner has accurate stats)
-- "cost=estimated" vs "actual time=real ms" → large gap = bad plan
-- "shared read" → reading from disk (not cached) → might need more shared_buffers
-- "Rows Removed by Filter: 150000" → scanning 200K rows to get 50K → need index on holdings.value
```
