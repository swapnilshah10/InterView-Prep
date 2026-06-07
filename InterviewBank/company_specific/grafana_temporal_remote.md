# Remote USD Roles — Grafana Labs / Temporal / Cloudflare

---

## Grafana Labs

### Why You're a Strong Fit
- You USE their stack daily: Grafana, Prometheus, Loki, Alertmanager
- You can speak from production experience, not just book knowledge
- They value Go engineers heavily (Grafana is Go-first)

### Interview Process (4-5 rounds, fully remote)
1. Take-home coding challenge (Go, 3-4 hours)
2. Technical review of take-home
3. System design
4. Team fit / culture round
5. Engineering manager round

### Take-Home Coding Challenge (Typical)
```
Common: Build a metrics aggregation service in Go
- Accept time-series data via HTTP API
- Store in-memory with configurable retention
- Query: get average/p99 over time range
- Tests required

What they look for:
- Clean, idiomatic Go (not Java-style)
- Proper error handling (wrap errors, don't ignore)
- Context propagation
- Meaningful tests (not just happy path)
- README explaining design decisions
- Goroutine safety if concurrent
```

### System Design Questions
- Design a distributed metrics collection system (their product!)
- Design Loki's log ingestion pipeline
- Design an alerting system with dedup and routing
- How would you implement Prometheus remote_write at 1M samples/sec?

### Technical Depth Questions
- Grafana's TSDB internals — how does Prometheus store data on disk?
- LogQL vs PromQL — what makes a good query language for each data type?
- How do you handle high cardinality metrics?
- Explain Loki's chunk-based storage model
- How does Prometheus scraping work? What happens if target is slow?

### Your Unique Talking Points
```
"I've been running the full Grafana stack in production — Grafana, 
Prometheus with Node Exporter, Loki with Promtail — both at JM Financial 
and on my personal homelab behind Cloudflare Tunnel.

In production, I've used it to diagnose outages — correlating Prometheus 
metrics spike with Loki log entries to find the root cause of a 
degradation within minutes."

This is GOLD for Grafana Labs — you're a power user interviewing to build the product.
```

---

## Temporal.io

### Company Context
- Open-source workflow orchestration (like AWS Step Functions but developer-friendly)
- Go-based, heavy distributed systems
- ~300 engineers, Series B company ($1.5B valuation)

### Why You Fit
- Distributed systems experience
- Kafka/event-driven architecture background (Temporal replaces some of this complexity)
- Go experience

### Interview Process (5 rounds)
1. Phone screen: background and motivation
2. Coding challenge: Go, algorithms
3. System design
4. Temporal-specific technical deep dive
5. Culture and values

### Technical Topics to Study
```
Temporal concepts (study their docs before interview):
- Workflow = durable function (survives restarts, replays from history)
- Activity = individual units of work (can fail/retry independently)
- Temporal Server = manages workflow state
- Worker = runs workflow and activity code

Why Temporal vs Kafka/Saga:
- Saga with Kafka: compensating transactions, lots of boilerplate, hard to debug
- Temporal: workflow code looks synchronous, durability is automatic, history is built-in
- Temporal tradeoff: vendor dependency, learning curve
```

### System Design Questions
- Design a payment workflow with retries and compensation (Temporal use case)
- Design a data pipeline orchestrator
- How would you implement distributed sagas without a workflow engine?

---

## Cloudflare

### Company Context
- Global CDN, DDoS protection, Workers (edge compute), Zero Trust
- Your homelab uses Cloudflare Tunnel! Mention this.
- Very Go-heavy engineering team

### Interview Process (4-5 rounds)
1. Technical phone screen: Go/distributed systems discussion
2. Coding round: Go, systems-level thinking
3. System design
4. Infrastructure / networking deep dive
5. Team fit

### Your Talking Points
```
"I run my home server behind Cloudflare Tunnel — it's how I learned 
QUIC's benefits for mobile clients behind CGNAT. I've also used 
Cloudflare Workers for [mention if you've used it] and Cloudflare 
DNS for my homelab's SSL termination."

Show genuine product experience. Cloudflare values engineers who use the product.
```

### Technical Areas to Study
```
Networking depth (Cloudflare cares a lot):
- QUIC vs TCP: when QUIC wins (mobile, high packet loss networks)
- HTTP/2 multiplexing: how does it work, what problem does it solve
- TLS 1.3: handshake reduction, 0-RTT
- BGP anycast: how Cloudflare routes packets to nearest PoP
- CDN internals: cache-control, surrogate keys, purging strategies

Cloudflare Workers:
- V8 isolates (not containers): startup time, memory limits
- KV storage: eventual consistency, limits
- Durable Objects: single-threaded, consistent, for stateful edge compute

DDoS mitigation:
- Rate limiting at edge vs origin
- Challenge pages (CAPTCHA, JS challenge)
- IP reputation, fingerprinting
- L3/L4 volumetric attacks vs L7 application attacks
```

---

## General Remote Interview Tips

### Video Interview Setup
- Stable internet (wired ethernet > WiFi)
- Good lighting (face well lit, not backlit)
- Quiet environment, no interruptions
- Second monitor for coding while sharing screen
- Use excalidraw.com for system design (share screen)

### Time Zone Management
- Grafana/Temporal/Cloudflare: likely IST-friendly slots (morning for them, evening for you)
- Confirm timezone before scheduling
- Don't schedule back-to-back; you need decompression time

### Demonstrating Global Work Readiness
```
- Communication: proactively over-communicate in async (Slack, email)
- Documentation: mention you write design docs at JM Financial
- Time zone: "I'm comfortable working during IST hours with some overlap to US time"
- English fluency: clear, structured communication in interviews
```

### Compensation (USD Roles)
```
Grafana Labs: $110-140K USD (Singapore entity for India residents: SGD equivalent)
Temporal:     $120-150K USD
Cloudflare:   $100-130K USD

Tax implications:
- Income from foreign company = taxable in India as foreign income
- File under "Income from other sources" or "Business income"
- TDS may not be deducted — self-pay advance tax
- Consider: currency risk, foreign account reporting (FEMA)

Net purchasing power at ₹85/$: 
  $120K = ~₹1.02 Cr/year = ~₹8.5L/month gross
  After tax (~30%): ~₹5.9L/month
  Vs ₹35L Indian CTC: ~₹2.9L/month
  Remote USD ≈ 2× Indian unicorn compensation
```
