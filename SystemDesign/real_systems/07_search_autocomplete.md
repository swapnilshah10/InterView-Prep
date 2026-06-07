# Design: Search Autocomplete / Typeahead

## Requirements
**Functional:** As user types, return top 5 suggestions in < 100ms
**Non-Functional:** 10M queries/day, return suggestions in < 50ms p99, fresh data within 1 day

## Approach 1: Trie (Prefix Tree)

```
Trie stores all search terms:
  "ca" → ["car", "card", "cash", "cat"]
  Each node has: character, children map, top_k results (cached at every node)

Operation:
  Traverse to prefix node
  Return pre-cached top_k results at that node

Time: O(P) where P = prefix length. Effectively O(1) for short prefixes.
```

### Trie Problems at Scale
- Trie for 1B search terms doesn't fit in one server's RAM
- Updating trie on every new search is expensive (rebuild top_k at every ancestor)
- Solution: batch update trie offline (daily from analytics), serve from memory

## Approach 2: Inverted Index (Elasticsearch)

```
Elasticsearch with prefix queries:
  PUT /autocomplete { "settings": { "analysis": { "edge_ngram_filter": { ... } } } }
  GET /autocomplete/_search { "query": { "match": { "title.prefix": "sear" } } }

Returns ranked by score (frequency, freshness).
```

**When to use:** When suggestions need full-text matching, not just prefix.
For "iphon" → suggest "iPhone" (handles typos with fuzzy matching).

## Recommended Architecture

```
User types "pa" →
  1. Browser sends GET /autocomplete?q=pa (with debounce 150ms)
  2. CDN cache check (HIT for common prefixes like "pa")
  3. API server → Redis (GET autocomplete:pa)
  4. Cache miss → Query engine (pre-built trie or Elasticsearch)
  5. Return top 5, cache in Redis EX 3600
```

## Data Pipeline (Keeping Suggestions Fresh)
```
Search logs → Kafka → Aggregation job (Flink, hourly)
  Count search frequency per term
  Compute trending terms (spike in last 24h vs rolling avg)

Daily batch:
  Rebuild trie from top 1M search terms weighted by frequency + recency
  Distribute to autocomplete servers (versioned snapshot)
  Swap atomically (hot reload without downtime)
```

## Personalized Autocomplete
```
In addition to global suggestions:
  User's recent searches (last 10)
  User's personal data (contacts, past orders)
  Merge with global: [personal results first, then global]

Storage: Redis hash per user: user:searches:{user_id} → { term: timestamp }
Return top 5 from user searches where term starts with prefix.
Blend: 2 personal + 3 global = 5 total suggestions.
```

## Ranking Formula
```
score = log(frequency) × freshness_factor × personalization_boost

frequency: how often this term searched overall
freshness_factor: 1.0 for today, 0.9 for yesterday, decays daily
personalization_boost: 2.0 if user previously clicked this, 1.0 otherwise
```

## Scale
```
10M queries/day = 116 RPS average, 1,160 RPS peak (10× factor)
Cache hit ratio for top prefixes (pa, go, in, ...) = very high → CDN absorbs 95%

Without CDN: 116 RPS → 2-3 Redis nodes handle easily
With CDN: origin sees ~6 RPS for cache misses
```

## Filtering (Contextual Autocomplete)

```
Stock ticker autocomplete (your domain):
  User types "TCS" → suggest "TCS", "TCSQ", "TCSXHYD"
  Filter by: only valid NSE/BSE symbols
  Store as separate index: symbol_autocomplete (not general search)

User name autocomplete (messaging):
  Filter by: only your contacts / mutual followers
  Query: SELECT name FROM contacts WHERE user_id=:me AND name LIKE 'pa%' LIMIT 5
  Index: (user_id, name) for efficient prefix scan
```
