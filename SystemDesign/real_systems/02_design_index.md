# Real Systems Design Index
*Work through in order. Timed 45 min per design. No notes during practice.*

## Tier 1 — Know Cold (Practice Week 8-9)

| # | System | Key Concepts | File |
|---|--------|-------------|------|
| 1 | URL Shortener | Base62, consistent hashing, CDN | 01_url_shortener.md |
| 2 | Rate Limiter | 5 algorithms, Redis+Lua, distributed | concepts/rate_limiter_design.md |
| 3 | Chat System | WebSocket, fan-out, offline queue | 03_chat_system.md |
| 4 | Notification System | Kafka fan-out, push/SMS/email, preferences | 04_notification_system.md |
| 5 | Feed System | Push vs pull vs hybrid fan-out, celebrity problem | 05_feed_system.md |
| 6 | Payment Gateway | Idempotency, exactly-once, webhooks | concepts/fintech_payment_gateway.md |
| 7 | Key-Value Store | Consistent hashing, replication, conflict | 07_key_value_store.md |
| 8 | Search Autocomplete | Trie vs inverted index, top-K, ranking | 08_search_autocomplete.md |
| 9 | Web Crawler | BFS, dedup, politeness, URL frontier | 09_web_crawler.md |
| 10 | Video Streaming | CDN, adaptive bitrate, encoding pipeline | 10_video_streaming.md |

## Tier 2 — Know Well (Practice Week 10)

| # | System | Key Concepts | File |
|---|--------|-------------|------|
| 11 | Distributed Cache | Eviction, consistency, cluster | 11_distributed_cache.md |
| 12 | Ride Sharing | Geo-hashing, matching, surge | 12_ride_sharing.md |
| 13 | Hotel Booking | Concurrency, double-booking | 13_hotel_booking.md |
| 14 | Stock Exchange | Order book, matching engine | concepts/order_book_design.md |
| 15 | Fraud Detection | Rule engine, ML, feature store | concepts/fraud_detection.md |
| 16 | Ledger System | Double-entry, immutable, reconciliation | concepts/ledger_system_design.md |
| 17 | Message Queue | Kafka internals from scratch | 17_message_queue.md |
| 18 | Cloud Storage | Chunking, dedup, sync conflicts | 18_cloud_storage.md |
| 19 | Social Network | Graph, friends of friends, privacy | 19_social_network.md |
| 20 | Metrics Platform | Time-series, scrape, alert | 20_metrics_platform.md |

## How to Practice Each

**Timer: 45 minutes. Strict.**

**First 5 min:** Functional + Non-functional requirements. Clarify. Estimate scale.
**Next 5 min:** Capacity estimation. Numbers on paper.
**Next 10 min:** High-level architecture. Boxes and arrows.
**Next 20 min:** Deep dive. Pick hardest sub-problem. Go deep.
**Last 5 min:** Bottlenecks. Tradeoffs. "If I had more time..."

**After each session:** Fill in `mock_sessions/YYYYMMDD_<system>.md` with your design.

**Self-grade:**
- 5/5: Full design, all tradeoffs articulated, anticipated follow-up questions
- 4/5: Solid design, missed 1-2 edge cases
- 3/5: Core design correct, shallow on details
- 2/5: Missing key component or major flaw
- 1/5: Fundamental misunderstanding

**Target:** 5/5 on all Tier 1 systems before applying to Razorpay/CRED/Groww.

## Design Patterns That Appear Everywhere

Learn these once, apply everywhere:

| Pattern | Systems That Use It |
|---------|---------------------|
| Idempotency key | Payments, notifications, any write API |
| Outbox + CDC | Payments, order management, any dual-write |
| Fan-out on write | Social feeds, notifications |
| Fan-out on read | Celebrity accounts, sparse graphs |
| Consistent hashing | URL shortener, cache, message queue |
| Rate limiter (Redis+Lua) | API gateway, payments, login |
| Circuit breaker | Any service-to-service call |
| Saga (choreography) | Order flow, payment flow |
| CQRS | Trading platform, social feed |
| Event sourcing | Ledger, audit log, order book |
| Bloom filter | Web crawler (URL dedup), Cassandra reads |
| Geohashing | Ride sharing, food delivery, maps |
| Sliding window | Rate limiting, metrics, anomaly detection |
| Snapshot + replay | Event sourcing, Kafka consumer restart |
