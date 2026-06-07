# Week 05 Checklist — Java Depth + DP Advanced + Payment System Design
**Dates:** 2026-07-06 to 2026-07-12
**Theme:** Java internals are 40% of your interviews. DP hard problems. Design a payment system.

---

## Weekly Goals
- [ ] Master JVM internals: GC algorithms, heap structure, thread model
- [ ] Spring Boot: bean lifecycle, AOP, transaction management, autoconfiguration
- [ ] Solve 8 advanced DP problems
- [ ] System Design: Design a payment gateway end-to-end (Razorpay-level)
- [ ] Cloud: AWS fundamentals — EC2, RDS, S3, SQS, Lambda (for breadth)
- [ ] Submit 5 applications

---

## Day-by-Day Plan

| Day | DSA (1h) | Java/Spring (1h) | SD/Cloud (30min) |
|-----|----------|---------|-----------------|
| Mon | DP: Longest Increasing Subsequence | JVM: heap structure, young/old gen, metaspace | Payment system: requirements + high level |
| Tue | DP: Edit Distance | JVM: GC algorithms — G1, ZGC, Shenandoah | Payment system: idempotency + exactly-once |
| Wed | DP: Burst Balloons (Hard) | Spring: bean lifecycle — @PostConstruct, destroy | Payment system: DB schema for ledger |
| Thu | DP: Regular Expression Matching (Hard) | Spring: @Transactional — propagation, isolation | Payment system: failure handling + retries |
| Fri | Heaps: Top K Frequent Elements, Kth Largest | Spring: AOP — @Around, JoinPoint, Pointcut | AWS: EC2, RDS, S3, IAM overview |
| Sat | Intervals: Merge Intervals, Meeting Rooms II | Spring: autoconfiguration, @Conditional, starters | AWS: SQS vs SNS vs Kinesis vs Kafka |
| Sun | Mock: 2 problems in 45 min, system design sketch | Spring Security: OAuth2 resource server setup | Submit 5 applications |

---

## Java Internals Deep Dive

### JVM Memory Model (Interviewers ask this at every Tier 1 company)
```
Heap:
  Young Generation:
    Eden Space    — new objects allocated here
    Survivor S0   — survived one GC
    Survivor S1   — survived two GCs
  Old Generation  — long-lived objects
  
Non-Heap:
  Metaspace      — class metadata (replaced PermGen in Java 8)
  Code Cache     — JIT-compiled code
  Thread Stacks  — one per thread, native memory
```

**G1 GC (what you likely use at JM Financial):**
- Divides heap into equal-sized regions (~1-32MB each)
- Each region can be Eden, Survivor, or Old
- Targets pause time goal (default 200ms)
- Use: `-XX:+UseG1GC -XX:MaxGCPauseMillis=200`

**ZGC (low-latency, Java 15+):**
- Sub-millisecond pauses regardless of heap size
- Use for latency-sensitive services (trading APIs!)
- Use: `-XX:+UseZGC`

**Interview question:** "Your app-init API degraded from 800ms to 2s under load. How would you diagnose if GC is the cause?"
**Answer:** Add JVM flags: `-Xlog:gc*:file=gc.log:time,uptime` or use `jstat -gcutil <pid> 1000`. Look for long STW pauses. If G1 Full GC is happening, increase heap or tune generation sizes. At JM Financial, this would've shown up in your Grafana JVM metrics (if you had the Micrometer JVM metrics enabled).

### Spring Boot Bean Lifecycle
```
1. Component scan / @Bean factory method called
2. Bean instantiated (constructor)
3. Dependencies injected (@Autowired)
4. @PostConstruct called
5. Bean ready for use
6. On shutdown: @PreDestroy called
7. Bean destroyed
```

### Spring @Transactional — Common Interview Gotchas
```java
@Service
public class OrderService {

    // GOTCHA 1: self-invocation bypasses proxy
    public void createOrder() {
        processPayment();  // @Transactional on processPayment won't work!
        // because 'this' is the raw object, not the Spring proxy
    }

    @Transactional
    public void processPayment() { }

    // GOTCHA 2: @Transactional on private methods — ignored
    @Transactional
    private void internalProcess() { }  // NO EFFECT

    // GOTCHA 3: Exception type matters
    @Transactional  // rolls back on RuntimeException
    @Transactional(rollbackFor = Exception.class)  // rolls back on checked too
    public void riskyOperation() throws Exception { }
}

// Propagation levels (know these — asked at Razorpay)
// REQUIRED (default): join existing or create new
// REQUIRES_NEW: always create new (suspends existing)
// SUPPORTS: join if exists, run without if not
// MANDATORY: must have existing transaction
// NOT_SUPPORTED: run without transaction, suspend existing
// NEVER: throw if existing transaction
```

---

## LeetCode Problems This Week

### DP Advanced
- [ ] #300 Longest Increasing Subsequence — patience sort / DP O(n log n)
- [ ] #72 Edit Distance — 2D DP classic
- [ ] #312 Burst Balloons — interval DP (Hard)
- [ ] #10 Regular Expression Matching — DP (Hard, asked at CRED)

### Heaps
- [ ] #347 Top K Frequent Elements — min-heap of size k
- [ ] #215 Kth Largest Element — quickselect or heap
- [ ] #23 Merge K Sorted Lists — heap (asked at Razorpay/Zepto)

### Intervals
- [ ] #56 Merge Intervals — sort + sweep
- [ ] #253 Meeting Rooms II — min-heap or sweep line

---

## End-of-Week Self-Check
- [ ] Can explain G1 GC vs ZGC tradeoffs?
- [ ] Can explain @Transactional propagation without notes?
- [ ] Can solve Merge K Sorted Lists in < 15 min?
- [ ] Can design a payment system in 30 min?
- [ ] 5 applications submitted?
