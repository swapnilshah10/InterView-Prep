# Networking Deep Dive

## OSI Model — Why It Matters for System Design

```
Layer 7 — Application   HTTP, gRPC, WebSocket, DNS
Layer 6 — Presentation  TLS/SSL, encoding, compression
Layer 5 — Session       (mostly abstracted in modern systems)
Layer 4 — Transport     TCP, UDP — ports, reliability
Layer 3 — Network       IP — routing between machines
Layer 2 — Data Link     MAC addresses — same network segment
Layer 1 — Physical      Cables, WiFi
```

**SD relevance:** L4 LB (TCP level) vs L7 LB (HTTP level). L7 can read headers/paths.
L4 is faster (no TLS termination). L7 enables path routing, A/B testing, auth.

---

## TCP vs UDP

### TCP
- 3-way handshake: SYN → SYN-ACK → ACK
- Reliable: retransmission of lost packets
- Ordered: packets arrive in sequence
- Flow control: receiver advertises window size
- Congestion control: slow start, AIMD
- **When:** anything where correctness > speed (HTTP, databases, Kafka)

### UDP
- No handshake, no reliability, no ordering
- Header = 8 bytes (vs TCP = 20+ bytes)
- **When:** latency > reliability (video streaming, gaming, DNS, QUIC)

### TCP Head-of-Line Blocking
One lost packet blocks all subsequent packets in that stream.
HTTP/2 solves at L7 (multiple streams) but TCP-level blocking remains.
QUIC (HTTP/3) solves by using UDP — stream-level recovery, not connection-level.

---

## HTTP Versions

### HTTP/1.1
- Persistent connections (keep-alive) — reuse TCP connection
- Pipelining — send next request before getting response (broken in practice)
- Head-of-line blocking — sequential request/response on connection
- Solution: multiple TCP connections (browsers open 6 per domain)

### HTTP/2
- **Multiplexing** — multiple streams over single TCP connection
- Binary framing — not text like HTTP/1.1
- Header compression (HPACK) — dictionary-based, significantly reduces header size
- Server push — server can send resources before client asks (rarely used well)
- Still has TCP-level HOL blocking

### HTTP/3 / QUIC
- Runs over UDP, not TCP
- QUIC implements reliability at stream level — one lost packet blocks only that stream
- 0-RTT connection establishment (session resumption)
- Connection migration — change IP (WiFi → 4G) without reconnecting
- TLS 1.3 built-in (cannot be disabled)
- **When:** high-packet-loss networks, mobile clients, latency-critical

---

## TLS / SSL

### Handshake (TLS 1.3 — 1-RTT)
```
Client → Server: ClientHello (supported ciphers, key share)
Server → Client: ServerHello (chosen cipher, key share, certificate, Finished)
Client → Server: Finished
# Connection is established. Total: 1 round trip.
```

### TLS 1.2 vs 1.3
- TLS 1.2: 2 RTT handshake, weaker cipher suites allowed
- TLS 1.3: 1 RTT, removed weak ciphers (RSA key exchange), 0-RTT resumption

### mTLS (Mutual TLS)
- Both client and server present certificates
- Service-to-service auth — no API key needed
- Istio/service mesh implements this automatically
- **When:** internal microservice communication, zero-trust networks

### Certificate Chain
Leaf cert → Intermediate CA → Root CA
Browser trusts Root CAs. Chain must be complete or TLS fails.
SNI (Server Name Indication) — allows multiple certs on one IP.

---

## DNS

### Resolution Flow
```
Browser → OS cache → /etc/hosts → Recursive resolver (ISP/8.8.8.8)
→ Root nameserver (.) → TLD nameserver (.com) → Authoritative nameserver
→ Answer back through chain → cached at each level with TTL
```

### Record Types
- **A** — domain → IPv4 address
- **AAAA** — domain → IPv6 address
- **CNAME** — domain → another domain (cannot be used at zone apex)
- **ALIAS/ANAME** — like CNAME but at zone apex (Route53 Alias records)
- **MX** — mail exchange, with priority
- **TXT** — arbitrary text (SPF, DKIM, domain verification)
- **NS** — authoritative nameservers for zone
- **SRV** — service discovery, port info included

### DNS for Load Balancing
- Multiple A records for same domain — clients round-robin (unreliable)
- Low TTL + health check removal — Route53 health checks, remove unhealthy IPs
- GeoDNS — return different IPs based on client geography
- Latency routing — Route53 latency records, route to lowest-latency region
- **Problem:** DNS caching — TTL must expire before change propagates (set low TTL before change)

### DNS Negative Caching
NXDOMAIN responses also cached. Set low negative TTL.

---

## CDN

### How CDN Works
```
User request → DNS resolves to nearest CDN PoP
CDN PoP has cache hit → serve immediately
Cache miss → CDN fetches from origin → cache → serve
```

