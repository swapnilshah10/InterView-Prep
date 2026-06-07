# Company-Specific Prep: Zepto, Meesho, Groww, CRED

---

# ZEPTO
**Role:** Backend Engineer (Go preferred)
**Est. CTC:** ₹28-35 LPA
**Stack:** Go, Kafka, Redis, PostgreSQL, Kubernetes, GCP

## Interview Process (4 rounds)

### Round 1: Machine Coding (90 min — Zepto's differentiator)
Design and implement a system in 90 minutes. Examples:
- Implement an inventory management system (add items, reserve, release, check stock)
- Implement a parking lot system with pricing
- Implement a ride allocation engine (nearest driver to rider)
- Implement a shopping cart with promotions

**What they evaluate:** Clean code, proper OOP/interfaces, error handling, unit tests, extensibility.
**Go tip:** Use interfaces, keep handler/service/repository separation, write tests.

Machine coding template for inventory:
```go
type Inventory interface {
    AddStock(itemID string, qty int) error
    Reserve(itemID string, qty int) (reservationID string, err error)
    Release(reservationID string) error
    GetStock(itemID string) (int, error)
}

// Implement with in-memory store, proper locking
type InMemoryInventory struct {
    mu           sync.RWMutex
    stock        map[string]int
    reservations map[string]reservation
}

type reservation struct {
    itemID string
    qty    int
}
```

### Round 2: DSA (45 min)
2 problems: 1 Medium + 1 Hard
Heavy on: BFS/DFS on grid (delivery route problems), sliding window, two pointers
Common problems: Number of Islands, Sliding Window Maximum, Course Schedule

### Round 3: System Design (60 min)
Typical for Zepto:
1. **Design order allocation to dark stores**
   - Given user location, nearest warehouse with stock → assign order
   - Real-time inventory updates across 400+ dark stores
   - Consistency: can't oversell
   - Read: heavy (check stock before showing product)
   - Write: burst on order placement

2. **Design real-time inventory sync**
   - 10K SKUs, 400+ stores
   - Update in real-time as items are picked/restocked
   - Eventual consistency is OK for display, strong consistency for order placement

### Round 4: Bar Raiser / Engineering Manager
Behavioral + values alignment + why Zepto

## Zepto Technical Depth

### Concurrent Inventory Problem
"How do you prevent overselling when 100 users try to buy the last item?"
```
Solution 1: Optimistic locking
  SELECT stock, version FROM inventory WHERE sku_id = ?
  # Check stock > 0
  UPDATE inventory SET stock = stock - 1, version = version + 1
    WHERE sku_id = ? AND version = <read_version>
  # If 0 rows affected: retry

Solution 2: Redis with Lua (your expertise)
  EVAL "
    local stock = redis.call('GET', KEYS[1])
    if tonumber(stock) <= 0 then return 0 end
    redis.call('DECR', KEYS[1])
    return 1
  " 1 sku:12345
  # Atomic check-and-decrement
  
Solution 3: Queue-based
  Each SKU has a reservation queue
  Reserve → put in queue, process serially per SKU
  Slow but guaranteed correct
```

Your angle: "I built a distributed rate limiter using exactly this Redis+Lua atomicity pattern at JM Financial. Same principle applied to inventory."

---

# MEESHO
**Role:** SDE-2 Backend
**Est. CTC:** ₹28-38 LPA
**Stack:** Go (primary), Java, Kafka, MySQL, Redis, AWS

## Interview Process (4 rounds)

### Round 1: DSA Online Assessment
3 problems, 90 min. Harder than most — often includes Hard problems.
Meesho uses Go internally so mentioning Go solutions is a plus.

### Round 2: Technical Interview — Go/Java Depth + DSA
They WILL ask a Go concurrency problem. Common asks:
1. "Implement a thread-safe cache in Go with TTL"
2. "Write a worker pool that processes jobs with timeout"
3. "Show me a goroutine leak and fix it"

