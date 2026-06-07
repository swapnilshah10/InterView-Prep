# Week 06 Checklist — Spring Boot Deep + Kafka Design + Go Kafka Consumer
**Dates:** 2026-07-13 to 2026-07-19
**Theme:** Kafka is on your resume and every fintech company uses it. Go deep.

---

## Weekly Goals
- [ ] Spring Boot: Security, actuator, custom auto-configuration, circuit breaker
- [ ] Kafka: internals — partitions, consumer groups, offsets, exactly-once semantics
- [ ] System Design: Design a Kafka-based notification system (like your JM Financial order confirmation flow)
- [ ] Go: Build a real Kafka consumer in Go using confluent-kafka-go or sarama
- [ ] Cloud: Kubernetes fundamentals — pods, deployments, services, ingress
- [ ] Submit 5 applications

---

## Kafka Deep Dive (Your Resume Talks About This — Know it Cold)

### Kafka Internals Interviewers Ask About
```
Topic: logical stream of messages
Partition: ordered, immutable log. Parallelism unit.
Offset: position of a message in a partition
Consumer Group: multiple consumers sharing partition load

Ordering guarantee: within a partition only
  → Use same partition key for related events (e.g., orderID)
  → Your order-confirmation events should use orderID as key

Replication: each partition has leader + replicas
  → acks=all → wait for all ISR to confirm (strong durability)
  → acks=1  → only leader (fast but can lose data on leader crash)
  → acks=0  → fire and forget

Consumer offset management:
  → auto.commit (easy, can lose messages on crash)
  → manual commit after processing (at-least-once)
  → Transactional: exactly-once (most complex)
```

### System Design: Notification System Using Kafka
**Based on YOUR JM Financial order confirmation Kafka flow — scale it up.**

Design a system that:
- Receives 100K order execution events/second
- Sends push notification + SMS + email per order
- Guarantees at-least-once delivery
- Handles notification service failures gracefully

Key decisions to explain:
1. Topic partitioning: partition by userID → all events for user go to same partition → ordering per user
2. Consumer groups: push-notification-group, sms-group, email-group — each reads independently
3. Dead letter queue: failed notifications go to `notifications-dlq` topic for retry
4. Idempotency: use notificationID (hash of orderID + type) to deduplicate retries

---

## Go Kafka Consumer

Create `Go/projects/kafka_consumer/main.go`:
```go
package main

import (
    "context"
    "encoding/json"
    "log"
    "os/signal"
    "syscall"

    "github.com/twmb/franz-go/pkg/kgo"
)

type OrderEvent struct {
    OrderID  string  `json:"order_id"`
    UserID   string  `json:"user_id"`
    Amount   float64 `json:"amount"`
    Status   string  `json:"status"`
}

func main() {
    cl, err := kgo.NewClient(
        kgo.SeedBrokers("localhost:9092"),
        kgo.ConsumeTopics("order-confirmations"),
        kgo.ConsumerGroup("notification-service"),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer cl.Close()

    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    for {
        fetches := cl.PollFetches(ctx)
        if ctx.Err() != nil {
            return  // graceful shutdown
        }
        fetches.EachError(func(t string, p int32, err error) {
            log.Printf("fetch error topic=%s partition=%d: %v", t, p, err)
        })
        fetches.EachRecord(func(r *kgo.Record) {
            var event OrderEvent
            if err := json.Unmarshal(r.Value, &event); err != nil {
                log.Printf("unmarshal error: %v", err)
                return
            }
            processOrderEvent(ctx, event)
            // Manual commit after processing — at-least-once guarantee
            cl.MarkCommitRecords(r)
        })
        if err := cl.CommitMarkedOffsets(ctx); err != nil {
            log.Printf("commit error: %v", err)
        }
    }
}

func processOrderEvent(ctx context.Context, e OrderEvent) {
    log.Printf("Sending notification for order %s to user %s amount=%.2f",
        e.OrderID, e.UserID, e.Amount)
    // In production: call push notification service, SMS, email
}
```

---

## LeetCode Problems This Week

### Heaps + Priority Queues
- [ ] #295 Find Median from Data Stream — two heaps (Hard, asked at CRED/Razorpay)
- [ ] #378 Kth Smallest Element in Sorted Matrix
- [ ] #767 Reorganize String — greedy + heap

### Intervals + Sweep Line
- [ ] #435 Non-overlapping Intervals
- [ ] #452 Minimum Number of Arrows to Burst Balloons
- [ ] #1851 Minimum Interval to Include Each Query (Hard)

### Sliding Window
- [ ] #239 Sliding Window Maximum — deque
- [ ] #438 Find All Anagrams in String

---

## Cloud: Kubernetes Fundamentals
Resources:
- "Kubernetes in Action" (Luksa) — Ch 1-4
- Play with Kubernetes: https://labs.play-with-k8s.com
- kubectl cheatsheet — memorize the 10 most common commands

### K8s Concepts for System Design Interviews
```yaml
# Deployment — manages ReplicaSets, rolling updates
apiVersion: apps/v1
kind: Deployment
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0  # zero-downtime rollout

# HorizontalPodAutoscaler — scale based on CPU/custom metrics
# Your trading platform needs this — traffic spikes at market open
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
spec:
  minReplicas: 3
  maxReplicas: 50
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
```

**Interview talking point:** "At JM Financial we deployed on GCP with Docker. I want to understand Kubernetes because it's the orchestration layer above Docker that handles auto-scaling, self-healing, and zero-downtime deployments — critical for a 500K DAU trading platform."

---

## End-of-Week Self-Check
- [ ] Can explain Kafka consumer group offset management?
- [ ] Can design Kafka-based notification system in 30 min?
- [ ] Go Kafka consumer compiles and runs?
- [ ] Can explain K8s Pod vs Deployment vs Service?
- [ ] 5 applications submitted this week?
