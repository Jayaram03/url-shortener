# Local Setup Guide

This project can run without Docker if you have the required services installed locally.

## Prerequisites
- Go 1.23+
- Java 21+
- Maven 3.9+
- Node.js 18+
- PostgreSQL 15+
- Redis 7+
- Kafka-compatible broker such as Kafka or Redpanda

## 1) Database setup
Create the database and load the schema:

```bash
createdb url_shortener
psql -d url_shortener -f infra/postgres/init.sql
```

If you use a different database user or password, update the connection strings in the next steps.

## 2) Start Redis
```bash
redis-server
```

## 3) Start Kafka or Redpanda
The services expect a broker reachable at `localhost:9092` by default.

If you use Redpanda, start it locally and make sure the `click-events` topic exists.

## 4) Run the redirect service
```bash
cp .env.example .env.local

cd redirect-service
go mod download

set -a
source ../.env.local
set +a

go run ./cmd/server
```

The redirect service listens on `http://localhost:8081`.

## 5) Run the analytics service
```bash
set -a; source ../.env.local; set +a

cd analytics-service
mvn spring-boot:run
```

The analytics service listens on `http://localhost:8083`.

## 6) Run the frontend
```bash
set -a; source ../.env.local; set +a

cd frontend
npm install

npm run dev
```

The frontend usually runs on `http://localhost:5173`.

## Startup order
Recommended order:
1. PostgreSQL
2. Redis
3. Kafka or Redpanda
4. Redirect service
5. Analytics service
6. Frontend

## Common issues
- If `/shorten` fails, check Redis, PostgreSQL, and the redirect service logs.
- If stats are empty, verify the analytics service is connected to Kafka and consuming `click-events`.
- If the frontend cannot call the APIs, confirm `VITE_REDIRECT_API` and `VITE_ANALYTICS_API` point to the right ports.