Implement thread-safe TTL cache:
```go
type TTLCache struct {
    mu    sync.RWMutex
    items map[string]cacheItem
}

type cacheItem struct {
    value     interface{}
    expiresAt time.Time
}

func (c *TTLCache) Set(key string, val interface{}, ttl time.Duration) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.items[key] = cacheItem{value: val, expiresAt: time.Now().Add(ttl)}
}

func (c *TTLCache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    item, ok := c.items[key]
    if !ok || time.Now().After(item.expiresAt) {
        return nil, false
    }
    return item.value, true
}

// Background cleanup goroutine
func (c *TTLCache) StartCleanup(ctx context.Context, interval time.Duration) {
    go func() {
        ticker := time.NewTicker(interval)
        defer ticker.Stop()
        for {
            select {
            case <-ticker.C:
                c.mu.Lock()
                for k, v := range c.items {
                    if time.Now().After(v.expiresAt) {
                        delete(c.items, k)
                    }
                }
                c.mu.Unlock()
            case <-ctx.Done():
                return
            }
        }
    }()
}
```

### Round 3: System Design
Meesho's scale: 10M+ users, 50M+ products, social commerce
Common questions:
1. **Product catalog service** — high read, low write, search integration
2. **Order management** — 100K orders/day, state machine
3. **Feed generation** — personalized social commerce feed

### Round 4: Hiring Manager
Growth mindset, ownership, impact

---

# GROWW
**Role:** Backend Engineer
**Est. CTC:** ₹25-35 LPA
**Stack:** Java, Kotlin, Kafka, Redis, PostgreSQL, AWS

## Interview Process (4-5 rounds)

### Groww Technical Focus
Groww is mutual fund + stock trading — YOUR exact domain.
They value fintech domain knowledge extremely highly.

### Key Domain Questions
1. **"Design a NAV (Net Asset Value) update system"**
   - NAV updates at end of day for all mutual funds
   - 10K+ funds, each needs NAV computed and stored
   - Users must see updated NAV immediately
   - Your BOD batch at JM Financial is EXACTLY this problem
   - Your answer: "At JM Financial I built a similar batch — 3-6M records, multithreaded processing. Here's how I'd adapt that..."

2. **"How do you ensure portfolio holdings are consistent with executed orders?"**
   - Eventual consistency via Kafka: order → Kafka → portfolio service
   - But portfolio display must be correct for user
   - Answer: optimistic read of portfolio, Kafka consumer applies order events, Redis caches current portfolio state

3. **"Design real-time P&L calculation"**
   - P&L = (current price - buy price) * quantity
   - Current price: subscribe to market data feed (WebSocket)
   - Computation: stream processing — each price tick → recompute P&L for all positions in that symbol
   - Scale: 500K users * avg 10 positions = 5M position computations per price tick

---

# CRED
**Role:** Backend Engineer
**Est. CTC:** ₹30-40 LPA (highest among Indian fintech for this level)
**Stack:** Java, Go, Kafka, PostgreSQL, Redis, GCP

## CRED Interview Style
CRED is known for bar-raising interviews. They reject a lot.
They care about: first principles thinking, systems depth, clean code, communication.

## Interview Process (5-6 rounds)

### Round 1: OA — 3 problems, challenging
### Round 2: Coding — 2 problems + discussion, 90 min
### Round 3: System Design 1
### Round 4: System Design 2 (or deep dive)
### Round 5: Engineering Leadership round
### Round 6: CTO/VP round (sometimes)

## CRED-Specific Questions
1. **"Design CRED's credit score improvement feature"**
   - Track user credit card payments
   - Compute credit score impact of on-time vs late payments
   - Alert users before due date
   - Aggregate across 200+ bank integrations

2. **"How would you implement CRED Coins (loyalty points) at scale?"**
   - Earn on payment, spend on rewards
   - 10M users, eventual consistency acceptable for display
   - Strong consistency required for redemption (can't spend same coin twice)

3. **Hard coding problems** — Regular Expression Matching (#10), N-Queens (#51), Serialize/Deserialize BT (#297)

## Why CRED Is Worth the Effort
- ₹30-40 LPA for 2 YOE is exceptional
- Strong engineering culture, public tech blog
- Complex fintech systems problems
- Good stepping stone to Staff/Principal roles
