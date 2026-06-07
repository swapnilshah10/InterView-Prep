# API Design Deep Dive

## REST Design Principles

### HTTP Verbs — Exact Semantics
| Method | Idempotent | Safe | Body | Use |
|--------|-----------|------|------|-----|
| GET | Yes | Yes | No | Retrieve resource |
| POST | No | No | Yes | Create resource, trigger action |
| PUT | Yes | No | Yes | Replace entire resource |
| PATCH | No | No | Yes | Partial update |
| DELETE | Yes | No | No | Delete resource |

**Idempotent:** calling N times = calling once (same result, no extra side effects)
**Safe:** does not modify state (GET, HEAD, OPTIONS)

### Status Codes — Know All of These
```
200 OK               — successful GET, PUT, PATCH, DELETE with response body
201 Created          — successful POST that created a resource (include Location header)
204 No Content       — successful DELETE or PUT with no response body
400 Bad Request      — client sent malformed request (missing field, wrong type)
401 Unauthorized     — not authenticated (send credentials)
403 Forbidden        — authenticated but not authorized (insufficient permissions)
404 Not Found        — resource doesn't exist
409 Conflict         — state conflict (duplicate idempotency key, optimistic lock)
410 Gone             — resource existed but permanently deleted (not 404)
422 Unprocessable    — syntactically valid but semantically wrong (business rule violation)
429 Too Many Requests — rate limit exceeded (include Retry-After header)
500 Internal Error   — unexpected server error (never expose stack traces to clients)
502 Bad Gateway      — upstream service returned invalid response
503 Service Unavailable — server overloaded or in maintenance (include Retry-After)
504 Gateway Timeout  — upstream service timed out
```

### Idempotency Keys
```
Problem: POST /payments is not idempotent by HTTP definition.
If client retries after timeout, payment is created twice.

Solution: Client generates UUID per request intention.
Header: Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000

Server:
1. Check Redis: GET idempotency:550e...
2. Hit → return cached 200/201 response body
3. Miss → process → cache response with 24h TTL → return response

Client can safely retry any POST with same Idempotency-Key.
```

### Pagination

**Offset Pagination (simple, but has problems):**
```
GET /orders?page=3&limit=20
SQL: SELECT * FROM orders ORDER BY created_at DESC LIMIT 20 OFFSET 60

Problems:
- Expensive: DB must scan and discard OFFSET rows
- Unstable: row inserted during pagination shifts all subsequent pages
  (page 2 shows same item as page 1, or skips an item)
- Total count is expensive: SELECT COUNT(*) for large tables
```

**Cursor Pagination (production choice):**
```
GET /orders?limit=20&after=cursor_xyz
cursor = base64(last_item_id or last_timestamp)

SQL: SELECT * FROM orders WHERE id < :cursor ORDER BY id DESC LIMIT 20
Response: { "data": [...], "next_cursor": "cursor_abc", "has_more": true }

Pros: O(1) regardless of page number. Stable on insert/delete. Efficient (uses index).
Cons: Cannot jump to page N. Harder to implement. Cannot get total count easily.
When: Any production pagination. Always use for user-facing feeds.
```

**Keyset Pagination (for multi-column sort):**
```
WHERE (created_at, id) < (:last_created_at, :last_id)
ORDER BY created_at DESC, id DESC
LIMIT 20

Handles ties on created_at by using id as tiebreaker.
```

### API Versioning Strategies
```
URL path:    GET /api/v1/users      — visible, simple, breaks REST (version is not a resource)
Header:      GET /api/users + Accept: application/vnd.myapp.v1+json — clean, hard to test
Query param: GET /api/users?version=1 — easy to test, can be cached badly
Subdomain:   GET https://v1.api.myapp.com/users — separate deployment possible

Recommendation: URL path versioning. Most common, simplest for clients.
```

### Rate Limiting Response
```
HTTP/1.1 429 Too Many Requests
X-RateLimit-Limit: 1000         # requests allowed per window
X-RateLimit-Remaining: 0        # requests remaining in window
X-RateLimit-Reset: 1234567890   # epoch seconds when window resets
Retry-After: 30                  # seconds to wait before retrying

Body: { "error": "rate_limit_exceeded", "retry_after_seconds": 30 }
```

