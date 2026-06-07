# Design: Ride Sharing (Uber/Ola)

## Requirements
**Functional:** Request ride, match driver, real-time tracking, pricing
**Non-Functional:** 25M rides/day, driver location updated every 5s, match in < 30s, 99.99% availability

## Core Components

### 1. Location Service (High Write Volume)
```
25M drivers × location update every 5s = 5M updates/sec

Storage options:
  Option A: Redis GEOADD (geospatial index)
    GEOADD driver_locations {lng} {lat} {driver_id}
    GEORADIUS driver_locations {lat} {lng} 5 km ASC COUNT 10
    Fast: O(N+log M) where N=results, M=elements in radius
    Problem: single Redis instance for 5M writes/sec needs cluster

  Option B: Cassandra (driver_id as partition key)
    Writes distributed across cluster. Query: inefficient for geo.
    Need: manual geohash bucketing.

  Recommended: Redis Cluster (geospatial) + Cassandra (history)
    Write: GEOADD → Redis
    History: async flush to Cassandra (for trip replay, analytics)
```

### 2. Geohashing
```
Convert (lat, lng) to a string: "dqcjpxe" (7 chars ≈ 150m×150m cell)

Properties:
  Nearby locations share common prefix: "dqcj..." = same area
  8 neighbors: query cell + 8 adjacent cells = full search area

Flow:
  Driver at (28.6139, 77.2090) → geohash "ttnfv"
  Rider requests ride at (28.6150, 77.2095) → geohash "ttnfv"
  Matching: query all drivers where geohash starts with "ttnf" (5-char prefix = ~5km cell)
  
Redis sorted set per geohash prefix:
  ZADD drivers:ttnf {timestamp} {driver_id}  → drivers in this cell
  On move to new cell: ZREM old, ZADD new
```

### 3. Driver Matching Algorithm
```
Request comes in for (lat, lng):
  1. Find available drivers within 5km radius
     GEORADIUS driver_locations {lat} {lng} 5 km ASC COUNT 50
  2. Filter: available drivers (status=AVAILABLE, not on trip)
  3. Score each driver:
     score = distance_weight × distance + eta_weight × eta + rating_weight × driver_rating
  4. Send offer to top-3 drivers simultaneously (first to accept gets the ride)
  5. On accept: status = MATCHED, notify rider with ETA
  6. On decline or timeout (15s): try next drivers

Why offer to multiple simultaneously: reduces match time (parallel offers)
```

### 4. ETA Calculation
```
Simple: distance / avg_speed (inaccurate)
Better: road graph with real-time traffic

Dijkstra on road graph: too slow for real-time (millions of nodes)
A* with heuristic: faster, precomputed landmarks

Practical: OSRM (Open Source Routing Machine) or Google Maps Platform
  Query: POST /route {origin, destination} → route, ETA, distance
  Cache: frequently requested routes
  
Traffic data: aggregate from driver location updates → speed per road segment
  Driver moving fast → road clear, driver moving slow → traffic
```

### 5. Dynamic Pricing (Surge Pricing)
```
surge_multiplier = f(supply, demand, time, location)

Simple: surplus_multiplier = demand / supply ratio (capped at 3x)
  If 100 riders requesting, 20 drivers available → multiplier = 5x (capped at 3x)

Per geohash cell:
  demand = new ride requests in last 5 min in cell
  supply = available drivers in cell
  
Redis counters per cell:
  INCR demand:ttnf  (on each request)
  EXPIRE demand:ttnf 300
  GET available_drivers:ttnf

Update multiplier every 30 seconds. Cache for 1 minute.
```

### 6. Real-Time Trip Tracking
```
During trip:
  Driver sends location every 5s → Location Service → Kafka
  Map service consumes → pushes to rider via WebSocket or SSE

Rider app: SSE (server-sent events) for driver location
  GET /api/trips/{trip_id}/tracking (SSE stream)
  Server pushes: { lat: 28.61, lng: 77.20, heading: 45, speed: 30 }

Driver → Location Service (5s interval)
Location Service → Kafka (topic: driver_locations)
Trip Tracker (consumes Kafka, knows active trips) → SSE push to rider
```

## Schema
```sql
trips:
  id, rider_id, driver_id, status, origin_lat, origin_lng,
  dest_lat, dest_lng, pickup_time, dropoff_time, fare, surge_multiplier

driver_locations (Cassandra, high write):
  driver_id, lat, lng, heading, speed, timestamp
  PARTITION BY driver_id, CLUSTER BY timestamp DESC

trip_waypoints (Cassandra, for route replay):
  trip_id, lat, lng, timestamp
  PARTITION BY trip_id, CLUSTER BY timestamp
```
