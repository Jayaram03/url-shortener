# Architecture Decision Record (ADR)

## Status
Accepted

## 1) Polyglot services: Go for redirect, Java for analytics
- Redirect traffic is latency-sensitive, so Go is used for fast request handling.
- Analytics is event-processing heavy, so Spring Boot is used for mature Kafka and data tooling.

## 2) Async click analytics via Kafka/Redpanda
- Redirect should not block on analytics writes.
- Redirect service publishes click events; analytics service consumes and aggregates.
- Tradeoff: eventual consistency for stats.

## 3) PostgreSQL as source of truth
- All shortened URL mappings and aggregates are persisted in PostgreSQL.
- Reliable relational model with indexing support for short-code lookups.

## 4) Redis cache-aside for redirect performance
- Redirect checks Redis first, then PostgreSQL on miss.
- Cache is refreshed from DB and expires by TTL.
- Tradeoff: temporary staleness is possible.

## 5) Base62 random short codes with uniqueness checks
- Human-friendly short IDs.
- Collision risk is handled with retry and unique constraints.

## 6) Token-bucket rate limiting in Redis
- Per-IP limiting protects `/shorten` from abuse.
- Redis-based bucket keeps checks fast and distributed-friendly.

## 7) Keep local + container workflows
- Local development supported via `.env.local`.
- Docker workflow still supported for fully bundled infra.

## Notes
These decisions prioritize fast redirects, resilient ingestion, and straightforward local development.
