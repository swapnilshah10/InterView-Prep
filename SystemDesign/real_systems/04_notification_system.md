# Design: Notification System

## Requirements
**Functional:** Push (mobile), Email, SMS delivery. User preferences (opt-out per type). Scheduling. Templates.
**Non-Functional:** 10M notifications/day. Delivery within 30s of trigger. At-least-once. No spam (dedup).

## Architecture

```
[Event Sources] → Kafka → Notification Service → [Channel Adapters]
                                ↓                      ↓         ↓        ↓
                          Preference DB           Push (FCM)  Email  SMS (Twilio)
                                ↓
                          Delivery Status DB
```

## Trigger → Delivery Flow

```
1. PaymentService publishes: { event: "PAYMENT_SUCCESS", user_id: "123", amount: 5000, ... }
2. Notification Service consumes from Kafka
3. Lookup user preferences: does user 123 want payment success notifications? via what channels?
4. Lookup user device tokens: [FCM token, APNs token]
5. Render template: "Your payment of ₹5,000 to Amazon was successful"
6. Fan-out to enabled channels in parallel:
   - Push: FCM API call
   - Email: SendGrid API call
   - SMS: Twilio API call
7. Store delivery status per channel
8. Retry failed deliveries (exponential backoff, max 3 attempts)
9. Dead letter queue after max retries
```

## User Preferences
```sql
CREATE TABLE notification_preferences (
    user_id         UUID,
    event_type      VARCHAR(100),   -- PAYMENT_SUCCESS, ORDER_SHIPPED, PROMO_OFFER
    channel         VARCHAR(20),    -- PUSH, EMAIL, SMS
    enabled         BOOLEAN DEFAULT TRUE,
    updated_at      TIMESTAMPTZ,
    PRIMARY KEY (user_id, event_type, channel)
);
```

## Template Engine
```
Templates stored in DB with variable substitution:
  Subject: "Payment of ₹{{ amount }} successful"
  Body:    "Hi {{ user.first_name }}, your payment of ₹{{ amount }} to {{ merchant }} at {{ time }} was successful."

Template rendering: Mustache/Handlebars (logic-less, safe for user-controlled templates)
Localization: template per (event_type, language, channel)
```

## Deduplication (No Spam)
```
Problem: same event processed twice → user gets notification twice.

Solution 1: Idempotency key
  dedup_key = hash(event_type + user_id + event_id)
  Redis SET NX dedup:{key} 1 EX 3600
  If SET returns 0: already sent, skip

Solution 2: DB unique constraint
  INSERT INTO notification_log (dedup_key, ...) ON CONFLICT (dedup_key) DO NOTHING
  Check rows affected = 0 → skip delivery
```

## Channel Adapters

### Push Notifications
```
FCM (Android) / APNs (iOS):
  - Max payload: 4KB
  - Token management: tokens expire/change (on app reinstall, token changes)
  - Stale token handling: FCM returns UNREGISTERED → delete token from DB
  - Silent push: wake app in background without showing notification
  - Priority: HIGH (wake device from doze), NORMAL (next time device wakes)

FCM batch send: up to 500 tokens per request (fan-out for group notifications)
```

### Email
```
SendGrid / AWS SES:
  - Rate limits: SES: 14 msg/sec by default (request increase)
  - Bounce handling: hard bounce (permanent) → blacklist address, soft bounce → retry
  - Unsubscribe: honor List-Unsubscribe header, maintain suppression list
  - SPF/DKIM/DMARC: required for delivery (not landing in spam)
  - HTML + text multipart: always send both
```

### SMS
```
Twilio / Exotel (India):
  - Cost: ~₹0.30-0.50 per SMS in India
  - Rate limits: 1 msg/sec per number (use multiple numbers for high volume)
  - Long SMS: split at 160 chars (GSM) or 70 chars (Unicode)
  - DND: respect TRAI DND registry (mandatory in India)
  - Transactional vs promotional: different DLT registered templates required
```

## Scheduling
```
Scheduled notifications (e.g., "remind user 24h before subscription expires"):

1. Event fires: { event: "SUBSCRIPTION_EXPIRY_REMINDER", user_id: "123", send_at: T+24h }
2. Notification service: store in scheduled_notifications table
3. Scheduler job (every minute): SELECT * FROM scheduled_notifications WHERE send_at <= NOW()
4. Process and deliver
5. Mark as sent

Or: use Kafka with delay (not native, requires delay service or KStream with timer).
Better: Redis sorted set, ZADD notifications {send_at_epoch} {notification_id}
Worker: ZRANGEBYSCORE notifications 0 {now} COUNT 100 → process → ZREM
```

## Rate Limiting (Per User, Per Day)
```
Prevent notification fatigue:
  Max 3 push notifications per user per hour
  Max 1 promotional SMS per user per day
  Max 10 emails per user per day (transactional unlimited)

Implementation: Redis counter with TTL
  INCR user:push:limit:{user_id}:{hour}
  EXPIRE user:push:limit:{user_id}:{hour} 3600
  If count > 3: drop notification (or queue for next window)
```

## Delivery Status Tracking
```sql
CREATE TABLE notification_log (
    id              UUID PRIMARY KEY,
    dedup_key       VARCHAR(255) UNIQUE,
    user_id         UUID,
    event_type      VARCHAR(100),
    channel         VARCHAR(20),
    status          VARCHAR(20),    -- PENDING, SENT, DELIVERED, FAILED, BOUNCED
    provider_msg_id VARCHAR(255),   -- FCM/SendGrid message ID for tracking
    sent_at         TIMESTAMPTZ,
    delivered_at    TIMESTAMPTZ,
    failed_reason   TEXT,
    attempt_count   INT DEFAULT 0
);
```
