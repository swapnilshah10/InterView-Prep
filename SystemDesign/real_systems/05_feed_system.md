# Design: Social Feed (Twitter/Instagram)

## Requirements
**Functional:** Post tweet/photo, see feed from followed accounts, like/retweet
**Non-Functional:** 300M DAU, 600M tweets/day, feed load < 200ms p99

## The Core Problem: Fan-Out

When User A (10M followers) posts, how do 10M followers see it?

## Approach 1: Fan-Out on Write (Push Model)

```
User A posts → Worker pre-computes and inserts into each follower's feed table

INSERT INTO user_feed (user_id, tweet_id, author_id, created_at)
SELECT follower_id, :tweet_id, :author_id, NOW()
FROM follows WHERE followee_id = :author_id;

Feed read: SELECT * FROM user_feed WHERE user_id=:me ORDER BY created_at DESC LIMIT 20
```

**Pros:** Feed reads are O(1) — just read your pre-computed feed.
**Cons:** Celebrity problem — Lady Gaga posts → 100M inserts → database crushed.
**Write amplification:** 600M tweets × avg 200 followers = 120B inserts/day.

## Approach 2: Fan-Out on Read (Pull Model)

```
Feed read:
  SELECT followee_id FROM follows WHERE follower_id = :me;  -- who I follow
  SELECT * FROM tweets WHERE author_id IN (:followees) ORDER BY created_at DESC LIMIT 20;

No pre-computation. Compute at read time.
```

**Pros:** No write amplification. Simple. Celebrity posts are just one row.
**Cons:** Feed read is O(N followers you follow). Reading from 1000 users you follow = 1000 DB queries (N+1) or slow JOIN.
**Scale:** With millions of reads/sec, this approach kills the DB.

## Approach 3: Hybrid (What Twitter Does)

```
Regular users (< 1M followers): fan-out on write → pre-computed feed in Redis
Celebrities (> 1M followers): NO fan-out. Stored separately.

Feed generation for a user:
  1. Fetch pre-computed feed from Redis (all non-celebrity posts)
  2. Fetch latest N tweets from each celebrity you follow
  3. Merge and sort by time
  4. Cache merged result for 60s

Celebrity threshold: configurable per user (or based on follower count)
```

## Storage Layer

```
Tweets table (write once, read many):
  Sharding: by author_id (range) → all of user's tweets on same shard
  Cassandra: partition by (author_id), cluster by tweet_id (time-based UUID)

Feed table (pre-computed, Redis):
  Redis sorted set per user: ZADD feed:{user_id} {timestamp} {tweet_id}
  ZREVRANGE feed:{user_id} 0 19  → get top 20 most recent
  ZREMRANGEBYSCORE feed:{user_id} 0 {30_days_ago}  → trim old entries

Tweet content: separate Redis hash or DynamoDB (not in sorted set value, just tweet_id)
```

## Fan-Out Service
```
Tweet created → Kafka (topic: tweets, key: author_id)
Fan-out workers:
  Consume tweet
  Query follows DB: who follows this author?
  If author is celebrity: skip (handled at read time)
  For each follower: ZADD feed:{follower_id} {timestamp} {tweet_id}
  
Scale: fan-out workers scale horizontally, partitioned by author_id.
Rate: 600M tweets/day × 200 avg followers = 120B feed writes/day = 1.4M/sec peak
Redis writes: 1.4M ZADD/sec → Redis cluster with 50+ nodes.
```

## Feed Read API
```
GET /api/v1/feed?cursor={cursor}&limit=20

1. Get pre-computed feed: ZREVRANGE feed:{user_id} with score (timestamp)
2. Get celebrity tweets (for each celebrity followed):
   SELECT tweet_id FROM tweets WHERE author_id=:celebrity AND created_at > :since LIMIT 5
3. Merge lists, sort by timestamp
4. Cache merged result: SET feed_merged:{user_id} {json} EX 60
5. Apply cursor pagination: return tweets after cursor position
```

## Timeline Cache (Feed in Redis)
```
Why Redis sorted set is perfect for feed:
  ZADD: O(log N) insert
  ZREVRANGE with score: O(log N + K) range read
  ZREMRANGEBYSCORE: O(log N + M) cleanup

Max feed size: keep last 1000 tweets in sorted set
  After 1000: user must go to DB for older content
  
Memory per user: 1000 tweet_ids × 8 bytes + overhead ≈ 10KB per user
300M users × 10KB = 3TB Redis (Redis cluster: 20 nodes × 150GB each)
```

## Relevance Ranking (Beyond Chronological)
```
Twitter's "top tweets" (not chronological):
  Score = recency_weight × time_decay + engagement_weight × (likes + retweets)
  time_decay = e^(-λt) where t = age in hours, λ = decay constant

ML-based ranking:
  Features: who posted, your engagement history with them, tweet content, trending topics
  Model: logistic regression or two-tower model
  Inference: online (per request) or batched (refresh every 30min)
```
