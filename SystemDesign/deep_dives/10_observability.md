# Observability Deep Dive
# Your strength — go deeper than anyone else in interviews.

## The Three Pillars

```
Metrics  → "Something is wrong" (alert triggers)
Logs     → "What happened" (investigation)
Traces   → "Where it happened" (which service, which call)

You need all three. Each answers a different question.
Metrics without traces: know payment latency is high, don't know which service.
Traces without metrics: no aggregated view, can't set alerts.
Logs without traces: can't correlate logs across 10 services for one request.
```

---

## Prometheus Deep Dive

### Data Model
```
metric_name{label1="value1", label2="value2"} numeric_value [timestamp]

Examples:
http_requests_total{method="POST",endpoint="/payments",status="200"} 1234
http_request_duration_seconds{method="POST",endpoint="/payments",le="0.1"} 1100
jvm_heap_used_bytes{instance="app-1:8080",job="payment-service"} 536870912
```

### Four Metric Types

**Counter** (monotonically increasing, never decreases, reset on restart)
```java
// Java (Micrometer)
Counter paymentCounter = Counter.builder("payments.total")
    .tag("status", "success")
    .description("Total payments processed")
    .register(meterRegistry);
paymentCounter.increment();

// PromQL: rate of payments per second (average over 5 min window)
rate(payments_total{status="success"}[5m])
```

**Gauge** (can go up or down, current snapshot value)
```java
Gauge.builder("jvm.threads.active", threadBean, ThreadMXBean::getThreadCount)
    .register(meterRegistry);

// PromQL: current value
jvm_threads_active{job="payment-service"}
```

**Histogram** (sample observations into configurable buckets, calculate quantiles)
```java
Timer timer = Timer.builder("http.request.duration")
    .tag("endpoint", "/payments")
    .publishPercentileHistogram()  // enables histogram_quantile in PromQL
    .sla(Duration.ofMillis(50), Duration.ofMillis(100), Duration.ofMillis(500))
    .register(meterRegistry);

timer.record(() -> processPayment());

// PromQL: p99 latency
histogram_quantile(0.99, rate(http_request_duration_seconds_bucket{endpoint="/payments"}[5m]))
```

**Summary** (pre-computed quantiles, NOT aggregatable across instances)
```
# Don't use Summary if you run multiple app instances.
# histogram_quantile() aggregates correctly across instances.
# Summary quantiles cannot be aggregated (adding p99 of two instances ≠ p99 of all).
```

### Histogram vs Summary — The Critical Difference
```
Histogram: store count per bucket (server-side), compute quantile in PromQL (client)
  ✓ Aggregatable across instances: sum(rate(bucket[5m])) then histogram_quantile
  ✓ Can compute any quantile at query time
  ✗ Requires choosing bucket boundaries upfront

Summary: pre-compute quantiles on client (in your app process)
  ✗ NOT aggregatable: p99 from instance1 + p99 from instance2 ≠ p99 of all
  ✓ More accurate (no approximation from buckets)
  ✗ Cannot change quantiles without redeployment

Rule: Always use Histogram for Prometheus. Use Summary only for single-instance or exact quantile needs.
```

### PromQL Essential Queries
```promql
# Rate of requests per second (5 min window)
rate(http_requests_total[5m])

# Error rate (fraction of 5xx responses)
rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m])

# p99 latency
histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, endpoint))

# CPU usage per pod
100 - (avg by (instance) (rate(node_cpu_seconds_total{mode="idle"}[5m])) * 100)

# JVM GC pause time
rate(jvm_gc_pause_seconds_sum[5m]) / rate(jvm_gc_pause_seconds_count[5m])

# Kafka consumer lag
kafka_consumer_group_lag{group="payment-processor", topic="payments"}

# Increase over last hour (for counters — works across restarts with irate/increase)
increase(payments_total{status="success"}[1h])

# Alert: error rate > 1% for 5 minutes
rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m]) > 0.01
```

### Cardinality Problem
```
NEVER use high-cardinality values as labels:
  Bad:  http_requests_total{user_id="12345"}    # millions of users = millions of time series
  Bad:  http_requests_total{request_id="uuid"}  # unique per request = infinite series
  Good: http_requests_total{endpoint="/payments", status="200"}

High cardinality kills Prometheus:
  - Metric with 1M label combinations = 1M time series
  - Each time series = memory + storage
  - Prometheus OOM at high cardinality

Rule: max ~100 unique values per label. Endpoint, status code, pod name = OK. user_id = never.
```

