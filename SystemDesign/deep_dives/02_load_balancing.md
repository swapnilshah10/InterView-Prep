# Load Balancing Deep Dive

## L4 vs L7 Load Balancing

### L4 (Transport Layer)
- Operates on TCP/UDP — sees IP + port, not HTTP content
- Routes based on: source IP, destination IP, port
- Cannot see: HTTP headers, cookies, URL path, request body
- **Faster:** no TLS termination, no HTTP parsing overhead
- **Examples:** AWS NLB, HAProxy (TCP mode), LVS (Linux Virtual Server)
- **Use when:** Raw TCP throughput matters, non-HTTP protocols (gRPC, WebSocket, database proxies)

### L7 (Application Layer)
- Operates on HTTP — sees headers, cookies, URL path, request body
- Routes based on: Host header, path, cookie value, query param, request method
- **Enables:** path-based routing, A/B testing, auth at gateway, sticky sessions by cookie
- **Examples:** AWS ALB, Nginx, Traefik, Kong, Envoy
- **Use when:** HTTP routing, microservices API gateway, content-based routing

### Decision Rule
Single service, high throughput, raw TCP → L4 NLB
Microservices, API gateway, path routing, auth → L7 ALB/Nginx

---

## Load Balancing Algorithms

### Round Robin
```
Requests: 1→Server1, 2→Server2, 3→Server3, 4→Server1, ...
Simple. No state needed.
Problem: ignores server capacity and current load.
```

### Weighted Round Robin
```
Server1 weight=3, Server2 weight=1
Pattern: S1, S1, S1, S2, S1, S1, S1, S2...
Use when: servers have different capacities (CPU/RAM).
```

### Least Connections
```
Route to server with fewest active connections.
Better than round robin when requests have variable duration.
Problem: requires LB to track connection counts (state).
```

### Weighted Least Connections
```
score = active_connections / weight
Route to server with lowest score.
Best for heterogeneous server fleets.
```

### IP Hash (Source IP Affinity)
```
server = hash(client_ip) % num_servers
Same client always hits same server.
Problem: redistributes poorly when server count changes.
Problem: CDN/NAT means many users share same IP → hotspot.
Better alternative: cookie-based sticky sessions.
```

### Random with Two Choices (Power of Two)
```
Pick 2 servers randomly, route to the one with fewer connections.
Approximates least-connections without full coordination.
Used by: Nginx (upstream zone), Envoy (P2C).
Performs nearly as well as least-connections at scale.
```

### Least Response Time
```
Track rolling average response time per server.
Route to server with lowest (connections × response_time).
Best for latency-sensitive workloads.
Requires LB to measure response times.
```

---

## Consistent Hashing

### Problem with Simple Hash
```
server = hash(key) % N
If N changes (add/remove server): almost all keys reroute → cache misses everywhere
```

### Consistent Hash Ring
```
Hash space: 0 to 2^32 (ring)
Place servers on ring by hashing server ID
Place key on ring by hashing key
Key → nearest server clockwise

Adding server: only keys between new server and its predecessor move (K/N keys)
Removing server: only keys from removed server move to successor (K/N keys)
```

### Virtual Nodes (Vnodes)
```
Problem: with few servers, distribution is uneven (servers land on ring unevenly)
Solution: each physical server = multiple virtual nodes (100-200 vnodes)
Physical server A → vnodes A1, A2, A3, ... A150 spread around ring
Result: much more even distribution
```

### Where It's Used
- Redis Cluster: 16384 hash slots, servers own ranges of slots
- Cassandra: token ring (consistent hashing variant)
- Distributed caches: which cache node holds a key
- CDN: which edge node serves a request (with geo-weighting)

---

## Session Affinity (Sticky Sessions)

### Why Needed
Stateful applications: session data stored in server memory.
Without stickiness: user's second request hits different server → session not found → logged out.

### Methods
**Cookie-based (best):**
```
LB sets cookie: SERVERID=srv-3; HttpOnly; Secure
Subsequent requests include cookie → LB routes to srv-3
If srv-3 is down: LB picks new server (session lost or Redis fallback)
```

**IP-based:**
```
hash(source_ip) → server
Problem: NAT, mobile IP changes, load imbalance
```

