# Security Deep Dive

## Authentication vs Authorization
- **AuthN (Authentication):** Who are you? (identity verification)
- **AuthZ (Authorization):** What can you do? (permission check)

Always authenticate before authorizing.

---

## JWT (JSON Web Token)

### Structure
```
header.payload.signature

Header:  { "alg": "RS256", "typ": "JWT" }   → base64url encoded
Payload: { "sub": "user123", "exp": 1234567890, "roles": ["trader"] } → base64url encoded
Signature: RSASHA256(base64(header) + "." + base64(payload), privateKey)
```

### RS256 vs HS256
- **HS256:** HMAC-SHA256. Same key to sign AND verify. All services need the secret.
  **Risk:** Any service that verifies can also forge tokens.
- **RS256:** RSA signature. Private key signs (only auth service has it). Public key verifies (any service).
  **Preferred:** services only need public key → can verify without being able to forge.

### JWT Attacks
1. **`alg: none` attack:** Attacker strips signature, sets alg=none. Vulnerable libraries accept it.
   **Fix:** Never accept alg=none. Whitelist allowed algorithms explicitly.
2. **Algorithm confusion (RS256 → HS256):** Attacker tells server to use HS256 with the public key as HMAC secret.
   **Fix:** Never use algorithm from JWT header. Pin algorithm server-side.
3. **Weak secret:** HS256 with `secret123` is brute-forceable offline.
   **Fix:** Use RS256, or 256-bit random HS256 secret.
4. **No expiry validation:** Expired tokens accepted.
   **Fix:** Always validate `exp` claim. Reject expired tokens.

### Token Revocation Problem
JWT is stateless — server has no list of issued tokens. Cannot revoke individual token.

**Solutions:**
- **Short expiry (15 min) + refresh token:** Access token expires quickly. Refresh token is stateful (stored in DB), can be revoked.
- **Token blocklist in Redis:** On logout, add JTI (JWT ID) to Redis set with same TTL. On auth: check blocklist.
- **Token versioning:** Add `token_version` to JWT payload. On revocation: increment DB version. On auth: reject if JWT version < DB version.

---

## OAuth2 Flows

### Authorization Code Flow (Browser apps, mobile)
```
1. User clicks "Login with Google"
2. App redirects to Google: /auth?response_type=code&client_id=X&redirect_uri=Y&scope=openid email
3. User authenticates with Google, grants consent
4. Google redirects to app: /callback?code=AUTHORIZATION_CODE
5. App server exchanges code for tokens: POST /token { code, client_secret }
6. Google returns: { access_token, refresh_token, id_token }
7. App uses access_token to call Google APIs
```

**PKCE (Proof Key for Code Exchange):** For mobile/SPA where client_secret can't be kept secret.
- App generates random `code_verifier`, computes `code_challenge = SHA256(code_verifier)`
- Sends `code_challenge` with auth request
- Exchanges code with `code_verifier` (Google verifies SHA256 matches)
- Prevents authorization code interception attacks

### Client Credentials Flow (Service-to-Service)
```
No user involved. Service authenticates directly.
POST /token
  { grant_type: client_credentials, client_id: X, client_secret: Y, scope: payments:write }

Returns: { access_token, expires_in }
```

**Your Trading API Portal uses this!** (api_key → request_token → access_token)

### Implicit Flow (DEPRECATED)
Tokens returned in URL fragment. Vulnerable to token leakage via browser history, Referer headers.
Use Authorization Code + PKCE instead.

---

## Session-Based Auth vs Token-Based

| | Session | JWT |
|--|---------|-----|
| State | Server-side (Redis) | Stateless (client-side) |
| Revocation | Instant (delete session) | Hard (requires blocklist) |
| Scale | Need shared session store | No shared state needed |
| Size | Small session ID | JWT can be large (all claims) |
| When | Traditional web apps, need instant revoke | APIs, microservices, mobile |

---

## API Key Authentication (Your Resume Item — Trading API Portal)

### Your Implementation:
```
api_key → request_token → SHA-256 hash → access_token
```

### Production API Key Pattern:
```
API Key: sk_live_abc123xyz...  (random, high entropy, 256-bit)
Never transmitted in URL. Header only: Authorization: Bearer sk_live_...
Store in DB: hash of key (bcrypt or SHA-256 with salt), not plaintext
```

### HMAC Request Signing (Secure API Keys)
```
Message = METHOD + \n + Path + \n + Body + \n + Timestamp
Signature = HMAC-SHA256(Message, api_secret)
Header: X-Signature: sha256=<hex_signature>
Header: X-Timestamp: 1234567890  (reject if > 5 min old — replay prevention)
```
Used by: GitHub webhooks, AWS S3, Stripe, Zerodha Kite Connect.

---

## mTLS (Mutual TLS)

Standard TLS: server proves identity to client.
mTLS: both sides present certificates.

```
Client → Server: ClientHello
Server → Client: ServerHello + ServerCertificate
Server → Client: CertificateRequest (unusual in standard TLS)
Client → Server: ClientCertificate + ClientVerify
```

**Use case:** Service-to-service auth in microservices. No API keys needed.
**Istio** does this automatically — sidecar proxies manage certs via SPIFFE/SPIRE.

---

## RBAC vs ABAC

### RBAC (Role-Based Access Control)
- Permissions assigned to roles. Users assigned to roles.
- `admin` role → can do everything
- `trader` role → can place orders, view portfolio
- `readonly` role → can only view
- Simple, widely understood, works for most use cases

### ABAC (Attribute-Based Access Control)
- Permissions based on attributes of user, resource, environment
- `IF user.department == resource.department AND environment.time IN business_hours THEN ALLOW`
- More flexible, more complex, harder to audit
- Use when RBAC becomes unmanageable (too many roles, dynamic permissions)