### Cache-Control Headers (Critical)
```
Cache-Control: max-age=3600          # cached for 1 hour
Cache-Control: no-cache              # must revalidate with origin
Cache-Control: no-store              # never cache (sensitive data)
Cache-Control: public                # CDN can cache
Cache-Control: private               # only browser can cache (not CDN)
Cache-Control: s-maxage=86400        # CDN cache duration (overrides max-age for proxies)
ETag: "33a64df5"                     # version identifier for conditional requests
```

### CDN Invalidation
- Purge by URL — immediate but expensive at scale
- Purge by tag/surrogate key — batch invalidation (Fastly, Cloudflare)
- Versioned URLs — `/static/app.v3.js` — no invalidation needed, new URL on deploy

### Origin Pull vs Origin Push
- Pull: CDN fetches from origin on first miss. Simpler. Standard.
- Push: You push content to CDN proactively. Good for large files known in advance (video).

---

## WebSockets

### Handshake
```
GET /chat HTTP/1.1
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==

HTTP/1.1 101 Switching Protocols
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=
```

### WebSocket at Scale Challenges
- Connections are stateful — can't route to any backend (need sticky sessions or pubsub)
- Message fan-out — send message to all users in a room
  Solution: Redis pub/sub — each backend subscribes to room channel
- Horizontal scaling — use message broker (Redis/Kafka) between WS servers
- Heartbeat — send ping/pong to detect dead connections
- Reconnection — client must implement exponential backoff

### WebSocket vs SSE vs Long Polling
| | WebSocket | SSE | Long Polling |
|--|-----------|-----|-------------|
| Direction | Bidirectional | Server→Client | Server→Client |
| Protocol | Custom over TCP | HTTP | HTTP |
| Auto-reconnect | No (client does it) | Yes (built-in) | N/A |
| Browser support | Universal | Universal (IE11 no) | Universal |
| Load balancer | Needs sticky | Normal HTTP | Normal HTTP |
| **Use when** | Chat, gaming, live trading | Notifications, live feed | Simple push, compatibility |

---

## gRPC

### Protobuf Wire Format
- Binary, not human-readable
- Fields identified by number, not name (backward compatible)
- Smaller than JSON (~3-10x), faster to serialize

### 4 Streaming Modes
```go
// 1. Unary — one request, one response
rpc GetUser(GetUserRequest) returns (User);

// 2. Server streaming — one request, stream of responses
rpc WatchPortfolio(WatchRequest) returns (stream PortfolioUpdate);

// 3. Client streaming — stream of requests, one response
rpc UploadOrderBatch(stream Order) returns (UploadResult);

// 4. Bidirectional streaming — stream both ways
rpc OrderStream(stream OrderRequest) returns (stream OrderResponse);
```

### gRPC vs REST Tradeoffs
| | gRPC | REST |
|--|------|------|
| Wire format | Binary (smaller) | JSON (human-readable) |
| Performance | Faster (HTTP/2 + binary) | Slower but sufficient |
| Browser support | Limited (gRPC-web needed) | Native |
| Schema | Protobuf (strict) | OpenAPI (optional) |
| Streaming | Native 4 modes | SSE/WebSocket add-on |
| Tooling | Good, maturing | Excellent, mature |
| **Use** | Internal microservices | Public APIs, mobile |

---

## Connection Pooling (TCP Level)

### Why Needed
TCP handshake = 1-3 RTT. TLS = additional 1-2 RTT.
Establishing connection per request = catastrophic at scale.

### HTTP Keep-Alive
HTTP/1.1 default: reuse connection for multiple requests.
`Connection: close` header to disable.

### HikariCP (Your Experience)
```
maximumPoolSize = (CPU cores * 2) + number of disks  # for DB connections
minimumIdle = 10                                       # keep warm connections
connectionTimeout = 30000                              # 30s wait for connection
idleTimeout = 600000                                   # 10min idle before close
maxLifetime = 1800000                                  # 30min max connection age
```

Key insight: A pool that is too large is **worse** than too small.
More connections = more DB context switches = worse throughput.
Pool size formula is based on Little's Law: L = λW.

---

## Anycast

Single IP address, multiple physical servers in different locations.
BGP routes packets to nearest server.
Used by: Cloudflare, Google 8.8.8.8, root DNS servers.
**Benefits:** DDoS absorption (traffic distributed globally), low latency.

---

## Key Numbers to Memorize

```
Latency:
  L1 cache: 1ns
  L2 cache: 4ns
  L3 cache: 10ns
  RAM: 100ns
  SSD read (NVMe): 0.1ms
  SSD read (SATA): 1ms
  HDD seek: 10ms
  Same datacenter: 0.5ms
  Cross-region (same continent): 50ms
  Trans-continental: 150ms
  Round the world: 300ms

Bandwidth:
  1 Gbps NIC = 125 MB/s
  10 Gbps NIC = 1.25 GB/s
  SSD: ~3 GB/s sequential read
  RAM: ~50 GB/s

TCP connections:
  Per Linux server: ~65,535 ports, but limited by file descriptors
  Default max open files: 1024 (ulimit -n)
  Production: set to 1,000,000 (ulimit -n 1000000)
```
