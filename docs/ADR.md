# ADR - Distributed URL Shortener

## 1) Go for redirect service, Java for analytics

### Context
Redirect path is latency-sensitive and high-throughput. Analytics path is async and integration-heavy.

### Options considered
- One language for everything (Go only / Java only)
- Polyglot: Go + Java

### Decision
Use Go for redirect service and Java/Spring Boot for analytics service.

### Consequences
- Pros: low-latency redirect path, mature Kafka/JDBC ecosystem for analytics.
- Cons: two runtimes and higher operational complexity.

## 2) Kafka for click events vs direct DB writes

### Context
Redirect response must stay under a few ms even during spikes.

### Options considered
- Synchronous write to analytics DB
- Async event streaming with Kafka

### Decision
Publish click events asynchronously to Kafka and consume in analytics service.

### Consequences
- Pros: decoupled services, absorb traffic bursts, retry-safe.
- Cons: eventual consistency for stats, requires topic/consumer operations.

## 3) Redis cache-aside vs write-through

### Context
Read-heavy workload with hot URL keys.

### Options considered
- Cache-aside
- Write-through

### Decision
Use cache-aside for redirects.

### Consequences
- Pros: simple, efficient on hot keys, resilient when cache unavailable.
- Cons: stale reads possible during invalidation races.

## 4) Base62 random code vs MD5-derived code

### Context
Need short, human-friendly, collision-resilient aliases.

### Options considered
- MD5 hash substring
- Base62 random code with collision retries

### Decision
Use Base62 random code (6 chars default) + unique index + retry.

### Consequences
- Pros: short readable codes, no deterministic leakage.
- Cons: finite namespace requires collision handling.

## 5) Eventual vs strong consistency for clicks

### Context
Clicks are telemetry; redirect correctness is primary.

### Options considered
- Strong consistency on every click
- Eventual consistency via Kafka pipeline

### Decision
Use eventual consistency for click counts.

### Consequences
- Pros: redirect remains fast and available.
- Cons: dashboard lag and at-least-once processing concerns.
