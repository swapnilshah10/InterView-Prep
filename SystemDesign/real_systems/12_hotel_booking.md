# Design: Hotel Booking (Booking.com/MakeMyTrip)

## Requirements
**Functional:** Search hotels, check availability, book room, cancel booking
**Non-Functional:** 10M searches/day, 1M bookings/day, no double-booking, search < 500ms

## The Core Problem: Double-Booking Prevention

Two users booking same room at same time → must never succeed. This is the hardest part.

## Inventory Model
```sql
-- Availability per room type per date (pre-computed)
CREATE TABLE room_availability (
    hotel_id        BIGINT,
    room_type_id    BIGINT,
    date            DATE,
    total_rooms     INT,
    booked_rooms    INT,
    available_rooms INT GENERATED ALWAYS AS (total_rooms - booked_rooms),
    price           DECIMAL(10, 2),
    PRIMARY KEY (hotel_id, room_type_id, date)
);

-- Reservations
CREATE TABLE reservations (
    id              UUID PRIMARY KEY,
    user_id         BIGINT,
    hotel_id        BIGINT,
    room_type_id    BIGINT,
    check_in        DATE,
    check_out       DATE,
    status          VARCHAR(20),   -- PENDING, CONFIRMED, CANCELLED
    idempotency_key VARCHAR(255) UNIQUE,
    created_at      TIMESTAMPTZ,
    expires_at      TIMESTAMPTZ    -- pending reservation expires in 15 min
);
```

## Double-Booking Prevention: Optimistic Locking
```sql
-- Check and decrement atomically (single DB transaction)
BEGIN;

-- Lock the availability rows for the stay period
SELECT available_rooms FROM room_availability
WHERE hotel_id=:hotel_id AND room_type_id=:room_type AND date BETWEEN :check_in AND :check_out - 1
FOR UPDATE;  -- row-level lock

-- Check all dates have availability
-- If any date has available_rooms = 0: ROLLBACK and return "room not available"

-- Decrement availability for each date in stay
UPDATE room_availability
SET booked_rooms = booked_rooms + 1
WHERE hotel_id=:hotel_id AND room_type_id=:room_type
AND date BETWEEN :check_in AND :check_out - 1;

-- Create reservation
INSERT INTO reservations (id, user_id, ...) VALUES (...);

COMMIT;
```

**Why SELECT FOR UPDATE works:**
- Row-level lock prevents concurrent updates to same row
- Two concurrent bookings of same room: one gets lock, other waits
- When first commits: second's SELECT FOR UPDATE sees new value (available=0) → returns failure
- No double booking possible

## Alternative: Pessimistic Locking with Redis
```
For high-concurrency scenarios (hotel with 1 room, Diwali weekend):

SETNX lock:room:{hotel_id}:{room_type}:{date} {unique_token} PX 10000
  → success: you have the lock, proceed with DB update
  → failure: another user booking, retry or return "booking in progress"

EVAL lua:
  if redis.call("GET", KEYS[1]) == ARGV[1] then
    redis.call("DEL", KEYS[1])  -- release lock
    return 1
  else
    return 0  -- lock not yours
  end
```

## Search Architecture
```
Availability search:
  10M searches/day = 116 RPS average, 1,160 RPS peak
  
  Cache layer (Redis): 
    Key: avail:{hotel_id}:{room_type}:{check_in}:{check_out}
    Value: { available: true, price: 4500, remaining: 3 }
    TTL: 60 seconds (acceptable staleness for search results)
    
  Cache hit: return immediately (< 5ms)
  Cache miss: query DB → cache → return (< 50ms)

Hotel search (by location, amenities, price):
  Elasticsearch:
    Index: hotels with geo_point, amenities[], star_rating, price_range
    Query: geo_distance filter + filters → aggregate availability
    
  Two-phase search:
    Phase 1: Elasticsearch → hotel IDs matching search criteria
    Phase 2: Redis → check availability for those hotel IDs
    Merge: hotels with availability for requested dates
```

## Pending Reservation Pattern
```
Problem: user finds available room, takes 5 minutes to fill payment details.
During those 5 minutes: room appears unavailable to others (held).
If user abandons: room never freed.

Solution: 2-phase booking

Phase 1: HOLD (15 minute reservation)
  Create pending reservation: expires_at = NOW() + 15 min
  Decrement available_rooms (room is now "held")
  Return: { reservation_id, expires_at, payment_url }

Phase 2: CONFIRM (on payment success)
  Payment completes → status = CONFIRMED

Expiry cleanup:
  Background job every minute: SELECT id FROM reservations WHERE status='PENDING' AND expires_at < NOW()
  For each expired: increment available_rooms back, mark reservation EXPIRED
  OR: Kafka scheduled message at expires_at → cleanup consumer
```

## Cancellation and Refunds
```
Hotel cancellation policies:
  Free cancellation until 24h before check-in
  50% refund 24h-48h before
  No refund within 24h

On cancellation:
  1. Validate cancellation policy (calculate refund amount)
  2. Update reservation: status=CANCELLED
  3. Increment room_availability.booked_rooms - 1 (restore availability)
  4. Initiate refund via Payment Service (partial or full)
  5. Send cancellation confirmation email

Refund idempotency: refund_idempotency_key = reservation_id + "CANCEL"
```
