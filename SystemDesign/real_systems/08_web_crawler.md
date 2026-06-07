# Design: Web Crawler

## Requirements
**Functional:** Crawl entire web, index pages for search engine. Respect robots.txt. Handle dynamic content.
**Non-Functional:** 1B pages/month = 400 pages/sec. Store 1PB of crawled data.

## Architecture
```
URL Frontier (priority queue) → Fetcher → HTML Parser → Content Store
        ↑                                      ↓              ↓
    URL Scheduler              URL Extractor  Indexer    Duplicate Detector
        ↑                            ↓
    robots.txt cache        URL Normalizer → URL Frontier
```

## URL Frontier (Priority Queue)
```
Not simple FIFO — needs:
  Priority: important pages crawled first (Google PageRank-like score, freshness)
  Politeness: max 1 request per domain per second (avoid overloading servers)

Implementation:
  Priority queue of queues:
    - Prioritizer assigns URLs to per-domain queues (based on priority score)
    - Queue selector picks which domain queue to fetch from next (respecting crawl delay)
    - Redis ZSET per domain: ZADD domain:nytimes.com {priority} {url}
    - Scheduler: ZPOPMAX from queues respecting last_crawl_time

Last crawl time per domain in Redis:
  GET crawl:last:{domain} → if < now - crawl_delay: crawl, else skip
  On crawl: SET crawl:last:{domain} {now} EX {crawl_delay}
```

## URL Deduplication (Bloom Filter)
```
Problem: same URL encountered multiple times (linked to from many pages).
Simple set: 1B URLs × 50 bytes = 50GB (too large for memory).

Bloom filter:
  k hash functions, bit array of m bits
  On see URL: hash k times, check all k bits → if all set: PROBABLY SEEN (false positive rate ~0.1%)
  On add URL: set all k bits

False positive: occasionally skip crawling a URL we haven't seen (acceptable)
False negative: impossible (never say "not seen" when we have seen)

Memory: 1B URLs, 1% false positive rate → ~1.2 GB (fits in memory)
Redis: BF.ADD crawled_urls {url} / BF.EXISTS crawled_urls {url}
```

## URL Normalization
```
Before adding to frontier, normalize URL:
  - Lowercase scheme and host: HTTP://WWW.GOOGLE.COM → http://www.google.com
  - Remove default ports: http://example.com:80/ → http://example.com/
  - Remove fragment: http://example.com/page#section → http://example.com/page
  - Decode percent-encoded unreserved chars: http://example.com/%7Euser → http://example.com/~user
  - Sort query parameters: ?b=2&a=1 → ?a=1&b=2

After normalization: hash URL, use as dedup key.
```

## Politeness
```
robots.txt rules:
  Fetch https://domain.com/robots.txt before crawling any page on domain
  Cache robots.txt per domain (TTL: 24h)
  Parse: User-agent, Disallow, Allow, Crawl-delay
  
  User-agent: *
  Disallow: /private/
  Crawl-delay: 2

Rate limiting per domain: 1 request every crawl_delay seconds
DNS caching: cache DNS resolution per domain (avoid DNS for every URL)
IP-based limiting: even if different domains resolve to same IP, limit aggregate rate
```

## Content Deduplication (Near-Duplicate Detection)
```
Problem: scraped page content repeated across many URLs (mirrors, syndication).

Exact dedup: SHA-256 hash of content → skip if seen
Near-dedup: SimHash algorithm
  1. Extract features (shingles: consecutive 3-word groups)
  2. Hash each feature
  3. Weighted sum of bit vectors → 64-bit fingerprint
  4. Two pages are near-duplicates if Hamming distance < threshold (3-4 bits)

Store SimHash fingerprints in Redis sorted set or LSH index.
```

## Fetcher Design
```
Async HTTP fetcher (Go or Java with async HTTP):
  - Configurable concurrency (100-1000 concurrent requests)
  - Timeout: connect 10s, read 30s (avoid hanging on slow servers)
  - Max page size: 5MB (skip very large pages)
  - Follow redirects: max 5 hops
  - Store: compressed (gzip) raw HTML in object storage (GCS/S3)
  - Parse: extract URLs, send to frontier

DNS pre-resolution:
  Pool of DNS resolvers
  Cache per domain: TTL from DNS response, min 60s
```

## Storage
```
Raw HTML: GCS/S3 (object storage) — compressed, ~5KB average after compression
  Key: {crawl_date}/{domain}/{url_hash}.html.gz

Metadata DB (Cassandra):
  url, last_crawled, content_hash, status, next_crawl_due
  Partition by domain, cluster by url

Extracted text → Elasticsearch for search indexing
```

## Distributed Crawl Coordination
```
Multiple fetcher workers across many servers.
URL assignment: consistent hashing by domain → same worker handles same domain
  (ensures politeness: only one worker talks to each domain)

Coordinator (Kafka Streams or ZooKeeper):
  Monitors worker health
  Reassigns URLs on worker failure
  Reports crawl progress
```
