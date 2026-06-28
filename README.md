# URL Shortener

A production-style distributed URL shortener built with a Go redirect service, a Java analytics service, and a React frontend.

## What it does
- Creates short links from long URLs.
- Redirects visitors from short codes to the original URL.
- Tracks click events asynchronously through Kafka/Redpanda.
- Exposes analytics for total clicks, unique IPs, countries, and referrers.

## Services
- Redirect service: Go + Fiber + GORM on port `8081`.
- Analytics service: Java + Spring Boot + JPA on port `8083`.
- Frontend: React + Vite on port `5173`.

## Local run without Docker
You can run the app locally without Docker, but you still need local installs of PostgreSQL, Redis, and Kafka-compatible broker such as Redpanda or Kafka.

Load the provided local config first:

```bash
cp .env.example .env.local
set -a; source .env.local; set +a
```

1. Start PostgreSQL and create the `url_shortener` database.
2. Apply the schema from `infra/postgres/init.sql`.
3. Start Redis.
4. Start Redpanda or Kafka and create/use the `click-events` topic.
5. Run the redirect service, analytics service, and frontend separately.

See [docs/SETUP.md](docs/SETUP.md) for the exact commands.

## Repository structure
- `redirect-service/` - Go HTTP API, redirect logic, caching, rate limiting, and Kafka publishing.
- `analytics-service/` - Spring Boot consumer and stats API.
- `frontend/` - React UI for shortening URLs and viewing stats.
- `infra/` - Local infra assets and PostgreSQL schema.
- `docs/` - Setup and API reference.

## How it works
1. The frontend submits a long URL to `POST /shorten` on the redirect service.
2. The redirect service validates input, generates a short code, stores it in PostgreSQL, and caches hot lookups in Redis.
3. When someone opens `GET /:code`, the redirect service resolves the destination and emits a click event asynchronously.
4. Kafka/Redpanda carries click events to the analytics service.
5. The analytics service stores daily aggregates and serves stats from `GET /stats/{shortCode}`.

## Documentation
- [Setup guide](docs/SETUP.md)
- [API reference](docs/API.md)

## Quick start
```bash
set -a; source .env.local; set +a

# Redirect service
cd redirect-service
go mod download
go run ./cmd/server

# Analytics service
cd analytics-service
mvn spring-boot:run

# Frontend
cd frontend
npm install
npm run dev
```

## Notes
- Default redirect base URL: `http://localhost:8081`
- Default analytics base URL: `http://localhost:8083`
- Frontend API endpoints can be overridden with `VITE_REDIRECT_API` and `VITE_ANALYTICS_API`