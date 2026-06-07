# Design: Fraud Detection System

## Requirements
**Functional:** Real-time fraud scoring on transactions, rule-based + ML scoring, block/flag/allow
**Non-Functional:** Decision in < 200ms (in payment flow), 99.99% availability, false positive rate < 0.1%

## Architecture

```
Payment Request → Fraud Service → Score → Decision (ALLOW/BLOCK/REVIEW)
                      ↓
              [Rule Engine]  +  [ML Model]  →  Combined Score
                      ↑
              [Feature Store]  ←  [Feature Pipeline]  ←  Events
```

## Feature Engineering

```
Transaction features (real-time, from current request):
  - transaction amount
  - merchant category
  - currency
  - device fingerprint
  - IP geolocation

User behavioral features (pre-computed, from Feature Store):
  - avg_transaction_amount_30d
  - transaction_count_24h
  - unique_merchants_7d
  - countries_used_30d
  - failed_attempts_1h
  - velocity: transactions in last 5 min, 1 hour, 24 hours

Account features:
  - account age (days)
  - kyc_verification_level
  - previous_fraud_incidents
  - linked_device_count
```

## Feature Store
```
Pre-computed features in Redis (fast lookup, pre-aggregated):
  HSET user_features:123 avg_amount_30d 4500 txn_count_24h 3 countries_30d "IN,US"

Update mechanism:
  Transaction events → Kafka → Flink streaming job
  Flink computes rolling window aggregates → writes to Redis

On fraud check:
  Fetch features: HGETALL user_features:{user_id}  (~1ms)
  Merge with request features
  Run rule engine + ML model
  Total: < 50ms for features, < 100ms for model inference
```

## Rule Engine
```
Rules evaluated in order, first match wins (or all rules contribute to score):

RULE: immediate_block
  - amount > 100000 AND new_device AND country != user_home_country
    → BLOCK

RULE: high_risk  
  - failed_attempts_1h > 3 → score += 70
  - velocity_5min > 5 transactions → score += 60
  - amount > 3 × avg_amount_30d AND new_merchant → score += 40

RULE: low_risk
  - known_device AND usual_merchant AND amount < avg_amount → score -= 30

Rule storage: DB (allows non-technical ops to add rules without code deploy)
Rule evaluation: Drools (Java rule engine) or simple if-else chain loaded from DB
```

## ML Model
```
Input: feature vector (50-200 features)
Model: Gradient Boosted Trees (XGBoost/LightGBM) — good for tabular data
Output: probability of fraud (0.0 - 1.0)

Training:
  Label: known fraud transactions (chargebacks, confirmed fraud reports)
  Training data: last 90 days of transactions with labels
  Retrain: daily (fraud patterns shift)

Serving:
  ONNX format → ONNX Runtime (language-agnostic, fast inference < 5ms)
  Or: dedicated model serving (TensorFlow Serving, Triton)
  
Feature importance: amount, velocity, device, location, merchant category (in order)
```

## Decision Logic
```
combined_score = 0.4 × rule_score + 0.6 × ml_score  (weighted blend)

Decision:
  score < 30: ALLOW (proceed normally)
  30 <= score < 70: REVIEW (allow but flag for manual review, extra authentication)
  score >= 70: BLOCK (reject transaction, notify user, alert fraud team)

Thresholds: tunable business decision (higher threshold = more fraud slips through, fewer false positives)
```

## Velocity Checks (Redis)

```go
// Check: max 5 transactions in 5 minutes per user
func checkVelocity(userID string, windowSecs int, limit int) (bool, error) {
    key := fmt.Sprintf("velocity:%s:%d", userID, time.Now().Unix()/int64(windowSecs))
    count, err := redis.Incr(ctx, key).Result()
    redis.Expire(ctx, key, time.Duration(windowSecs)*time.Second*2)
    return count <= int64(limit), err
}

// Multiple windows:
ok1, _ := checkVelocity(userID, 300, 5)    // 5 txns in 5 min
ok2, _ := checkVelocity(userID, 3600, 20)  // 20 txns in 1 hour
ok3, _ := checkVelocity(userID, 86400, 50) // 50 txns in 1 day
```

## Device Fingerprinting
```
Collect: user_agent, screen resolution, timezone, fonts installed, canvas fingerprint, WebGL fingerprint
Hash all → device_id (stable across sessions for same device)

New device → higher risk score
Known device + new location → flag for review
Multiple accounts using same device → fraud ring detection
```

## Feedback Loop
```
After transaction:
  Outcome received (chargeback, confirmed fraud report)
  → Label transaction as fraudulent
  → Add to training dataset
  → Daily model retraining
  → Update user risk profile

Real-time feedback:
  User reports fraud → immediately add to high-risk list in Redis
  All future transactions from same device/account → BLOCK until review
```

## False Positive Management
```
False positive: legitimate transaction blocked → terrible user experience

Mitigation:
  REVIEW tier (not hard block): user passes extra authentication (OTP) → proceeds
  Allowlist: trusted users, verified merchants → bypass certain rules
  Feedback form: "Was this legitimate?" → user can flag false positive
  Auto-escalation: team reviews blocked transactions in < 2 hours

Target false positive rate: < 0.1% (1 in 1000 legitimate transactions blocked)
Fraud detection rate: > 95% (95 of 100 fraudulent transactions caught)
```