### REST Errors — Consistent Format
```json
{
  "error": {
    "code": "INSUFFICIENT_BALANCE",
    "message": "Account balance ₹500 is less than requested amount ₹1000",
    "request_id": "req_abc123",
    "timestamp": "2026-01-15T10:30:00Z",
    "details": [
      { "field": "amount", "issue": "exceeds_available_balance" }
    ]
  }
}
```

---

## gRPC Deep Dive

### Protobuf Schema
```protobuf
syntax = "proto3";
package trading.v1;

// Field numbers are the wire format — never change or reuse them
message Order {
  string order_id = 1;
  string symbol = 2;
  double quantity = 3;
  double price = 4;
  OrderType type = 5;
  google.protobuf.Timestamp created_at = 6;
}

enum OrderType {
  ORDER_TYPE_UNSPECIFIED = 0;  // always have a zero value
  ORDER_TYPE_MARKET = 1;
  ORDER_TYPE_LIMIT = 2;
}

service OrderService {
  rpc PlaceOrder(PlaceOrderRequest) returns (PlaceOrderResponse);
  rpc WatchOrders(WatchOrdersRequest) returns (stream OrderUpdate);  // server streaming
  rpc BatchPlaceOrders(stream PlaceOrderRequest) returns (BatchPlaceOrderResponse);  // client streaming
  rpc OrderStream(stream OrderRequest) returns (stream OrderResponse);  // bidirectional
}
```

### Schema Evolution Rules
```
SAFE changes (backward + forward compatible):
  - Add new optional field with new field number
  - Add new value to enum (clients must handle unknown enum values)
  - Delete a field (reserved the number: reserved 7;)

BREAKING changes (never do without major version bump):
  - Change field type (int32 → int64 breaks wire format)
  - Reuse field number for different field
  - Rename field (numbers are what matters on wire, names are language-only)
  - Remove enum value (existing serialized data has that value)
```

### gRPC Interceptors (Middleware)
```go
// Unary interceptor (request-response)
func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler) (interface{}, error) {
    
    start := time.Now()
    resp, err := handler(ctx, req)
    duration := time.Since(start)
    
    log.Printf("method=%s duration=%v err=%v", info.FullMethod, duration, err)
    return resp, err
}

// Register
grpc.NewServer(grpc.UnaryInterceptor(loggingInterceptor))

// Chain multiple interceptors
grpc.ChainUnaryInterceptor(authInterceptor, loggingInterceptor, metricsInterceptor)
```

### gRPC Error Codes
```
codes.OK              = 0  // success
codes.Canceled        = 1  // client canceled
codes.InvalidArgument = 3  // bad input (like 400)
codes.NotFound        = 5  // resource not found (like 404)
codes.AlreadyExists   = 6  // conflict (like 409)
codes.PermissionDenied = 7 // forbidden (like 403)
codes.ResourceExhausted = 8 // rate limit (like 429)
codes.Internal        = 13 // server error (like 500)
codes.Unavailable     = 14 // service down (like 503)
codes.Unauthenticated = 16 // not authenticated (like 401)

// Always return status.Error(codes.X, "message")
// Never return raw Go errors — they become codes.Unknown
```

---

## GraphQL

### N+1 Problem and DataLoader
```
Schema:
  type Query { posts: [Post] }
  type Post { id: ID!, title: String!, author: User! }
  type User { id: ID!, name: String! }

Naive resolver:
  posts resolver: SELECT * FROM posts → returns 100 posts
  author resolver (called for each post): SELECT * FROM users WHERE id = ?
  → 1 + 100 = 101 queries!

DataLoader solution:
  Batch all author IDs from all post resolvers in same request
  → SELECT * FROM users WHERE id IN (1, 2, 3, ..., 50)
  → 1 + 1 = 2 queries!
```

