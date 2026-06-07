# JVM & GC Deep Dive

## JVM Memory Architecture

```
+---------------------------------------------------+
|                    JVM Process                     |
|  +-----------------------------------------------+ |
|  |                    HEAP                        | |
|  |  +------------------+  +-------------------+  | |
|  |  |  Young Generation |  |  Old Generation   |  | |
|  |  |  +-----+--+--+   |  |  (Tenured Space)  |  | |
|  |  |  |Eden |S0|S1|   |  |                   |  | |
|  |  |  +-----+--+--+   |  |                   |  | |
|  |  +------------------+  +-------------------+  | |
|  +-----------------------------------------------+ |
|  +----------------+  +---------------------------+ |
|  |   Metaspace    |  |    Code Cache (JIT)        | |
|  | (class metadata)|  |                           | |
|  +----------------+  +---------------------------+ |
|  Thread Stack x N (native memory, one per thread) | |
+---------------------------------------------------+
```

## GC Algorithms Cheatsheet

| Algorithm | Pause | Throughput | Use Case | JVM Flag |
|-----------|-------|-----------|---------|----------|
| G1 GC | Low (configurable) | High | Default for most apps | -XX:+UseG1GC |
| ZGC | Sub-ms | Medium | Latency-critical | -XX:+UseZGC |
| Shenandoah | Sub-ms | Medium | Latency-critical (RedHat) | -XX:+UseShenandoahGC |
| Parallel GC | High | Highest | Throughput batch jobs | -XX:+UseParallelGC |
| Serial GC | High | Low | Single-core/embedded | -XX:+UseSerialGC |

## Diagnosing GC Issues

### Enable GC Logging
```bash
java -Xlog:gc*:file=gc.log:time,uptime,level,tags:filecount=5,filesize=20m \
     -jar your-app.jar
```

### Watch GC in real-time
```bash
jstat -gcutil <pid> 1000  # every 1000ms
# Output columns: S0 S1 E O M CCS YGC YGCT FGC FGCT GCT
```

### Heap Dump on OOM
```bash
-XX:+HeapDumpOnOutOfMemoryError -XX:HeapDumpPath=/tmp/heapdump.hprof
# Analyze with: Eclipse MAT or jhat
```

## Tuning for Trading APIs (Your Domain)

### Low Latency (Order Gateway)
```bash
# ZGC: sub-millisecond pauses
java -XX:+UseZGC \
     -XX:ConcGCThreads=4 \
     -Xmx4g -Xms4g \  # same min/max to avoid heap resize
     -jar order-gateway.jar
```

### High Throughput (BOD Batch)
```bash
# Parallel GC: maximize throughput, pauses don't matter
java -XX:+UseParallelGC \
     -XX:GCTimeRatio=4 \
     -XX:AdaptiveSizePolicyWeight=90 \
     -Xmx16g \
     -jar bod-batch.jar
```

### General Purpose (Microservices)
```bash
# G1 GC: balanced
java -XX:+UseG1GC \
     -XX:MaxGCPauseMillis=200 \
     -XX:G1HeapRegionSize=16m \
     -Xmx2g -Xms2g \
     -jar service.jar
```

## Common GC Problems and Solutions

### Problem: Frequent Full GC
Cause: Old gen filling up — objects promoted too fast, or old gen too small
Fix: Increase heap (-Xmx), increase young gen (-Xmn), or find the object retention root

### Problem: Long GC Pauses
Cause: Large old gen, compaction needed
Fix: Switch to ZGC, or reduce heap size and add more instances (horizontal scale)

### Problem: OutOfMemoryError: Java Heap Space
Cause: Memory leak or insufficient heap
Fix: Take heap dump on OOM (flag above), analyze with MAT. Look for: largest retained sets.

### Problem: OutOfMemoryError: Metaspace
Cause: Too many classes loaded (reflection-heavy frameworks, Groovy, CGLIB)
Fix: -XX:MaxMetaspaceSize=256m, check for class loader leaks
