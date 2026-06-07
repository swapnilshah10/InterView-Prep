# Java Concurrency Deep Dive
# Asked at every fintech interview. Know this cold.

## Java Memory Model (JMM)

### Happens-Before Relationship
```
If A happens-before B, then A's effects are visible to B.

Rules:
1. Program order: each action in a thread happens-before each subsequent action in that thread
2. Monitor lock: unlock happens-before every subsequent lock of same monitor
3. volatile write: volatile write happens-before every subsequent read of same field
4. Thread start: Thread.start() happens-before any action in the started thread
5. Thread join: any action in a thread happens-before Thread.join() on that thread returns
6. Transitivity: if A hb B and B hb C, then A hb C
```

### volatile
```java
// WITHOUT volatile: reordering possible, CPU cache not flushed
private boolean running = true;
// Thread 1: running = false;
// Thread 2: while(running) — might never see running=false!

// WITH volatile: guaranteed visibility, no reordering
private volatile boolean running = true;
// Thread 2: guaranteed to see Thread 1's write eventually (after next read)

// What volatile does:
// 1. Visibility: write visible to all threads immediately (no CPU cache)
// 2. No reordering: instructions before/after volatile access not reordered

// What volatile does NOT do:
// Atomicity: volatile int counter; counter++ is NOT atomic (3 operations: read, increment, write)
```

### synchronized
```java
// synchronized method: locks on 'this' object
public synchronized void deposit(int amount) {
    balance += amount; // safe: only one thread at a time
}

// synchronized block: explicit lock object (better granularity)
private final Object lock = new Object();
public void deposit(int amount) {
    synchronized (lock) {
        balance += amount;
    }
}

// Class-level lock (for static methods)
public static synchronized void staticMethod() { ... }
```

---

## java.util.concurrent Toolkit

### Atomic Classes
```java
// AtomicInteger — lock-free, CAS (Compare-And-Swap) based
AtomicInteger counter = new AtomicInteger(0);
int next = counter.incrementAndGet();  // atomic increment, returns new value
int prev = counter.getAndIncrement();  // atomic increment, returns old value
counter.compareAndSet(expected, newValue); // CAS: update only if current == expected

// AtomicLong for large counters (view counts, order IDs)
AtomicLong orderSequence = new AtomicLong(0);
long orderId = orderSequence.incrementAndGet();

// AtomicReference<T> — atomically update reference
AtomicReference<Node> head = new AtomicReference<>(null);
Node old = head.get();
Node new = new Node(value, old);
while (!head.compareAndSet(old, new)) {  // retry on CAS failure
    old = head.get();
    new.next = old;
}
```

### ReentrantLock (vs synchronized)
```java
ReentrantLock lock = new ReentrantLock();

// tryLock with timeout — synchronized cannot do this
if (lock.tryLock(100, TimeUnit.MILLISECONDS)) {
    try {
        // critical section
    } finally {
        lock.unlock();  // MUST be in finally
    }
} else {
    // failed to acquire lock — handle gracefully
}

// Condition variables (multiple wait sets per lock)
Condition notEmpty = lock.newCondition();
Condition notFull = lock.newCondition();

// Producer
lock.lock();
try {
    while (queue.isFull()) notFull.await();  // releases lock while waiting
    queue.add(item);
    notEmpty.signal();  // wake one consumer
} finally { lock.unlock(); }

// Consumer
lock.lock();
try {
    while (queue.isEmpty()) notEmpty.await();
    Item item = queue.poll();
    notFull.signal();  // wake one producer
} finally { lock.unlock(); }
```

### ReadWriteLock
```java
ReadWriteLock rwLock = new ReentrantReadWriteLock();
Lock readLock = rwLock.readLock();
Lock writeLock = rwLock.writeLock();

// Multiple concurrent readers OR one writer (never both)
public Cache getFromCache(String key) {
    readLock.lock();  // shared lock — multiple threads can read simultaneously
    try { return cache.get(key); }
    finally { readLock.unlock(); }
}

public void putInCache(String key, Object value) {
    writeLock.lock();  // exclusive lock — blocks all readers and writers
    try { cache.put(key, value); }
    finally { writeLock.unlock(); }
}

// StampedLock (Java 8+): optimistic reads — try read without lock, validate
StampedLock sl = new StampedLock();
long stamp = sl.tryOptimisticRead();
int val = data; // might be inconsistent
if (!sl.validate(stamp)) {  // someone wrote while we read
    stamp = sl.readLock();  // fall back to real read lock
    try { val = data; }
    finally { sl.unlockRead(stamp); }
}
```

### ExecutorService and Thread Pools
```java
// Fixed thread pool
ExecutorService executor = Executors.newFixedThreadPool(16);

// Custom thread pool (for production — know all parameters)
ThreadPoolExecutor executor = new ThreadPoolExecutor(
    8,              // corePoolSize: keep alive even when idle
    16,             // maximumPoolSize: max threads ever
    60, TimeUnit.SECONDS,  // keepAliveTime: idle threads above core die after this
    new ArrayBlockingQueue<>(1000),  // work queue (bounded! prevents OOM)
    new ThreadFactory() {
        private final AtomicInteger count = new AtomicInteger(0);
        public Thread newThread(Runnable r) {
            Thread t = new Thread(r, "payment-worker-" + count.incrementAndGet());
            t.setDaemon(false);
            return t;
        }
    },
    new ThreadPoolExecutor.CallerRunsPolicy()  // rejection: caller executes task (backpressure)
    // Other policies: AbortPolicy (throw), DiscardPolicy (drop), DiscardOldestPolicy
);

// For your BOD batch — how you optimized 40min → 8min
int threads = Runtime.getRuntime().availableProcessors() * 2; // I/O bound: 2× cores
ExecutorService batchExecutor = Executors.newFixedThreadPool(threads);
```