**URL rewrite:**
```
/session/srv3/path/to/resource
Adds server ID in URL path. Ugly but works for stateless LBs.
```

### Better Alternative: Externalize State
Move session to Redis → any server can serve any request → no stickiness needed.
This is always preferred for new systems. Sticky sessions = legacy or unavoidable constraint.

---

## Health Checks

### Passive Health Checks
LB observes responses. Too many 5xx or timeouts → mark unhealthy.
Pro: no extra requests. Con: real user traffic triggers detection (some requests fail).

### Active Health Checks
LB probes servers at interval: GET /health → 200 OK or TCP connect.
Pro: detect failures before user traffic is affected. Con: extra load, need /health endpoint.

### Health Check Endpoint Best Practice
```go
// /health should check dependencies, not just "I'm alive"
func healthHandler(w http.ResponseWriter, r *http.Request) {
    // Check DB connection
    if err := db.PingContext(r.Context()); err != nil {
        http.Error(w, "db unavailable", 503)
        return
    }
    // Check Redis
    if err := redisClient.Ping(r.Context()).Err(); err != nil {
        http.Error(w, "redis unavailable", 503)
        return
    }
    w.WriteHeader(200)
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
```

### Kubernetes Probes (Know All 3)
```yaml
livenessProbe:    # is the container alive? fail → restart
  httpGet:
    path: /health/live
    port: 8080
  initialDelaySeconds: 15
  periodSeconds: 10
  failureThreshold: 3

readinessProbe:   # is the container ready to serve? fail → remove from LB rotation
  httpGet:
    path: /health/ready
    port: 8080
  periodSeconds: 5
  failureThreshold: 2

startupProbe:     # for slow-starting containers, disables liveness until startup OK
  httpGet:
    path: /health/live
    port: 8080
  failureThreshold: 30    # 30 * periodSeconds = 5min to start
  periodSeconds: 10
```

---

## Global Load Balancing

### GeoDNS
Different DNS A records returned based on client's geographic location.
Route53 Geolocation routing: clients in India → Mumbai endpoint.
Problem: DNS caching means failover isn't instant (TTL must expire).

### Latency-Based Routing (Route53)
Route to endpoint with lowest measured latency from client's region.
Not based on geographic proximity — based on actual measured network latency.

### Anycast
Single IP, multiple physical servers globally.
BGP routing sends packet to nearest (fewest hops) server.
Used by: Cloudflare (1.1.1.1), Google (8.8.8.8), root DNS servers.
Your homelab: Cloudflare Tunnel uses anycast edge network.

### Failover Routing
Primary endpoint → health check fails → Route53 switches to secondary.
TTL must be low (30-60s) for fast failover. Trade-off: more DNS queries.

---

## Load Balancer High Availability

### Problem
LB itself is SPOF. If LB goes down, everything goes down.

### Solutions

**Active-Passive LB pair:**
```
VIP (Virtual IP): 10.0.0.1
LB1 (Active): holds VIP, serves traffic
LB2 (Passive): monitors LB1 via heartbeat
If LB1 fails: LB2 sends Gratuitous ARP to claim VIP
Failover: ~1-3 seconds
Tools: Keepalived (VRRP), Pacemaker
```

**Active-Active LB pair:**
```
Both LBs serve traffic behind a higher-level LB (hardware or DNS round-robin)
Or: BGP ECMP (Equal-Cost Multi-Path) — packets hash-distributed across both LBs
More complex, higher throughput
```

**Cloud managed LBs:**
AWS ALB/NLB: AWS manages HA internally. You don't worry about this.
Your job: design the application tier to be stateless, not the LB tier.

---

## Nginx as Load Balancer

```nginx
upstream backend {
    least_conn;                        # algorithm: least connections
    server app1.internal:8080 weight=3;
    server app2.internal:8080 weight=1;
    server app3.internal:8080 backup; # only used when others fail
    
    keepalive 32;                      # keep 32 idle connections to upstreams
}

server {
    listen 80;
    
    location /api/ {
        proxy_pass http://backend;
        proxy_http_version 1.1;
        proxy_set_header Connection "";           # enable keepalive to upstream
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_connect_timeout 5s;
        proxy_read_timeout 60s;
        proxy_send_timeout 60s;
        
        # Health check (nginx plus feature; use with open source via upstream_check_module)
    }
}
```