### Recording Rules (Pre-compute expensive queries)
```yaml
# prometheus.yml
groups:
  - name: payment_metrics
    interval: 1m
    rules:
      # Pre-compute error rate (expensive query, computed once per minute)
      - record: job:http_error_rate:rate5m
        expr: rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m])
      
      # Pre-compute p99 (histogram_quantile is expensive)
      - record: job:http_latency_p99:rate5m
        expr: histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, job))
```

### Alerting Rules
```yaml
groups:
  - name: payment_alerts
    rules:
      - alert: HighErrorRate
        expr: job:http_error_rate:rate5m > 0.01
        for: 5m                          # must be true for 5 min (prevent flapping)
        labels:
          severity: critical
          team: payments
        annotations:
          summary: "High error rate: {{ $value | humanizePercentage }}"
          runbook: "https://wiki/runbooks/high-error-rate"
      
      - alert: KafkaConsumerLagHigh
        expr: kafka_consumer_group_lag{group="payment-processor"} > 10000
        for: 10m
        labels:
          severity: warning
```

---

## SLO / SLA / SLI (Know These Cold)

### Definitions
```
SLI (Service Level Indicator) — what you measure
  Example: "percentage of /payments requests returning 2xx in < 500ms"

SLO (Service Level Objective) — your target
  Example: "99.9% of /payments requests return 2xx in < 500ms over 30 days"

SLA (Service Level Agreement) — contractual commitment with consequences
  Example: "If availability < 99.5% in any month, customer gets credit"
  SLA is always less ambitious than SLO (buffer for SLA breach)
```

### Error Budget
```
SLO: 99.9% availability → 0.1% error budget
Monthly: 0.1% × 43,800 minutes = 43.8 minutes downtime allowed

If 15 minutes lost in week 1: 28.8 minutes remain for rest of month.
If budget exhausted: freeze all non-critical changes until next month.

This is the SRE model (Google SRE book).
```

### Burn Rate Alerting (Modern Approach)
```
Burn rate: how fast you consume error budget relative to expected rate

1x burn rate = consume budget at exactly right pace (exhaust at month end)
6x burn rate = exhaust budget in 5 days (30/6)
14.4x burn rate = exhaust budget in ~50 hours (page immediately)

Alert configuration:
  Fast burn (urgent): burn_rate > 14.4 for 1 hour AND burn_rate > 14.4 for 5 min
    → PagerDuty page, all hands
  
  Slow burn (warning): burn_rate > 6 for 6 hours AND burn_rate > 6 for 30 min
    → Slack alert, ticket

PromQL for burn rate:
  (
    rate(http_requests_total{status=~"5.."}[1h]) /
    rate(http_requests_total[1h])
  ) / 0.001  # 0.001 = error budget rate (1 - SLO = 0.001 for 99.9% SLO)
```

---

## Distributed Tracing Deep Dive

### Trace Anatomy
```
Trace: one end-to-end request (one traceId)
Span: one operation within the trace (one spanId)

Trace ID: abc123 (128-bit, propagated through all services)
Spans:
  Span 1: API Gateway (parentSpan=nil)       0ms → 180ms
    Span 2: Auth Service (parent=Span 1)     5ms → 15ms
    Span 3: Payment Service (parent=Span 1)  15ms → 175ms
      Span 4: DB Query (parent=Span 3)       20ms → 50ms
      Span 5: Redis Get (parent=Span 3)      55ms → 58ms
      Span 6: Bank API Call (parent=Span 3)  60ms → 160ms

Span 6 is the bottleneck (100ms of the 180ms total).
Without tracing: "payments are slow" — no idea why.
With tracing: "bank API call is 100ms" — actionable.
```

