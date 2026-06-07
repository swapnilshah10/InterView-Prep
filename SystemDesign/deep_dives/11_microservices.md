# Microservices Patterns Deep Dive

## Service Communication Patterns

### Synchronous (HTTP/gRPC)
**When:** Need immediate response. User waiting. Simple request-response.
**Problem:** Tight coupling. If ServiceB is down, ServiceA fails. Cascading failures.

**Cascading Failure Example:**
```
ServiceA → ServiceB → ServiceC (down, 30s timeout)
→ ServiceA threads pile up waiting for ServiceB
→ ServiceA thread pool exhausted
→ ServiceA starts timing out for all requests
→ Callers of ServiceA fail too
→ Whole system down because ServiceC was slow
```

**Solution: Always set timeouts. Use circuit breaker.**

### Asynchronous (Kafka/RabbitMQ)
**When:** Don't need immediate response. Background work. Multiple consumers.
**Problem:** Harder to debug. Eventual consistency. Error handling is complex.
**Key insight:** Async doesn't mean fire-and-forget. You still need error handling (DLQ, retry).

---

## Resilience Patterns

### Circuit Breaker
States: CLOSED (normal) → OPEN (failing) → HALF-OPEN (testing recovery)

```
CLOSED: All requests pass through. Track failure rate.
  If failure rate > threshold (e.g., 50%) in rolling window → OPEN

OPEN: Reject all requests immediately. Return fallback. No waiting.
  After timeout (e.g., 30s) → HALF-OPEN

HALF-OPEN: Allow limited requests through. If success → CLOSED. If failure → OPEN.
```

```java
// Resilience4j
CircuitBreakerConfig config = CircuitBreakerConfig.custom()
    .failureRateThreshold(50)              // 50% failure rate opens circuit
    .waitDurationInOpenState(Duration.ofMillis(30000))  // 30s open
    .slidingWindowSize(10)                 // rolling window of 10 requests
    .permittedNumberOfCallsInHalfOpenState(3)
    .build();

CircuitBreaker cb = CircuitBreaker.of("marketDataService", config);
Supplier<MarketData> supplier = CircuitBreaker.decorateSupplier(cb, this::fetchMarketData);
```

### Retry with Exponential Backoff + Jitter
```java
// Without jitter: all clients retry at T=1s, T=2s, T=4s → synchronized storm
// With jitter: each client retries at random(0, 2^attempt) → spread out

int attempt = 0;
while (attempt < MAX_RETRIES) {
    try {
        return callService();
    } catch (RetryableException e) {
        long delay = Math.min(MAX_DELAY, BASE_DELAY * (1L << attempt));
        long jitter = (long)(Math.random() * delay);
        Thread.sleep(delay + jitter);
        attempt++;
    }
}
throw new MaxRetriesExceededException();
```

**Retryable vs non-retryable:**
- Retry: 429 (rate limit), 503 (service unavailable), 500 (might be transient), network timeout
- Don't retry: 400 (bad request), 401 (unauthorized), 404 (not found), 422 (validation error)

### Timeout (Every Outbound Call)
```java
// Never make a call without a timeout
HttpClient client = HttpClient.newBuilder()
    .connectTimeout(Duration.ofSeconds(2))
    .build();

HttpRequest request = HttpRequest.newBuilder()
    .uri(URI.create(url))
    .timeout(Duration.ofSeconds(5))  // read timeout
    .build();
```

**Timeout values:**
- User-facing: 200-500ms (what user perceives as "slow")
- Internal services: 1-5s depending on operation
- Batch operations: 30-120s
- Never: no timeout

### Bulkhead
Separate thread pools per dependency. Failure in one doesn't exhaust all threads.

```java
// Resilience4j ThreadPoolBulkhead
ThreadPoolBulkheadConfig config = ThreadPoolBulkheadConfig.custom()
    .maxThreadPoolSize(10)
    .coreThreadPoolSize(5)
    .queueCapacity(20)
    .build();

// marketDataService gets its own pool of 10 threads
// orderService gets its own pool of 10 threads  
// If marketData hangs: only its 10 threads affected, not order processing
```

---

## Saga Pattern in Detail

### Choreography Saga (Event-Driven)

```
OrderService:
  1. Validates order
  2. Publishes: OrderCreated { orderId, customerId, items, amount }

PaymentService:
  Subscribes to: OrderCreated
  3. Charges customer
  4. Publishes: PaymentProcessed { orderId } OR PaymentFailed { orderId, reason }

InventoryService:
  Subscribes to: PaymentProcessed
  5. Reserves inventory
  6. Publishes: InventoryReserved { orderId } OR InventoryFailed { orderId }

ShippingService:
  Subscribes to: InventoryReserved
  7. Creates shipment
  8. Publishes: ShipmentCreated { orderId }

--- Failure Case ---
PaymentService publishes: PaymentFailed { orderId }

OrderService:
  Subscribes to: PaymentFailed
  9. Cancels order (compensating transaction)
  10. Publishes: OrderCancelled { orderId }
```

**Problems with Choreography:**
- No single place to see state of saga
- Adding new step requires modifying multiple services
- Cyclic dependencies possible
- Hard to test

### Orchestration Saga

```
OrderSaga (orchestrator — its own service or within OrderService):

1. Call PaymentService.charge(orderId, amount)
   → Success: continue
   → Failure: mark saga failed, return error

2. Call InventoryService.reserve(orderId, items)
   → Success: continue
   → Failure: Call PaymentService.refund(orderId, amount) [compensate step 1]
              mark saga failed

3. Call ShippingService.createShipment(orderId)
   → Success: saga complete
   → Failure: Call InventoryService.release(orderId) [compensate step 2]
              Call PaymentService.refund(orderId, amount) [compensate step 1]
              mark saga failed
```