### CompletableFuture (Async Composition)
```java
// Chain async operations without blocking
CompletableFuture<Customer> customerFuture = CompletableFuture
    .supplyAsync(() -> fetchCustomer(customerId), executor)         // async fetch
    .thenApply(customer -> enrichWithKYC(customer))                 // sync transform
    .thenCompose(customer ->
        CompletableFuture.supplyAsync(() -> validateRisk(customer))) // async transform
    .exceptionally(ex -> {
        log.error("failed to process customer", ex);
        return Customer.EMPTY;  // fallback value
    });

// Parallel execution + combine
CompletableFuture<Holdings> holdingsFuture = CompletableFuture.supplyAsync(() -> fetchHoldings(id));
CompletableFuture<Orders> ordersFuture = CompletableFuture.supplyAsync(() -> fetchOrders(id));

// Wait for both, combine results
CompletableFuture<Portfolio> portfolioFuture = holdingsFuture.thenCombine(
    ordersFuture, (holdings, orders) -> new Portfolio(holdings, orders)
);

// Wait for all — your BOD batch pattern
List<CompletableFuture<Void>> futures = customerChunks.stream()
    .map(chunk -> CompletableFuture.runAsync(() -> processChunk(chunk), executor))
    .collect(Collectors.toList());

CompletableFuture.allOf(futures.toArray(new CompletableFuture[0])).join();
// .join() blocks until all complete (or one fails)
```

### Concurrent Collections
```java
// ConcurrentHashMap: thread-safe, lock striping (16 segments by default)
// computeIfAbsent is atomic:
ConcurrentHashMap<String, List<Order>> ordersBySymbol = new ConcurrentHashMap<>();
ordersBySymbol.computeIfAbsent(symbol, k -> new CopyOnWriteArrayList<>()).add(order);

// CopyOnWriteArrayList: reads never lock, writes copy whole array
// Good when reads >> writes (listener lists, config values)
// Bad for large lists with frequent writes (O(N) per write)

// LinkedBlockingQueue: producer-consumer, optional capacity bound
BlockingQueue<Task> queue = new LinkedBlockingQueue<>(1000); // bounded = backpressure
queue.put(task);    // blocks if full
queue.offer(task, 100, TimeUnit.MILLISECONDS); // times out if full
Task t = queue.take(); // blocks if empty
Task t = queue.poll(100, TimeUnit.MILLISECONDS); // times out if empty

// ConcurrentLinkedQueue: lock-free, unbounded, CAS-based
// Higher throughput, no blocking, no capacity limit (risk: OOM if consumer slow)
```

---

## Common Interview Questions — Java Concurrency

**Q: What is a race condition? Give an example.**
```java
// Race condition: outcome depends on thread scheduling
class Counter {
    int count = 0;
    void increment() { count++; } // read, increment, write — NOT atomic
}
// Thread 1 and Thread 2 both read count=5, both write 6. Should be 7.
// Fix: AtomicInteger, or synchronized method
```

**Q: What is deadlock? How do you prevent it?**
```java
// Deadlock: Thread 1 holds Lock A, waits for B. Thread 2 holds B, waits for A.
// Prevention:
// 1. Lock ordering: always acquire locks in same order (A before B, always)
// 2. tryLock with timeout: if can't get B in 100ms, release A and retry
// 3. Single lock: use one coarse-grained lock (performance tradeoff)
// Detection: thread dumps (jstack), look for "waiting to lock" chains
```

**Q: Explain your BOD batch optimization.**
```
Original: single thread, N+1 query pattern (fetch customer, then fetch holdings)
→ 3M customers × ~800ms per record = 40 min

Fix 1: Batch queries (fix N+1)
  - Partition 3M IDs into chunks of 10,000
  - SELECT * FROM holdings WHERE customer_id IN (:chunk) — 1 query for 10K records
  - 300 queries instead of 3M queries

Fix 2: Parallel processing (fix single-threaded)
  - ThreadPoolExecutor with 16 threads (2× 8 cores)
  - Each thread processes one chunk independently
  - No shared mutable state between threads (each chunk is independent)
  - HikariCP pool sized to match: 16 DB connections

Fix 3: Batch writes
  - Instead of UPDATE per record: batch UPDATE with executeBatch()
  - 1 round trip per 1000 records

Result: 40 min → 8 min (80% reduction)
```

**Q: volatile vs synchronized — when to use each?**
```
volatile: visibility only. One writer, multiple readers. Simple flag/state.
  Use: shutdown flag, lazy initialization (double-checked locking)
  Cannot use: compound actions (check-then-act, read-modify-write)

synchronized: visibility + atomicity. Mutual exclusion.
  Use: any compound action, critical section with multiple operations
  Cost: lock acquisition overhead (nanoseconds, but matters in hot loops)

AtomicXxx: visibility + atomicity WITHOUT locks (CAS-based).
  Use: counters, references where operations are single atomic ops
  Better than synchronized for simple atomic operations (lower overhead)
```