### OpenTelemetry Setup (Java)
```java
// Auto-instrumentation (zero code change):
// java -javaagent:opentelemetry-javaagent.jar \
//      -Dotel.service.name=payment-service \
//      -Dotel.exporter.otlp.endpoint=http://tempo:4317 \
//      -jar app.jar

// Manual span creation
@Autowired
private Tracer tracer;

public PaymentResult processPayment(PaymentRequest request) {
    Span span = tracer.spanBuilder("process-payment")
        .setAttribute("payment.amount", request.getAmount())
        .setAttribute("payment.currency", request.getCurrency())
        .setAttribute("payment.method", request.getMethod().toString())
        .startSpan();
    
    try (Scope scope = span.makeCurrent()) {
        // business logic — child spans created automatically by auto-instrumentation
        PaymentResult result = bankClient.charge(request);
        span.setAttribute("payment.status", result.getStatus().toString());
        return result;
    } catch (Exception e) {
        span.recordException(e);
        span.setStatus(StatusCode.ERROR, e.getMessage());
        throw e;
    } finally {
        span.end();
    }
}
```

### Grafana Stack (Your Setup)
```
Metrics: Prometheus → Grafana (PromQL queries)
Logs:    Promtail → Loki → Grafana (LogQL queries)
Traces:  OTLP → Grafana Tempo → Grafana (trace explorer)

Key Grafana feature: Exemplars
  Histogram metric point → link to a specific trace
  See high-latency request → click → see exact trace
  Jump from metric to trace without searching by time
```

### LogQL (Loki Query Language)
```logql
# All error logs from payment service
{app="payment-service"} |= "ERROR"

# Parse JSON logs and filter by field
{app="payment-service"} | json | level="error" | duration > 1000

# Log rate (errors per minute)
rate({app="payment-service"} |= "ERROR" [1m])

# Payment errors by type
sum by (error_code) (
  rate({app="payment-service"} | json | level="error" [5m])
)

# Extract field from log and use as metric
{app="payment-service"} | json | unwrap duration_ms | quantile_over_time(0.99, [5m])
```

---

## Profiling in Production

### Java Profiling
```
Async-profiler (best for production, low overhead):
  ./profiler.sh -d 30 -f flamegraph.html <PID>
  
JVM Flight Recorder (zero overhead, built-in):
  jcmd <PID> JFR.start duration=60s filename=recording.jfr
  jcmd <PID> JFR.dump filename=recording.jfr
  Open in JDK Mission Control

Types of profiling:
  CPU profiling: where is CPU time spent (hotspot functions)
  Allocation profiling: where is memory allocated (GC pressure)
  Lock profiling: where are threads blocked on locks
```

### Go Profiling (pprof)
```go
// Add to your Go service
import _ "net/http/pprof"
go http.ListenAndServe(":6060", nil)

// Commands:
// CPU profile (30 seconds):
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

// Heap profile:
go tool pprof http://localhost:6060/debug/pprof/heap

// Goroutine dump (detect leaks):
curl http://localhost:6060/debug/pprof/goroutine?debug=2

// Flamegraph:
go tool pprof -http=:8080 profile.pb.gz
```

### Continuous Profiling
Pyroscope: continuous low-overhead profiling, stores profiles over time.
Correlate performance regressions with code changes.
```
"Our p99 latency increased after deploy on Tuesday"
→ Pyroscope: compare CPU flamegraph before vs after deploy
→ See: new function "calculateRiskScore" consuming 30% more CPU
```

---

## Grafana Dashboard Design

### Key Dashboards to Have (Every Microservice)
```
Row 1: RED Metrics (Request rate, Error rate, Duration)
  - Requests per second
  - Error rate (% 5xx)
  - p50/p90/p99 latency

Row 2: Resource Utilization (USE Method)
  - CPU usage (%)
  - Memory usage (heap + off-heap)
  - GC pause time
  - Thread pool active/waiting
  - DB connection pool usage

Row 3: Dependencies
  - Kafka consumer lag per group
  - DB query latency p99
  - Redis hit ratio
  - External API error rate (bank, payment processor)

Row 4: Business Metrics
  - Payments per second (by status)
  - Failed payments (by error type)
  - Settlement batch progress
```

### Alerting Hierarchy
```
P0 (Page immediately, wake someone at 3am):
  - Error rate > 5% for 5 minutes
  - Payment failure rate > 2%
  - Service completely unavailable

P1 (Page during business hours, urgent):
  - Error rate > 1% for 15 minutes
  - p99 latency > 2s for 10 minutes
  - Kafka consumer lag > 10,000 for 10 minutes

P2 (Slack alert, fix today):
  - Error rate > 0.1% for 30 minutes
  - Disk > 80% full
  - Memory > 90% for 20 minutes

P3 (Ticket, fix this week):
  - Slow query log entries increasing
  - Cache hit ratio < 80%
```
