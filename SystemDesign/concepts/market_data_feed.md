# Design: Market Data Feed Distribution
# Your domain — you consume this via Kite Connect / Dhan WebSocket.

## What Market Data Feed Is
Real-time distribution of live stock prices, order book depth, trade data from exchange to all subscribers.

## Data Types
```
L1 (Top of Book): LTP, bid, ask, volume, OHLC
L2 (Market Depth): top 5 bid/ask levels with quantities
L3 (Full Book): complete order book (rare — exchange-specific)
Trade Ticks: every executed trade { price, quantity, timestamp, buyer, seller }
```

## Scale
```
NSE instruments: ~2,000 actively traded stocks + derivatives
L1 tick rate: ~100-500 ticks/sec per instrument during market hours
Total: 2,000 × 500 = 1M ticks/sec

Subscribers: 10,000 brokers × 100,000 clients each = 1B potential endpoints
Reality: 100K concurrent WebSocket connections per broker
```

## Exchange → Broker Feed (NSE/BSE → Kite/Dhan)

### NSE Co-location (Colo) Segment
```
Broker data center co-located with NSE servers in SEBI-approved facility
Direct fiber connection: < 1ms latency

NSE broadcast protocol:
  UDP multicast to all co-located subscribers simultaneously
  ~200-300 bytes per tick, binary encoded (not JSON)
  
Why UDP multicast (not TCP):
  One packet → all subscribers receive simultaneously (no duplicate sending)
  TCP: must send to each subscriber separately (can't multicast)
  UDP loss: subscribers track sequence numbers, request retransmission for gaps
```

### Market Data Server (Broker Infrastructure)
```
NSE UDP multicast → Market Data Server (receives + normalizes)
                         ↓
                  Internal Kafka topic (one partition per instrument)
                         ↓
                 WebSocket Distribution Service
                         ↓
               Client WebSocket connections (Kite/Dhan users)
```

## Kite Connect WebSocket (Your Experience)
```python
# What you use:
kws = KiteTicker(api_key, access_token)
kws.subscribe([738561, 256265])  # RELIANCE, NIFTY 50
kws.set_mode(kws.MODE_FULL, [738561])  # L2 depth for Reliance

def on_ticks(ws, ticks):
    for tick in ticks:
        # tick = { instrument_token, last_price, volume, bid, ask, ohlc, ... }
        process(tick)

# Behind the scenes:
# Kite servers receive NSE multicast → normalize → push to your WebSocket
# Binary protocol on NSE side, JSON on Kite API side (overhead, but developer-friendly)
```

## Fan-Out Architecture at Broker Scale

```
Problem: 100K clients all subscribed to different instrument sets.
Efficiently push relevant ticks to each client.

Naive: for each tick, scan all 100K clients → O(N) per tick × 1M ticks/sec = too slow

Efficient: Inverted index
  subscription_index: { instrument_id → [client_ids subscribed to it] }
  
On tick for RELIANCE (instrument_id=738561):
  clients = subscription_index[738561]  → O(1) lookup → [client1, client2, ..., client5000]
  Push to those 5000 clients via their WebSocket connections

Subscription index maintained in memory on each WebSocket server.
Consistent hashing: each client's WebSocket connection is sticky to one server.
Server knows which clients connected to it → subscription index is local to server.
```

## WebSocket Connection Management at Scale
```
100K concurrent WebSocket connections on broker (Kite/Dhan):
  Each connection: 64KB memory buffer
  100K × 64KB = 6.4 GB RAM for buffers alone
  
Goroutines (Go) or NIO threads (Java): one goroutine per connection is fine in Go
  Go runtime: N goroutines on M OS threads (M << N)
  100K goroutines: Go handles this natively (goroutines are ~2KB each)

Load distribution:
  100K connections across 10 WebSocket servers = 10K connections each
  Client reconnects: consistent hashing by user_id → same server

Write path (push to client):
  Goroutine per connection: select tick from channel → write to WebSocket
  Backpressure: if client is slow (full TCP buffer), skip ticks (latest-wins for market data)
    Non-blocking write with timeout → drop and continue (client gets stale data, not no data)
```

## Replay / Historical Data
```
Real-time feed: for trading decisions
Historical tick data: for backtesting (your algo work!)

Storage:
  Kafka retention: last 7 days of ticks (raw, compressed)
  TimescaleDB or InfluxDB: compressed OHLCV candles (1min, 5min, 15min, 1h, 1d)
  
Dhan API / Kite API:
  GET /historical-data?symbol=NIFTY&interval=5minute&from=2024-01-01&to=2024-01-31
  → Returns OHLCV candles from TimescaleDB
  
Your backtesting code reads this → replays ticks → evaluates strategy
```

## Data Normalization
```
NSE sends binary encoded messages (proprietary format)
Broker normalizes to standard format:
  { 
    symbol: "RELIANCE",
    exchange: "NSE",
    ltp: 2850.50,
    volume: 1234567,
    bid: 2850.00,
    ask: 2851.00,
    timestamp: 1234567890123  // milliseconds
  }

SEBI mandates: timestamp must be exchange-provided (not broker-added)
  Prevents brokers from reordering timestamps for preferential treatment
```
