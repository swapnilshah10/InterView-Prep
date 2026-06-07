# Design: Payment Gateway (Razorpay/Stripe Level)
*Your most important system design. Ace this. It's directly relevant to your work.*

## Step 1: Requirements

### Functional
- Accept payment from customer (card, UPI, net banking, wallet)
- Charge customer and transfer to merchant
- Handle refunds
- Webhook delivery to merchant on payment events
- Dashboard: payment history, settlements, analytics

### Non-Functional
- **Exactly-once processing** — never charge twice, never miss a payment
- **99.99% availability** (4 nines = 52 min downtime/year)
- **Idempotency** — safe to retry any operation
- **Compliance** — PCI-DSS for card data
- Payment confirmation < 3s P95
- 10,000 TPS peak (India payment volume during flash sales)

## Step 2: Core Problem — Idempotency

This is the **most important concept** in payment systems.

### Why Idempotency is Critical
```
Scenario: Customer clicks Pay. Request reaches server. Server charges card.
Network fails. Customer sees error. Customer clicks Pay again.
Without idempotency: customer charged TWICE.
```

### Implementation
```
Client generates UUID: idempotency_key = UUID.randomUUID()
Every payment request includes: X-Idempotency-Key: <uuid>

Server:
1. Check Redis: GET idempotency:<key>
2. If exists → return cached response (same result as first time)
3. If not → process payment
4. Before responding → Redis SET idempotency:<key> <response> EX 86400
5. Return response
```

**Atomicity problem:** What if server processes payment but crashes before setting Redis key?

```sql
-- Solution: Write to DB atomically with payment
BEGIN TRANSACTION;
  INSERT INTO payments (id, idempotency_key, status, amount, ...)
  VALUES (..., 'uuid-123', 'PROCESSING', 1000, ...);
  -- If idempotency_key violates UNIQUE constraint → this is a duplicate → ROLLBACK
COMMIT;
```

**Two-layer dedup:**
1. Redis check (fast, pre-DB): reject in <1ms for known duplicates
2. DB unique constraint (slow, authoritative): catches race conditions (two concurrent requests with same key)

## Step 3: Payment Flow (Detailed)

```
Customer                PaymentGateway              Bank/UPI
   │                         │                          │
   │─── POST /payments ─────→│                          │
   │   { amount, method,     │                          │
   │     idempotency_key }   │                          │
   │                         │──→ Validate idempotency  │
   │                         │──→ Risk check            │
   │                         │──→ Route to processor    │
   │                         │──────────────────────────→│
   │                         │                          │ (process)
   │                         │←─────────────────────────│
   │                         │   { success/failure }    │
   │                         │──→ Update payment record  │
   │                         │──→ Emit PaymentCompleted  │
   │←── 200 { payment_id } ──│                          │
   │    { status: SUCCESS }  │                          │
```

### Payment States (State Machine — Critical)
```
INITIATED → PROCESSING → [SUCCESS | FAILED | TIMEOUT]
                           SUCCESS → SETTLED
                           FAILED → REFUND_REQUESTED → REFUNDED
                           TIMEOUT → → retry → SUCCESS/FAILED
```