### Casbin (Go library for authz)
```go
// Model: sub, obj, act
// Policy: alice, /portfolio, GET → allow
enforcer, _ := casbin.NewEnforcer("model.conf", "policy.csv")
ok, _ := enforcer.Enforce("alice", "/portfolio", "GET") // true/false
```

---

## Common Attacks & Defenses

### SQL Injection
```java
// VULNERABLE:
"SELECT * FROM users WHERE id = " + userId  // userId = "1 OR 1=1"

// SAFE (parameterized query):
PreparedStatement stmt = conn.prepareStatement("SELECT * FROM users WHERE id = ?");
stmt.setInt(1, userId);
```

### XSS (Cross-Site Scripting)
```java
// VULNERABLE (reflected):
response.write("<div>" + request.getParam("name") + "</div>");  // name = <script>alert(1)</script>

// SAFE:
response.setHeader("Content-Security-Policy", "default-src 'self'");
response.write("<div>" + HtmlUtils.htmlEscape(name) + "</div>");  // encode output
// HttpOnly cookies: document.cookie cannot access → XSS can't steal session
```

### CSRF (Cross-Site Request Forgery)
Malicious site makes browser send authenticated request to your API.

```
// SAFE: SameSite cookie attribute
Set-Cookie: session=abc; SameSite=Strict; HttpOnly; Secure
// SameSite=Strict: cookie not sent on cross-site requests at all
// SameSite=Lax: cookie sent on top-level navigation GET only

// SAFE: CSRF token in form
<input type="hidden" name="csrf_token" value="random_token">
// Verify server-side. Cross-origin JS cannot read the token.
```

### SSRF (Server-Side Request Forgery)
Server fetches user-supplied URL → attacker targets internal services.
```
User input: url = "http://169.254.169.254/latest/meta-data/iam/credentials"
# AWS metadata endpoint — returns credentials if unprotected
```
**Defense:** Whitelist allowed domains/IPs. Block RFC 1918 ranges (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16). Block 169.254.0.0/16 (link-local). Use IMDSv2 with session tokens.

### Timing Attacks on Secrets
```java
// VULNERABLE: short-circuit comparison
if (userToken.equals(expectedToken)) { ... }  // returns false faster for wrong prefix

// SAFE: constant-time comparison
MessageDigest.isEqual(userToken.getBytes(), expectedToken.getBytes());
// Java: MessageDigest.isEqual, Python: hmac.compare_digest, Go: subtle.ConstantTimeCompare
```

---

## Rate Limiting (Your Resume Item — Go Deep)

### Algorithms (Know All 5)

**1. Fixed Window Counter**
```
Window: 1 minute
Counter resets every minute boundary
Allows 2x rate at window boundaries (burst attack: 100 req at :59, 100 req at :01)
```

**2. Sliding Window Log**
```
Store timestamp of every request in sorted set (Redis ZASET)
On request: remove entries older than window, count remaining, check limit
Accurate but O(N) memory per user
```

**3. Sliding Window Counter (Your Implementation Approximation)**
```
Current window count + (previous window count * overlap fraction)
60% into current 1-min window → 40% of previous window + 100% of current window
Trade-off: ~0.003% error rate, O(1) memory
```

**4. Token Bucket**
```
Bucket holds max N tokens. Refill at R tokens/sec.
Request consumes 1 token. If empty → reject.
Allows bursting up to N (bucket capacity).
Good for: allow short bursts, smooth average rate.
```

**5. Leaky Bucket**
```
Requests enter bucket (queue). Process at constant rate.
If bucket full → reject.
Smooths bursty traffic to constant output rate.
Good for: protecting downstream from bursts.
```

### Your Redis+Lua Rate Limiter (Explain This Cold)
```lua
-- Atomic sliding window counter in Redis
local key = KEYS[1]            -- "rate_limit:user123:1min"
local window = tonumber(ARGV[1])  -- 60000 ms
local limit = tonumber(ARGV[2])   -- 100
local now = tonumber(ARGV[3])     -- current timestamp ms

-- Remove expired entries
redis.call('ZREMRANGEBYSCORE', key, 0, now - window)

-- Count current entries
local count = redis.call('ZCARD', key)

if count < limit then
  redis.call('ZADD', key, now, now)  -- add current timestamp
  redis.call('PEXPIRE', key, window)  -- TTL cleanup
  return 1  -- allowed
else
  return 0  -- rate limited
end
```

Why Lua: entire script = single atomic Redis operation. No race condition between ZCARD and ZADD.

---

## Secrets Management

### Don't Do
- Hardcode secrets in code
- Store in environment variables without rotation
- Log secrets (check your logging configuration!)
- Commit secrets to git (even "private" repos)

### HashiCorp Vault
```
Dynamic secrets: Vault creates DB credentials on demand, leases them (1h TTL)
No shared service credentials. Each instance gets unique credentials.
Auto-rotate: Vault renews lease or creates new credentials before expiry
Audit log: every secret access is logged
```

### Kubernetes Secrets
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: db-credentials
type: Opaque
data:
  password: cGFzc3dvcmQxMjM=  # base64 encoded (NOT encrypted by default!)
```
**Warning:** Kubernetes Secrets are base64 encoded, not encrypted. Use:
- External Secrets Operator + Vault/GCP Secret Manager
- Sealed Secrets (Bitnami) — encrypted with cluster key
- SOPS + GitOps

### Encryption Keys (KMS)
- Never store encryption keys alongside encrypted data
- Use KMS (GCP KMS, AWS KMS) — keys never leave HSM
- Envelope encryption: data encrypted with DEK, DEK encrypted with KMS key
  DEK stored alongside data. KEK lives in KMS. Rotating KEK doesn't require re-encrypting data.
