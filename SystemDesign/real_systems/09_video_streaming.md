# Design: Video Streaming (YouTube/Netflix)

## Requirements
**Functional:** Upload videos, stream videos, recommendations
**Non-Functional:** 500h video uploaded/min, 1B hours watched/day, < 2s startup time, adaptive quality

## Video Upload Pipeline

```
User uploads → API Server → Raw Storage (S3) → Transcoding Pipeline → CDN
                                                        ↓
                              [1080p, 720p, 480p, 360p, 240p] → distributed to CDN PoPs
```

### Transcoding
```
Input: single raw video file (MOV, MKV, AVI)
Output: multiple formats and resolutions:
  - H.264/H.265 codec (widely supported)
  - HLS (HTTP Live Streaming): .m3u8 manifest + .ts segment files
  - DASH (Dynamic Adaptive Streaming): .mpd manifest + .mp4 segments
  - Segment duration: 4-10 seconds each

Pipeline: message queue → transcoding workers (GPU servers)
  Each video → parallel transcoding jobs (one per resolution)
  Jobs distributed via Kafka, picked up by available GPU workers

Segment size: 4 seconds at 1080p ≈ 2MB per segment
```

### Adaptive Bitrate Streaming (ABR)
```
HLS manifest (.m3u8) lists all quality levels:
  #EXTM3U
  #EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080
  1080p/segment.m3u8
  #EXT-X-STREAM-INF:BANDWIDTH=2500000,RESOLUTION=1280x720
  720p/segment.m3u8
  #EXT-X-STREAM-INF:BANDWIDTH=800000,RESOLUTION=640x480
  480p/segment.m3u8

Client player:
  1. Download manifest
  2. Measure network bandwidth + buffer status
  3. Choose appropriate quality level
  4. Download segments of chosen quality
  5. If bandwidth drops: switch to lower quality for next segment
  6. If bandwidth improves: switch to higher quality
```

## CDN Strategy
```
Video segments: pushed to CDN PoPs worldwide on upload (origin push)
  For popular videos: 99% of requests served from CDN, 0 origin load

CDN key: {video_id}/{quality}/{segment_number}.ts
Cache-Control: immutable (segment content never changes after encoding)

For unpopular videos (long tail):
  On-demand pull: CDN fetches from origin on first miss, caches
  80% of videos are < 100 views → long tail, pull model appropriate

Multi-CDN: Netflix uses open connect (their own CDN) + partner ISP CDNs.
  Route to cheapest CDN with sufficient capacity.
```

## Client-Side Buffering
```
Goal: never pause for buffering. Preload next segments.

Strategy:
  Buffer target: 30 seconds of content pre-loaded
  If buffer < 10s: urgently download more segments
  If buffer > 60s: pause downloading (save bandwidth)
  On buffer empty: pause playback (spinner), download aggressively

Startup optimization:
  Pre-generate first few segments at upload time (ready immediately)
  Return URL immediately on upload: buffer pre-loads while metadata processes
  Progressive loading: start at low quality (360p), switch up as buffer fills
```

## Storage Architecture
```
Raw uploads: S3 (temporary, delete after transcoding)
Transcoded segments: S3 + CDN distribution
  {video_id}/{quality}/{segment_number}.ts  (segment files)
  {video_id}/manifest.m3u8                  (HLS manifest)

Metadata DB (PostgreSQL):
  videos: id, title, description, uploader_id, duration, status, thumbnail_url
  video_qualities: video_id, quality, manifest_url, size_bytes
  
View counts: Redis incr → batch flush to DB every minute
  INCR views:{video_id}  → very fast, async to DB
```

## Thumbnails
```
Extract at video upload: multiple frames → ML selects most "engaging" thumbnail
Auto-generated: 3 options presented to uploader
Custom thumbnail: uploader uploads their own image

Storage: thumbnails in S3 + CDN
  Aggressively cached: thumbnails rarely change, TTL = 30 days
```

## Scale
```
1B hours/day = 41.7M hours/hour = 694K hours/minute = 11,574 hours/sec
At 1Mbps average: 11,574 × 1Mbps = 11.5 Tbps bandwidth
Netflix peak: ~35% of US internet traffic

CDN capacity: massive. Netflix negotiates direct peering with ISPs.
Storage: 1TB per hour of 4K video. Netflix: hundreds of petabytes.

Database: PostgreSQL for metadata (videos, channels). Cassandra for watch history.
Video search: Elasticsearch with video metadata.
```
