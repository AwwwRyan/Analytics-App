# Analytics-App

Open-source product analytics platform — connect your projects and track events, user behavior, and key metrics in real time.

## Stack

- **Go** — ingestion + query API (`/cmd/api`)
- **ClickHouse** — event store (columnar, built for high-write/aggregate-read analytics workloads)
- **Postgres** — projects, API keys, and other metadata
- Everything runs locally via Docker Compose — no cloud database services

## Running locally

1. Start the databases:

   ```bash
   cd deploy
   docker compose up -d
   ```

2. Run the API:

   ```bash
   go run ./cmd/api
   ```

   The server listens on `:8080`. Config is read from environment variables (see `.env.example`); sane local defaults are built in, so no `.env` is required to get started.

3. Send a test event:

   ```bash
   curl -X POST http://localhost:8080/collect \
     -H "Content-Type: application/json" \
     -d '{"api_key":"dev_local_test_key","event":"page_view","anonymous_id":"test-1","url":"https://example.com"}'
   ```

   A seeded dev project (`dev_local_test_key`) is created automatically on first Postgres boot.

## Inspecting data

Connect with DBeaver or any client:

- Postgres: `localhost:5432` (user/pass: `analytics`/`analytics`, db: `analytics`)
- ClickHouse: `localhost:8123` (HTTP) / `localhost:9000` (native), same credentials

Or via the CLI, through the containers directly:

```bash
docker exec -it deploy-postgres-1 psql -U analytics -d analytics
docker exec -it deploy-clickhouse-1 clickhouse-client --user analytics --password analytics --database analytics
```

## Status

Working: event ingestion (`POST /collect`), batched writes into ClickHouse, API-key auth against Postgres.

Not yet built: browser tracking SDK, dashboard query API, frontend, billing/multi-tenant admin.