```go
// DataLoader in Go
loader := dataloader.NewBatchedLoader(func(ctx context.Context, keys dataloader.Keys) []*dataloader.Result {
    ids := make([]string, len(keys))
    for i, key := range keys { ids[i] = key.String() }
    
    users, _ := db.QueryUsers(ctx, ids)
    // Map results back to same order as keys
    userMap := make(map[string]*User)
    for _, u := range users { userMap[u.ID] = u }
    
    results := make([]*dataloader.Result, len(keys))
    for i, key := range keys {
        results[i] = &dataloader.Result{Data: userMap[key.String()]}
    }
    return results
})
```

### When GraphQL vs REST
```
Use GraphQL when:
  - Multiple client types needing different fields (mobile wants less, web wants more)
  - Rapid frontend iteration (no backend change needed for field additions)
  - Complex nested data relationships
  - BFF (Backend for Frontend) layer aggregating multiple services

Don't use GraphQL when:
  - Simple CRUD API
  - Public API (REST is more standardized, better tooling)
  - File upload/download (REST multipart is simpler)
  - High-performance requirements (REST + CDN caching much simpler)
  - Team unfamiliar with GraphQL complexity (N+1, schema design)
```

---

## Webhooks

### Reliable Webhook Delivery
```
Problem: Customer wants event notification. Their server might be down.

Architecture:
  Event occurs → Kafka topic
  Webhook worker: consumes events, delivers to merchant URLs
  Retry policy: exponential backoff
    Attempt 1: immediate
    Attempt 2: 30s
    Attempt 3: 5 min
    Attempt 4: 30 min
    Attempt 5: 2 hours
    After 5 attempts: DLQ, alert operations

Merchant must be idempotent — webhooks are delivered at-least-once.
Include event_id in payload. Merchant deduplicates by event_id.
```

### HMAC Signature Verification
```python
# Webhook sender (your system)
import hmac, hashlib

def sign_payload(payload: bytes, secret: str) -> str:
    return hmac.new(secret.encode(), payload, hashlib.sha256).hexdigest()

# Header: X-Signature-256: sha256=<hex>

# Webhook receiver (merchant)
def verify_signature(payload: bytes, received_sig: str, secret: str) -> bool:
    expected = "sha256=" + hmac.new(secret.encode(), payload, hashlib.sha256).hexdigest()
    return hmac.compare_digest(expected, received_sig)  # constant-time comparison!
```

### Timestamp in Webhook (Replay Prevention)
```
Include: X-Timestamp: 1234567890 (Unix seconds)
Merchant: reject if |now - timestamp| > 300 seconds (5 minute window)
Prevents replaying old webhooks captured by attacker.
```

---

## API Gateway Patterns

### What API Gateway Does
```
Client → API Gateway → Microservices

API Gateway responsibilities:
1. TLS termination (clients speak HTTPS, backend speaks HTTP)
2. Authentication (verify JWT, extract user_id, inject into header)
3. Rate limiting (per user, per IP, per API key)
4. Request routing (path → service mapping)
5. Request transformation (add headers, strip/add fields)
6. Response transformation (merge responses, filter fields)
7. Caching (cache GET responses at gateway)
8. Logging + tracing (correlate all requests)
9. Circuit breaking (if upstream down, return fallback)
```

### BFF (Backend for Frontend)
```
Problem: Mobile app and web app need different data shapes.
Fetching from microservices: N roundtrips, over-fetching, under-fetching.

Solution: Dedicated BFF per client type.
  Mobile BFF: aggregates User + Portfolio + Orders in one request, returns minimal fields
  Web BFF: aggregates more data, returns richer response
  
Each BFF calls multiple microservices in parallel, merges, returns.
BFF lives close to backend (same network) → internal calls are fast.
Client makes 1 HTTP call instead of N.
```

### Gateway vs Service Mesh
```
API Gateway: North-South traffic (external → internal)
  - Auth, rate limiting, routing for external clients
  - One entry point

Service Mesh: East-West traffic (internal → internal)
  - mTLS between services
  - Automatic retries, circuit breaking, observability
  - Works without app changes (sidecar proxy)

Use both: Gateway for external, mesh for internal.
```
