# Design: Chat System (WhatsApp/Slack)

## Requirements
**Functional:** 1:1 and group messaging, online presence, read receipts, message history
**Non-Functional:** 50M DAU, messages delivered < 100ms p99, 99.99% availability, messages never lost

## Capacity
```
50M DAU × 40 messages/day = 2B messages/day = 23,000 msg/sec
Storage: 2B × 100 bytes = 200GB/day → 70TB/year
Connections: 50M concurrent WebSocket connections (not all online simultaneously)
```

## Architecture

### Connection Layer
```
Client → WebSocket → Chat Server (stateful — owns connection)
         
50M connections / 65K connections per server = 770 chat servers
```

### Message Flow (1:1)
```
Alice (connected to Server A) sends message to Bob (connected to Server B):

1. Alice → WebSocket → Server A
2. Server A → Kafka (topic: messages, key: chat_id for ordering)
3. Server A → Redis: store message
4. Kafka consumer on Server B → Server B pushes to Bob via WebSocket

Why Kafka in the middle:
  Server A doesn't know Bob is on Server B.
  Kafka decouples sender from receiver.
  Message persisted before delivery → guaranteed delivery.
```

### User Routing (Which Server Has Bob's Connection?)
```
Option 1: Redis hash → user_id: server_id
  Server A: GET user:bob → "server-B:8080"
  Server A → gRPC/HTTP → Server B: "deliver this to Bob"
  Server B → WebSocket → Bob

Option 2: Each server subscribes to Redis pub/sub for its users
  Server A: PUBLISH user:bob <message>
  Server B: SUBSCRIBE user:bob → receives message → sends to Bob
```

### Offline Message Delivery
```
Bob is offline:
  1. Message stored in DB (always, before delivery attempt)
  2. Delivery fails (no WebSocket connection)
  3. On Bob's reconnect: server queries DB for unread messages
     SELECT * FROM messages WHERE recipient_id='bob' AND delivered=false ORDER BY created_at
  4. Deliver in order, mark delivered

OR: Push notification (APNs/FCM) to wake up mobile app → app reconnects → gets messages
```

### Group Messaging
```
Group with 100 members:
  Option 1: Fan-out on write — send message to each member's inbox
    1 message → 100 rows in messages table
    Pros: each member's inbox is independent, fast read
    Cons: 100× write amplification

  Option 2: Fan-out on read — store message once, resolve on read
    1 message row, pointer in each member's feed
    Pros: less storage
    Cons: slow read (join across all group messages)

Decision: fan-out on write for small groups (<500 members).
For large groups (Slack channels, broadcasts): fan-out on read with server-side pagination.
```

## Schema
```sql
CREATE TABLE messages (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chat_id       UUID NOT NULL,       -- conversation ID (1:1 or group)
    sender_id     UUID NOT NULL,
    content       TEXT,
    content_type  VARCHAR(20) DEFAULT 'text',  -- text, image, video
    sent_at       TIMESTAMPTZ DEFAULT NOW(),
    
    INDEX idx_chat_time (chat_id, sent_at DESC)  -- paginate messages by chat
);

CREATE TABLE message_status (
    message_id    UUID,
    user_id       UUID,
    delivered_at  TIMESTAMPTZ,
    read_at       TIMESTAMPTZ,
    PRIMARY KEY (message_id, user_id)
);
```

## Online Presence
```
On connect: Redis SET user:online:{user_id} 1 EX 30
Heartbeat every 20s: EXPIRE user:online:{user_id} 30
On disconnect: Redis DEL (or wait for expiry)

Query presence: GET user:online:{user_id}
Null → offline, "1" → online within last 30s

Scale: Redis cluster. Avoid broadcasting presence to all friends on every connect
(N friends × connect/disconnect events = O(N²) fan-out).
Instead: pull presence when opening a conversation.
```

## Read Receipts
```
On message displayed: client sends ACK
  { message_id: "abc", user_id: "bob", event: "read", timestamp: T }
  → Kafka → status service → UPDATE message_status SET read_at=T

Sender queries: GET /messages/{message_id}/receipts
Or push: status change event → Server A → Alice's WebSocket → "Bob read your message"
```

## Scale
```
WebSocket connection management:
  Session layer: Redis stores user→server mapping (or use consistent hashing)
  Server discovery: service registry (Consul) with server IDs
  
Message storage:
  Cassandra: partition by chat_id, cluster by message_id (time-based UUID)
  SELECT * FROM messages WHERE chat_id=X ORDER BY message_id DESC LIMIT 20
  
Connection scale: 50K connections per server, 1000 servers for 50M users.
```
