# Design: Distributed Key-Value Store (like Redis/DynamoDB)

## Requirements
**Functional:** GET key, PUT key/value, DELETE key, TTL support
**Non-Functional:** 99.99% availability, < 10ms p99 read, horizontal scale, tunable consistency

## Data Partitioning

### Consistent Hashing (Design Choice)
```
Hash ring: 0 to 2^32
Server positions: hash(server_id) → position on ring
Key position: hash(key) → position on ring
Key → nearest server clockwise

Virtual nodes: each physical server = 150 virtual positions
  Ensures even distribution even with few servers

Adding server:
  Place on ring. Takes ownership of keys from successor.
  Keys transferred: only those between new server and its predecessor.
  ~1/N of total keys move (N = total servers).
```

## Replication
```
Replication factor N (typically 3):
  Coordinator (server that owns key): stores locally + replicates to next N-1 servers clockwise

Quorum:
  W = write quorum (how many replicas must ACK write)
  R = read quorum (how many replicas must respond to read)
  
  W + R > N → strong consistency (guaranteed overlap)
  W=3, R=1 (fast reads, slow writes)
  W=1, R=3 (fast writes, slow reads)
  W=2, R=2 (balanced, typical)

Sloppy quorum: if replica is down, use next server (hinted handoff)
  On recovery: hints replayed to recovered server
```

## Write Path
```
1. Client → any server (coordinator)
2. Coordinator hashes key → finds N replica servers
3. Coordinator sends write to all N replicas in parallel
4. Wait for W ACKs
5. Return success to client

If replica temporarily unavailable:
  Hinted handoff: coordinator writes "hint" locally with target replica
  When target recovers: coordinator forwards hint
```

## Read Path
```
1. Client → any server (coordinator)
2. Coordinator sends read to R replicas in parallel
3. Collect responses, compare versions (vector clocks or timestamp)
4. Return highest-versioned value
5. Read repair: if versions differ, async update stale replicas

Merkle tree anti-entropy:
  Each server maintains Merkle tree of its data
  Periodic comparison between replicas → detect inconsistency
  Sync only differing subtrees (efficient: no full data transfer)
```

## Conflict Resolution
```
Vector clocks:
  Each write tagged with (server, version_number)
  [S1:1, S2:2] vs [S1:1, S2:1]: first dominates (no conflict)
  [S1:2, S2:1] vs [S1:1, S2:2]: concurrent writes (conflict!)

On conflict:
  Last Write Wins (LWW): use timestamp, pick higher. Simple but can lose data.
  Semantic merge: return both values, client resolves (DynamoDB "shopping cart" pattern)
  CRDT: data structure that merges automatically (add-wins set, PN counter)
```

## Failure Detection (Gossip Protocol)
```
Each node maintains membership list: { node_id: {heartbeat_counter, last_updated} }
Every T seconds: pick random peer, exchange membership lists
Merge: for each node, keep entry with highest heartbeat counter

Node failure: heartbeat counter stops incrementing → marked suspect after threshold
Node confirmed dead: after configurable time (phi accrual failure detector in Cassandra)
```

## Storage Engine Options

### Hash Table (In-Memory)
```
Redis approach: hash table in RAM
Fast: O(1) reads/writes
Persistence: RDB snapshots + AOF log
Limitation: data must fit in RAM
```

### LSM Tree (On-Disk, Write-Optimized)
```
Write path:
  1. Write to WAL (crash recovery)
  2. Write to MemTable (sorted in-memory buffer)
  3. When MemTable full: flush to SSTable on disk (sorted, immutable)
  4. Compact SSTables periodically (merge sorted runs, remove tombstones)

Read path:
  1. Check MemTable (most recent)
  2. Check Bloom filter per SSTable (avoid disk reads for missing keys)
  3. Check SSTable index (binary search to find block)
  4. Read block from SSTable

Write: always append → extremely fast
Read: may need to check multiple SSTables → bloom filter optimization essential
Used by: Cassandra, RocksDB, LevelDB, HBase
```

## Expiry / TTL
```
Lazy expiry: check TTL on read, return null if expired, delete in background
Active expiry: background job samples 20 random keys every 100ms, deletes expired ones
Redis uses both: lazy + periodic active deletion
```

## Data Compression
```
Values compressed before storage (snappy, lz4):
  Typical compression ratio: 3-5x for JSON, 10x for repetitive data
  Transparent to client (decompress on read)
  Trade-off: CPU overhead for compression/decompression
```