Rules:
- States are monotonically forward (can't go from SUCCESS to PROCESSING)
- Each state transition = one DB UPDATE (with expected current state)
- Concurrent transitions handled by optimistic locking:
  ```sql
  UPDATE payments SET status='PROCESSING', version=version+1
  WHERE id=? AND status='INITIATED' AND version=?
  -- If 0 rows updated: concurrent update won, retry
  ```

## Step 4: Architecture

```
Client
  ↓
API Gateway (rate limit, auth, TLS termination)
  ↓
Payment Orchestrator Service
  ├── Idempotency check (Redis)
  ├── Risk/Fraud check (async → don't block payment for >100ms)
  ├── Payment Router (select processor: Razorpay/PayU/direct bank)
  └── Payment Processor Client
         ↓                    ↓
    Primary Processor    Fallback Processor (if primary fails)
         ↓
    Payment DB (PostgreSQL, single region, strong consistency)
         ↓
    Kafka (emit PaymentCompleted event)
         ↓
    ├── Webhook Service (deliver to merchant)
    ├── Settlement Service (T+1 settlement batches)
    ├── Notification Service (email/SMS to customer)
    └── Analytics Service (Kafka → ClickHouse)
```

## Step 5: Webhook Delivery (Reliable)

### The Problem
Merchant wants notification when payment completes.
Webhook delivery is inherently unreliable (merchant server might be down).

### Solution: At-Least-Once with Dedup at Merchant

```
Payment completes → Kafka event
  ↓
Webhook Service:
  for each merchant webhook URL:
    1. Queue delivery job (with retry)
    2. POST to merchant URL
    3. If 2xx response: mark delivered
    4. If failure/timeout: retry with exponential backoff
       - Retry 1: 30s
       - Retry 2: 5 min
       - Retry 3: 30 min
       - Retry 4: 2 hours
       - Retry 5: 24 hours
       - After 5 retries: alert ops, put in DLQ

Merchant must be idempotent:
  - Include unique event_id in webhook payload
  - Merchant checks if event_id already processed before acting
```

### HMAC Signature (Security)
```
payload = JSON body bytes
signature = HMAC-SHA256(payload, webhook_secret)
Header: X-Razorpay-Signature: <hex_signature>

Merchant verifies:
expected = HMAC-SHA256(request.body, stored_webhook_secret)
if not constant_time_equal(expected, received): reject
```

## Step 6: PCI-DSS Compliance (Card Payments)

### What You Cannot Store
- Full card number (PAN) — only last 4 digits for display
- CVV/CVC — never, under any circumstances
- Full magnetic stripe data

### Tokenization
```
Capture page: hosted by payment gateway (not merchant)
  → Card data NEVER touches merchant servers
  → Gateway creates token: tok_abc123 (represents card, not actual data)
  → Merchant stores token for future charges
  
Future charge: POST /charges { token: tok_abc123, amount: 1000 }
  → Gateway looks up actual card from its PCI-compliant vault
  → Charges card
```

### Key Architecture Principle
**Scope reduction:** Merchant systems never see card data. Only payment gateway's
PCI-scoped environment handles raw card data. Reduces merchant's compliance burden.

## Step 7: Settlement (T+1/T+2)

```
Day 1: Customer pays ₹100 to Merchant
  → Money moves: Customer bank → Acquiring bank (payment gateway's bank)
  → Payment Gateway owes Merchant ₹100 - fees (₹98)

Day 2 (T+1 settlement):
  Settlement batch job:
  1. Calculate net settlement per merchant: SUM(payments) - SUM(refunds) - fees
  2. Initiate NEFT/IMPS to merchant bank account
  3. Generate settlement report
  4. Update settlement_status for each payment

Reconciliation:
  Compare our payment records vs bank statement vs merchant records
  Any discrepancy → alert and manual review
```

## Step 8: Failure Handling

### Network Timeout to Bank
```
POST to bank times out after 30s.
Was payment processed or not? We don't know.
→ Mark payment as TIMEOUT status
→ Query bank's API: GET /payment/status/{bank_ref_id}
→ If SUCCESS: update to SUCCESS (idempotent — bank already processed)
→ If FAILED: update to FAILED
→ If still unknown: retry query with backoff, alert after 5 min
```

### Dual-Write Failure (DB write succeeds, Kafka publish fails)
Solution: Outbox pattern.
```sql
-- In same transaction:
UPDATE payments SET status='SUCCESS' WHERE id=?;
INSERT INTO payment_events (payment_id, event_type, payload, published)
VALUES (?, 'PAYMENT_COMPLETED', '...', false);
```
Outbox publisher: polls `WHERE published=false`, publishes to Kafka, marks published.
CDC (Debezium) variant: reads WAL changes, publishes automatically.

## Step 9: Scale

```
10,000 TPS peak:
  Payment Orchestrator: 50 instances (200 RPS each)
  Redis: cluster, 3 shards × 2 replicas
  PostgreSQL: leader + 2 replicas (writes → leader, reads → replicas)
    At 10K TPS: consider sharding by merchant_id (most queries merchant-scoped)
  
Bottleneck: External bank API (their rate limits, not ours)
  Solution: Per-bank connection pools with circuit breakers
           Multiple bank integrations for failover (Axis → HDFC if Axis down)
```

## Interview Follow-Ups You Must Answer

**Q: How do you handle the case where payment succeeds at bank but your system crashes before writing to DB?**
A: Payment processor returns bank_reference_id. On crash-recovery, we query bank's API using bank_reference_id to reconcile. The bank is the system of record. We sync our state to match.

**Q: How do you prevent double charges if customer clicks Pay twice rapidly?**
A: Three layers: (1) Frontend disables Pay button after first click. (2) Idempotency key from client deduplicates at our API layer. (3) DB unique constraint on idempotency_key as final backstop.

**Q: What if the fraud check service is down?**
A: Two options based on risk tolerance: (a) Fail open — skip fraud check, allow payment (prioritize availability, accept fraud risk). (b) Fail closed — reject payment (prioritize fraud prevention). Typical: fail open with async flagging for manual review.
