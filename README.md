# Analytics-App

Open-source product analytics platform — connect your projects and track events, user behavior, and key metrics in real time.

Think Google Analytics / PostHog / Mixpanel: websites embed a tracking snippet, and the platform ingests pageviews, clicks, and custom events, then reports back traffic, behavior, and funnel data. Built as a multi-tenant service — many customers, each with isolated project data.

## Architecture

Two databases doing two different jobs, sitting behind one Go service:

```mermaid
flowchart LR
    subgraph Website["Customer's website"]
        SDK["Tracking snippet"]
    end

    SDK -->|"POST /collect"| API

    subgraph Go["Go API"]
        API["/collect, /healthz"]
        Buf["in-memory batch buffer"]
        API --> Buf
    end

    API -->|"resolve API key -> project"| PG[("Postgres\nprojects & API keys")]
    Buf -->|"batch insert\nevery 2s / 500 events"| CH[("ClickHouse\nevents")]

    Tools["DBeaver / CLI"] -.->|inspect| PG
    Tools -.->|inspect| CH
```

**Postgres** handles account/project metadata — small, relational, needs exact lookups. **ClickHouse** handles the events themselves — a columnar database built to scan millions of rows fast, which is what every analytics dashboard query does. Both run as local Docker containers; nothing here depends on a cloud database service.

## How an event flows through the system

```mermaid
sequenceDiagram
    participant Client as Browser / curl
    participant API as Go API
    participant PG as Postgres
    participant CH as ClickHouse

    Client->>API: POST /collect {api_key, event, ...}
    API->>PG: look up project by api_key
    PG-->>API: project_id (or 401 if unknown)
    API-->>Client: 202 Accepted
    Note over API,CH: buffered, then flushed in a batch
    API->>CH: batch INSERT (every 2s or 500 events)
```

The response comes back immediately — the event is handed to an in-memory buffer, not written synchronously, so ingestion stays fast even under heavy traffic.

## Code structure

```mermaid
classDiagram
    class Event {
        +APIKey string
        +Name string
        +Properties map
        +ProjectID string
        +Timestamp time.Time
        +Validate() error
    }
    class Server {
        +Routes() Handler
        -handleCollect()
    }
    class DB {
        +ProjectIDByAPIKey(key) string
    }
    class Writer {
        +Enqueue(Event)
        -flush(batch)
    }

    Server ..> Event : decodes
    Server --> DB : authenticates
    Server --> Writer : buffers
    Writer ..> Event : batch-inserts
```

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

**Working:** event ingestion (`POST /collect`), batched writes into ClickHouse, API-key auth against Postgres.

**Not yet built:** browser tracking SDK, dashboard query API, frontend, billing/multi-tenant admin.