**Orchestrator must be idempotent:** If orchestrator crashes mid-saga and restarts, it replays from last checkpoint. Each step must handle being called twice.

---

## CQRS + Event Sourcing

### CQRS (Command Query Responsibility Segregation)
```
Write path (Commands):
  POST /orders → OrderCommandService → validates → writes to PostgreSQL → publishes OrderCreated

Read path (Queries):
  GET /orders/summary → OrderQueryService → reads from Elasticsearch read model
  GET /dashboard → DashboardQueryService → reads from pre-aggregated Redis cache

Sync:
  OrderProjectionService: consumes Kafka → updates Elasticsearch + Redis
```

**Why:** Write model = normalized (ACID), Read model = denormalized (fast).
Scale write path and read path independently. Add new read models without changing write model.

### Event Sourcing (Full Pattern)
```java
// Event store (append-only)
interface EventStore {
    void append(String streamId, List<Event> events, int expectedVersion);
    List<Event> readStream(String streamId, int fromVersion);
}

// Aggregate root
class Account {
    private String id;
    private BigDecimal balance;
    private int version;
    
    // Rebuild state from events
    static Account reconstitute(List<Event> events) {
        Account account = new Account();
        events.forEach(account::apply);
        return account;
    }
    
    void withdraw(BigDecimal amount) {
        if (balance.compareTo(amount) < 0) throw new InsufficientFundsException();
        apply(new WithdrawalMade(id, amount, Instant.now())); // raises event
    }
    
    private void apply(WithdrawalMade event) {
        balance = balance.subtract(event.amount());
        version++;
    }
}

// Snapshot every 50 events
if (account.version() % 50 == 0) {
    snapshotStore.save(new AccountSnapshot(account.id(), account.balance(), account.version()));
}
```

---

## Database Per Service

### Why
- Independent schema evolution (service A can change its DB without affecting B)
- Technology choice per service (service A uses PostgreSQL, service B uses Cassandra)
- Independent scaling

### How to Handle Queries Across Services

**Option 1: API Composition**
Gateway calls ServiceA and ServiceB, joins results in memory.
Works for small datasets. Not for aggregate analytics.

**Option 2: CQRS with Dedicated Read Model**
Event-driven sync to an analytics DB (Elasticsearch, ClickHouse) that spans all domains.
Query the analytics DB for cross-service queries.

**Option 3: Shared DB (Anti-Pattern — Avoid)**
Two services sharing a DB is a deployment monolith.
Schema changes in one service can break another.
Only acceptable: during legacy migration as transitional state.

---

## Service Mesh vs API Gateway

### API Gateway (North-South Traffic — external → internal)
- Entry point for external clients
- Handles: auth, rate limiting, routing, SSL termination, request transformation
- Examples: Kong, AWS API Gateway, Nginx, Traefik

### Service Mesh (East-West Traffic — internal → internal)
- Handles: mTLS between services, observability, traffic management, circuit breaking
- Sidecar proxy (Envoy) alongside every service — transparent to app
- No app code changes needed for telemetry, retries, timeouts, circuit breaking
- Examples: Istio, Linkerd, Consul Connect

### When to Use Which
- API Gateway always: need external entry point
- Service mesh: many services, need zero-trust security, auto-telemetry, traffic control
- Both together: API Gateway → (public traffic) → Service Mesh internal network

---

## Deployment Patterns

### Blue-Green
```
Blue: v1.0 currently serving 100% traffic
Green: v1.1 deployed, not serving traffic

Tests pass on Green → switch load balancer from Blue to Green
If issue: switch back to Blue in seconds (instant rollback)

Requirement: 2x infrastructure cost during switch
```

### Canary
```
v1.0: 95% traffic
v1.1: 5% traffic (canary)

Monitor error rate, latency, business metrics on canary.
If healthy: gradually increase: 10% → 25% → 50% → 100%
If degraded: route 0% to canary (abort)

Kubernetes: Argo Rollouts or Flagger automates this
```

### Feature Flags
```java
// LaunchDarkly / Unleash / custom Redis flag
if (featureFlags.isEnabled("new-order-matching-engine", userId)) {
    return newMatchingEngine.match(order);
} else {
    return oldMatchingEngine.match(order);
}
```

Benefits:
- Deploy code without activating feature
- A/B test (50% users on new algorithm)
- Kill switch (instant disable without deploy)
- Gradual rollout by user segment

---

## Distributed Tracing in Microservices

### Context Propagation
```
Client → ServiceA → ServiceB → ServiceC
         traceId=abc, spanId=1  → traceId=abc, spanId=2  → traceId=abc, spanId=3
                                    parentSpanId=1            parentSpanId=2
```

Headers (W3C TraceContext):
```
traceparent: 00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01
             version-traceId(128bit)              -parentSpanId(64bit)-flags
```

### OpenTelemetry (Java)
```java
// Auto-instrumentation: java -javaagent:opentelemetry-javaagent.jar -jar app.jar
// OTEL_EXPORTER_OTLP_ENDPOINT=http://jaeger:4317

// Manual span
Span span = tracer.spanBuilder("processOrder")
    .setAttribute("order.id", orderId)
    .setAttribute("order.amount", amount)
    .startSpan();
try (Scope scope = span.makeCurrent()) {
    // business logic
} catch (Exception e) {
    span.recordException(e);
    span.setStatus(StatusCode.ERROR, e.getMessage());
    throw e;
} finally {
    span.end();
}
```

### Tail-Based Sampling
Don't decide to sample at start of request (head-based).
Buffer all spans. If request had errors OR was slow → always keep (100% sampling).
For successful fast requests → keep only 1%.
Result: never lose error traces, dramatically reduce storage for happy path.
