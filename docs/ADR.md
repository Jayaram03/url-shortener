# Architecture Decision Record (ADR)

**Project:** Distributed URL Shortener  
**Status:** Accepted  
**Last Updated:** June 2026

---

## ADR-1: Polyglot services — Go for redirect, Java 21 for analytics

**Context:**  
The system has two distinct workloads: high-frequency, 
latency-sensitive URL redirects (read-heavy, target <10ms 
p99) and event-driven analytics processing (write-heavy, 
eventual consistency acceptable).

**Options considered:**
- Go for both services
- Java for both services
- Go for redirect, Java for analytics (chosen)

**Decision:**  
Go Fiber handles the redirect hot path. Go's goroutine 
model allows thousands of concurrent redirects with minimal 
memory overhead (~2KB per goroutine vs ~1MB per Java thread). 
Java 21 Spring Boot handles the analytics consumer — 
Spring Kafka, JPA, and virtual threads make it the 
mature choice for event processing and DB aggregation.

**Consequences:**  
Polyglot complexity (two languages, two build systems). 
Justified because each language is the right tool for 
its specific workload. Virtual threads in Java 21 
(`spring.threads.virtual.enabled=true`) further close 
the concurrency gap for the analytics service.

---

## ADR-2: Async click analytics via Kafka (Redpanda)

**Context:**  
Every URL redirect must emit a click event for analytics. 
Writing synchronously to the DB on every redirect would 
add 5-20ms latency and create a tight coupling between 
the redirect hot path and the analytics write path.

**Options considered:**
- Synchronous DB write on every redirect
- Redis pub/sub for click events
- Kafka for async event streaming (chosen)

**Decision:**  
Redirect service publishes click events to Kafka topic 
`click-events` asynchronously via goroutine — redirect 
response is never blocked. Analytics service consumes 
independently. Redpanda chosen over Apache Kafka for 
local development — fully Kafka-compatible, single binary, 
no ZooKeeper dependency.

**Tradeoff:**  
Click counts are eventually consistent — stats may lag 
redirects by seconds. Acceptable for analytics use case. 
Idempotent producer config prevents duplicate events on 
producer retry.

---

## ADR-3: PostgreSQL as primary data store

**Context:**  
Need reliable storage for URL mappings 
(short_code → long_url) with fast point lookups.

**Options considered:**
- MongoDB (document store)
- DynamoDB (managed key-value)
- PostgreSQL (chosen)

**Decision:**  
PostgreSQL chosen for ACID guarantees on URL creation 
(prevents duplicate short codes under concurrent writes), 
strong indexing on `short_code` column (B-tree index, 
O(log n) lookup), and familiar relational model for 
analytics aggregates. Unique constraint on `short_code` 
acts as the collision safety net beyond application-level 
retry logic.

**Consequences:**  
Vertical scaling limit vs NoSQL. Mitigated by Redis 
cache handling ~85% of redirect reads, so PostgreSQL 
only serves cache misses.

---

## ADR-4: Redis cache-aside for redirect performance

**Context:**  
PostgreSQL can handle redirect reads but adds 5-15ms 
per query. At scale, the redirect path must serve 
thousands of RPS with sub-5ms latency.

**Options considered:**
- No cache (DB only)
- Write-through cache
- Cache-aside (chosen)

**Decision:**  
Cache-aside chosen: on redirect, check Redis first; on 
miss, query PostgreSQL and populate cache. TTL set equal 
to URL expiry time. On URL deletion, cache key is 
explicitly invalidated.

**Why not write-through:**  
Write-through would cache every new URL immediately, 
including rarely-accessed ones, wasting Redis memory. 
Cache-aside naturally caches only hot URLs.

**Failure mode:**  
Redis failure → fallback to PostgreSQL. Redirect never 
fails due to cache unavailability. Temporary staleness 
possible if cache not invalidated before TTL expiry.

---

## ADR-5: Base62 encoding for short codes

**Context:**  
Short codes must be URL-safe, human-readable, 
reasonably short, and collision-resistant.

**Options considered:**
- MD5/SHA hash (truncated)
- UUID
- Base62 random (chosen)

**Decision:**  
6-character Base62 (a-z, A-Z, 0-9) gives 62^6 = 
~56 billion unique combinations. At 100M URLs, 
collision probability is negligible. Codes are 
URL-safe without encoding. On collision (application 
checks uniqueness before insert), retry up to 3 times 
before failing — backed by PostgreSQL unique constraint.

**Why not MD5:**  
Truncated hashes have higher collision risk and are 
not human-friendly. Base62 random is simpler and 
produces shorter, cleaner codes.

---

## ADR-6: Token bucket rate limiting via Redis

**Context:**  
The `/shorten` endpoint must be protected from abuse 
(bulk URL creation, scraping). Rate limiting must work 
correctly under concurrent requests.

**Options considered:**
- Fixed window counter (in-memory)
- Leaky bucket
- Token bucket via Redis Lua script (chosen)

**Decision:**  
Token bucket implemented using atomic Redis Lua script 
(EVAL) — checks and decrements token count in a single 
atomic operation, preventing race conditions that would 
occur with separate GET/SET calls. Limit: 10 requests 
per minute per IP. Returns 429 with Retry-After header.

**Why Redis over in-memory:**  
In-memory rate limiting breaks under horizontal scaling 
— each instance has its own counter. Redis provides a 
shared, distributed counter across all instances.

**Why token bucket over fixed window:**  
Fixed window allows burst at window boundaries (e.g. 
10 requests at 0:59 + 10 at 1:00 = 20 in 2 seconds). 
Token bucket smooths traffic more naturally.

---

## CAP Theorem position

This system favours **AP (Availability + Partition 
Tolerance)** over strict consistency:
- A stale Redis cache returning a slightly outdated 
  URL is preferable to a 500 error
- Click counts being eventually consistent is 
  acceptable for analytics
- URL creation is the only operation requiring 
  strong consistency (PostgreSQL ACID)