# HookFlow — Phased Implementation Plan

## What is HookFlow?

HookFlow is a **reliable webhook delivery platform** built in Go. Applications publish events once, and HookFlow handles finding subscribers, delivering HTTP requests, retrying failures, and tracking delivery status — similar to webhook infrastructure at Stripe, GitHub, and Shopify.

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                         HookFlow Platform                          │
│                                                                     │
│  ┌──────────────┐    ┌──────────────┐    ┌───────────────────────┐  │
│  │   REST API   │───▶│  PostgreSQL  │◀───│   Worker Pool         │  │
│  │  (cmd/api)   │    │              │    │   (cmd/worker)        │  │
│  │              │    │  • Events    │    │                       │  │
│  │  • Events    │    │  • Subs      │    │  • Dispatcher         │  │
│  │  • Subs      │    │  • Jobs      │    │  • Executors          │  │
│  │  • Auth      │    │  • Attempts  │    │  • Retry Engine       │  │
│  │  • Replay    │    │  • API Keys  │    │  • Rate Limiter       │  │
│  └──────────────┘    └──────────────┘    └───────┬───────────────┘  │
│                                                   │                  │
│                                          ┌────────▼────────┐        │
│                                          │  HTTP Delivery   │        │
│                                          │  POST + HMAC     │        │
│                                          └────────┬────────┘        │
│                                                   │                  │
└───────────────────────────────────────────────────┼──────────────────┘
                                                    │
                              ┌──────────┬──────────┼──────────┐
                              ▼          ▼          ▼          ▼
                          Inventory   Payment   Analytics   ...more
```

## Final Project Structure

```
hookflow/
├── cmd/
│   ├── api/
│   │   └── main.go              # API server entrypoint
│   └── worker/
│       └── main.go              # Worker process entrypoint
│
├── internal/
│   ├── config/
│   │   └── config.go            # Environment/config loading
│   ├── database/
│   │   ├── postgres.go          # Connection pool setup
│   │   └── migrations.go        # Migration runner
│   ├── models/
│   │   ├── event.go             # Event struct + validation
│   │   ├── subscription.go      # Subscription struct
│   │   ├── delivery_job.go      # Delivery job struct
│   │   ├── delivery_attempt.go  # Attempt record struct
│   │   └── api_key.go           # API key struct
│   ├── repository/
│   │   ├── event_repo.go        # Event DB operations
│   │   ├── subscription_repo.go # Subscription DB operations
│   │   ├── job_repo.go          # Job claiming + updates
│   │   └── apikey_repo.go       # API key DB operations
│   ├── service/
│   │   ├── event_service.go     # Event business logic
│   │   ├── subscription_service.go
│   │   └── replay_service.go    # Replay failed deliveries
│   ├── handler/
│   │   ├── event_handler.go     # HTTP handlers for events
│   │   ├── subscription_handler.go
│   │   ├── delivery_handler.go  # Delivery status + replay
│   │   └── health_handler.go    # Health check endpoint
│   ├── delivery/
│   │   ├── dispatcher.go        # Polls DB, assigns jobs
│   │   ├── worker.go            # Worker pool management
│   │   ├── executor.go          # HTTP POST + signature
│   │   └── retry.go             # Backoff strategy
│   ├── auth/
│   │   ├── apikey.go            # API key generation
│   │   └── middleware.go        # Auth middleware
│   ├── security/
│   │   ├── signature.go         # HMAC-SHA256 signing
│   │   └── ssrf.go              # SSRF protection
│   ├── ratelimit/
│   │   └── limiter.go           # Per-destination rate limiting
│   ├── middleware/
│   │   ├── logging.go           # Request logging
│   │   ├── recovery.go          # Panic recovery
│   │   └── ratelimit.go         # API rate limiting
│   └── metrics/
│       └── prometheus.go        # Metrics collectors
│
├── migrations/
│   ├── 001_create_events.sql
│   ├── 002_create_subscriptions.sql
│   ├── 003_create_delivery_jobs.sql
│   ├── 004_create_delivery_attempts.sql
│   └── 005_create_api_keys.sql
│
├── deployments/
│   └── grafana/
│       └── dashboard.json       # Pre-built Grafana dashboard
│
├── scripts/
│   └── seed.go                  # Seed data for testing
│
├── docs/
│   └── api.md                   # API documentation
│
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

---

## Phase Breakdown

---

## Phase 1 — Foundation & Event Ingestion
> **Goal**: A running Go HTTP server that accepts events, validates them, and stores them in PostgreSQL.

### Features

| # | Feature | Description |
|---|---------|-------------|
| 1.1 | **Project scaffold** | Initialize Go module, create directory structure, `Makefile` with `run`, `build`, `test` targets |
| 1.2 | **Config loading** | Load settings from environment variables (`PORT`, `DATABASE_URL`, `LOG_LEVEL`) using a typed config struct |
| 1.3 | **HTTP server** | `net/http` server with graceful shutdown (context + signal handling) |
| 1.4 | **Health endpoint** | `GET /health` → `{"status": "ok", "version": "0.1.0"}` |
| 1.5 | **PostgreSQL connection** | Connection pool via `pgxpool`, ping on startup, auto-close on shutdown |
| 1.6 | **Migrations** | SQL migration files + runner that applies them in order on startup |
| 1.7 | **Event model & table** | `events` table: `id (UUID)`, `event_type`, `data (JSONB)`, `idempotency_key`, `created_at` |
| 1.8 | **Event repository** | `Create(event)`, `GetByID(id)`, `List(filters, pagination)` |
| 1.9 | **Event handler** | `POST /api/v1/events` — validate JSON, reject invalid types, store event, return `201` |
| 1.10 | **Request logging middleware** | Log method, path, status code, latency for every request |
| 1.11 | **Panic recovery middleware** | Catch panics, return `500`, log stack trace |
| 1.12 | **Input validation** | Validate `event_type` format (e.g., `resource.action`), reject empty `data` |
| 1.13 | **Idempotency** | Optional `Idempotency-Key` header → deduplicate events within a time window |

### API Endpoints (Phase 1)

```
POST   /api/v1/events          Create a new event
GET    /api/v1/events           List events (with pagination)
GET    /api/v1/events/{id}      Get event by ID
GET    /health                  Health check
```

### Database Schema (Phase 1)

```sql
CREATE TABLE events (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type       VARCHAR(255) NOT NULL,
    data             JSONB NOT NULL,
    idempotency_key  VARCHAR(255) UNIQUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_events_event_type ON events(event_type);
CREATE INDEX idx_events_created_at ON events(created_at);
```

### Key Go Concepts Practiced
- Project layout & Go modules
- `net/http` router, `http.Handler` interface
- `context.Context` for cancellation & timeouts
- `pgxpool` for database connection pooling
- JSON marshaling/unmarshaling with validation
- Middleware pattern (chaining `http.Handler`)

---

## Phase 2 — Subscriptions & Event Routing
> **Goal**: Users can register webhook URLs for specific event types. When an event is published, HookFlow finds matching subscriptions and creates delivery jobs.

### Features

| # | Feature | Description |
|---|---------|-------------|
| 2.1 | **Subscription model & table** | `subscriptions` table: `id`, `url`, `event_types[]`, `secret`, `is_active`, `created_at` |
| 2.2 | **Subscription repository** | `Create`, `GetByID`, `List`, `Update`, `Delete`, `FindByEventType(type)` |
| 2.3 | **Subscription handlers** | Full CRUD: `POST`, `GET`, `PUT`, `DELETE` on `/api/v1/subscriptions` |
| 2.4 | **URL validation** | Reject non-HTTPS URLs (except localhost for dev), validate URL format |
| 2.5 | **Delivery job model & table** | `delivery_jobs` table: `id`, `event_id`, `subscription_id`, `status`, `scheduled_at`, `attempts`, `max_attempts` |
| 2.6 | **Job creation on event publish** | When event is created → find matching subscriptions → create one `delivery_job` per subscription, **all inside a single DB transaction** |
| 2.7 | **Delivery job repository** | `Create`, `GetByID`, `ListByEvent`, `ListBySubscription`, `UpdateStatus` |
| 2.8 | **Delivery status endpoint** | `GET /api/v1/events/{id}/deliveries` — show all jobs for an event |
| 2.9 | **Wildcard subscriptions** | `event_types: ["*"]` matches all event types |

### API Endpoints (Phase 2)

```
POST   /api/v1/subscriptions              Create subscription
GET    /api/v1/subscriptions              List subscriptions
GET    /api/v1/subscriptions/{id}         Get subscription by ID
PUT    /api/v1/subscriptions/{id}         Update subscription
DELETE /api/v1/subscriptions/{id}         Deactivate subscription
GET    /api/v1/events/{id}/deliveries     List delivery jobs for an event
```

### Database Schema (Phase 2)

```sql
CREATE TABLE subscriptions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    url          TEXT NOT NULL,
    event_types  TEXT[] NOT NULL,           -- e.g. {"order.created", "payment.*"}
    secret       VARCHAR(255) NOT NULL,     -- for HMAC signing later
    is_active    BOOLEAN NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE delivery_jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id        UUID NOT NULL REFERENCES events(id),
    subscription_id UUID NOT NULL REFERENCES subscriptions(id),
    status          VARCHAR(50) NOT NULL DEFAULT 'pending',
                    -- pending | processing | delivered | failed | exhausted
    scheduled_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    attempts        INTEGER NOT NULL DEFAULT 0,
    max_attempts    INTEGER NOT NULL DEFAULT 5,
    last_attempt_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_delivery_jobs_status ON delivery_jobs(status, scheduled_at);
CREATE INDEX idx_delivery_jobs_event ON delivery_jobs(event_id);
```

### Key Go Concepts Practiced
- Database transactions (`pgx.Tx`)
- Array types in PostgreSQL
- Foreign key relationships
- Pattern matching for event routing
- CRUD with proper HTTP semantics

---

## Phase 3 — Delivery Engine & Concurrent Workers
> **Goal**: A separate worker process claims pending jobs from the database and delivers HTTP POST requests using a pool of goroutines.

### Features

| # | Feature | Description |
|---|---------|-------------|
| 3.1 | **Dispatcher** | Background loop that polls `delivery_jobs` for `status = 'pending' AND scheduled_at <= NOW()`, claims a batch using `SELECT ... FOR UPDATE SKIP LOCKED` |
| 3.2 | **Worker pool** | Configurable number of goroutines (e.g., 10). Jobs are dispatched via a Go channel. Workers pull from channel and execute deliveries |
| 3.3 | **HTTP executor** | Sends `POST` to the subscription URL with: `Content-Type: application/json`, the event `data` as body, custom headers (`X-HookFlow-Event-ID`, `X-HookFlow-Event-Type`, `X-HookFlow-Delivery-ID`) |
| 3.4 | **Delivery attempt table** | `delivery_attempts` table: `id`, `job_id`, `attempt_number`, `status_code`, `response_body` (truncated), `error`, `latency_ms`, `created_at` |
| 3.5 | **Attempt recording** | After every delivery attempt, insert a record into `delivery_attempts` regardless of success or failure |
| 3.6 | **Success handling** | HTTP `2xx` → update job status to `delivered` |
| 3.7 | **Failure handling** | Non-2xx or network error → increment attempts, update `scheduled_at` for next retry, set status to `failed` |
| 3.8 | **Timeout control** | HTTP client with configurable timeout (default 30s). Timeout counts as a failure |
| 3.9 | **Graceful shutdown** | On `SIGINT`/`SIGTERM`: stop dispatcher, wait for in-flight workers to finish (with timeout), then exit |
| 3.10 | **Worker process** | Separate `cmd/worker/main.go` binary that runs the dispatcher + worker pool |

### Delivery Payload Format

```json
// POST to subscription URL
// Headers:
//   Content-Type: application/json
//   X-HookFlow-Event-ID: evt_abc123
//   X-HookFlow-Event-Type: order.created
//   X-HookFlow-Delivery-ID: dlv_xyz789
//   X-HookFlow-Timestamp: 1699999999

{
    "event_id": "evt_abc123",
    "event_type": "order.created",
    "data": {
        "order_id": "ORD101",
        "amount": 2500,
        "customer_id": "C101"
    },
    "timestamp": "2026-11-11T22:00:00Z"
}
```

### Database Schema (Phase 3)

```sql
CREATE TABLE delivery_attempts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id          UUID NOT NULL REFERENCES delivery_jobs(id),
    attempt_number  INTEGER NOT NULL,
    status_code     INTEGER,                  -- HTTP status code (null if network error)
    response_body   TEXT,                     -- first 1KB of response
    error           TEXT,                     -- error message if failed
    latency_ms      INTEGER NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_delivery_attempts_job ON delivery_attempts(job_id);
```

### Key Go Concepts Practiced
- **Goroutines** and **channels** for worker pool
- `sync.WaitGroup` for coordinating shutdown
- `SELECT ... FOR UPDATE SKIP LOCKED` for safe job claiming
- `context.WithTimeout` for HTTP request deadlines
- Separate binary processes (API vs Worker)

### Architecture Diagram (Phase 3)

```
                    ┌─────────────────┐
                    │   PostgreSQL    │
                    │  delivery_jobs  │
                    │  status=pending │
                    └────────┬────────┘
                             │
                    ┌────────▼────────┐
                    │   Dispatcher    │
                    │  (poll loop)    │
                    │  SELECT...FOR   │
                    │  UPDATE SKIP    │
                    │  LOCKED         │
                    └────────┬────────┘
                             │
                      jobs channel
                             │
              ┌──────────────┼──────────────┐
              ▼              ▼              ▼
         ┌─────────┐   ┌─────────┐   ┌─────────┐
         │ Worker 1 │   │ Worker 2 │   │ Worker N │
         │  POST →  │   │  POST →  │   │  POST →  │
         └─────────┘   └─────────┘   └─────────┘
```

---

## Phase 4 — Retry Engine & Failure Recovery
> **Goal**: Failed deliveries are automatically retried with exponential backoff + jitter. Exhausted jobs are marked and can be inspected.

### Features

| # | Feature | Description |
|---|---------|-------------|
| 4.1 | **Exponential backoff** | Retry delays: `base * 2^attempt` — e.g., 10s, 20s, 40s, 80s, 160s |
| 4.2 | **Jitter** | Add random jitter (±20%) to prevent thundering herd |
| 4.3 | **Max attempts** | Default 5, configurable per subscription. After exhaustion → status = `exhausted` |
| 4.4 | **Scheduled retry** | On failure, update `scheduled_at = NOW() + backoff_duration`. Dispatcher naturally picks it up later |
| 4.5 | **Attempt history endpoint** | `GET /api/v1/deliveries/{id}/attempts` — show all attempts with status codes, errors, latency |
| 4.6 | **Dead letter tracking** | Mark exhausted jobs. Query: `GET /api/v1/deliveries?status=exhausted` |
| 4.7 | **Crash recovery** | On worker startup, find jobs with `status = 'processing'` older than 5 minutes → reset to `pending`. This handles jobs that were claimed but never completed due to crash |
| 4.8 | **Configurable retry policy** | Allow subscriptions to override `max_attempts` and `backoff_multiplier` |

### Backoff Schedule (defaults)

```
Attempt 1: failed   → retry after ~10s
Attempt 2: failed   → retry after ~20s
Attempt 3: failed   → retry after ~40s
Attempt 4: failed   → retry after ~80s
Attempt 5: failed   → status = exhausted (no more retries)
```

### API Endpoints (Phase 4)

```
GET /api/v1/deliveries/{id}           Get delivery job details
GET /api/v1/deliveries/{id}/attempts  List attempts for a delivery
GET /api/v1/deliveries?status=exhausted  List exhausted deliveries
```

### Key Go Concepts Practiced
- `math/rand` for jitter
- `time.Duration` arithmetic
- Stale job detection & recovery
- Designing for crash safety

---

## Phase 5 — Authentication & Webhook Signatures
> **Goal**: Secure the API with API key authentication. Sign outgoing webhooks with HMAC-SHA256 so receivers can verify authenticity.

### Features

| # | Feature | Description |
|---|---------|-------------|
| 5.1 | **API key model & table** | `api_keys` table: `id`, `key_hash`, `name`, `is_active`, `created_at` |
| 5.2 | **API key generation** | `POST /api/v1/auth/keys` — generate a random API key, store the **SHA-256 hash** (never store the raw key). Return the raw key **once** |
| 5.3 | **Auth middleware** | Extract `Authorization: Bearer <key>` header → hash it → look up in `api_keys` → reject if not found or inactive |
| 5.4 | **HMAC-SHA256 webhook signatures** | When delivering, compute `HMAC-SHA256(subscription.secret, timestamp + "." + body)` → add as `X-HookFlow-Signature` header |
| 5.5 | **Signature verification docs** | Document how receivers verify: re-compute HMAC with their secret, compare with header, reject if mismatch or timestamp too old |
| 5.6 | **Timestamp protection** | Include `X-HookFlow-Timestamp` header. Receivers should reject requests where timestamp is older than 5 minutes (replay attack protection) |
| 5.7 | **Key rotation** | `PUT /api/v1/subscriptions/{id}/secret` — regenerate the subscription secret |

### Webhook Signature Flow

```
┌──────────────────────────────────────────────────────────────┐
│                    HookFlow (Sender)                         │
│                                                              │
│  1. timestamp = current_unix_timestamp                       │
│  2. payload  = timestamp + "." + json_body                   │
│  3. signature = HMAC-SHA256(subscription.secret, payload)    │
│  4. Send POST with headers:                                  │
│       X-HookFlow-Signature: sha256=<signature>               │
│       X-HookFlow-Timestamp: <timestamp>                      │
└──────────────────────────────┬───────────────────────────────┘
                               │
                               ▼
┌──────────────────────────────────────────────────────────────┐
│                   Receiver (Subscriber)                      │
│                                                              │
│  1. Extract timestamp and signature from headers             │
│  2. Reject if timestamp older than 5 minutes                 │
│  3. payload = timestamp + "." + raw_body                     │
│  4. expected = HMAC-SHA256(my_secret, payload)               │
│  5. Compare expected == received signature                   │
│  6. Accept only if match                                     │
└──────────────────────────────────────────────────────────────┘
```

### Database Schema (Phase 5)

```sql
CREATE TABLE api_keys (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key_hash   VARCHAR(64) NOT NULL UNIQUE,   -- SHA-256 hex
    name       VARCHAR(255) NOT NULL,
    is_active  BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### Key Go Concepts Practiced
- `crypto/hmac`, `crypto/sha256` for signing
- `crypto/rand` for secure key generation
- Middleware pattern for authentication
- Constant-time comparison (`hmac.Equal`) to prevent timing attacks

---

## Phase 6 — Replay, Rate Limiting & SSRF Protection
> **Goal**: Allow manual replay of failed deliveries, add per-destination rate limiting, and protect against SSRF attacks.

### Features

| # | Feature | Description |
|---|---------|-------------|
| 6.1 | **Replay endpoint** | `POST /api/v1/deliveries/{id}/replay` — reset an `exhausted` or `failed` job back to `pending` with `attempts = 0` |
| 6.2 | **Bulk replay** | `POST /api/v1/events/{id}/replay` — replay all failed deliveries for a specific event |
| 6.3 | **Per-destination rate limiter** | Token bucket algorithm: limit to N requests/second per unique destination host. Configurable per subscription |
| 6.4 | **Rate limit backpressure** | If rate limited, reschedule the job for later instead of dropping it |
| 6.5 | **SSRF protection** | Block delivery to private IPs (`127.0.0.1`, `10.x.x.x`, `192.168.x.x`, `169.254.x.x`), loopback, and metadata endpoints |
| 6.6 | **DNS rebinding protection** | Resolve DNS before connecting, check the resolved IP against the blocklist |
| 6.7 | **API rate limiting** | Limit incoming API requests: e.g., 100 requests/minute per API key using sliding window |
| 6.8 | **Subscription validation webhook** | On subscription creation, send a `ping` event to the URL. Only activate subscription if it responds `200` |

### API Endpoints (Phase 6)

```
POST /api/v1/deliveries/{id}/replay       Replay a single delivery
POST /api/v1/events/{id}/replay           Replay all failed deliveries for event
POST /api/v1/subscriptions/{id}/ping      Send test ping to subscription URL
```

### Key Go Concepts Practiced
- Token bucket / sliding window rate limiting
- `net.Dial` custom dialer for SSRF protection
- `net.IP` parsing and private range detection
- HTTP client with custom `Transport`

---

## Phase 7 — Observability, Testing & Docker
> **Goal**: Add Prometheus metrics, structured logging, comprehensive tests, and containerize everything with Docker Compose.

### Features

| # | Feature | Description |
|---|---------|-------------|
| 7.1 | **Prometheus metrics** | Expose `/metrics` endpoint. Track: events received, deliveries attempted/succeeded/failed, delivery latency histogram, active workers, queue depth |
| 7.2 | **Structured logging** | Use `slog` (Go 1.21+) with JSON output. Include request IDs, event IDs, job IDs in log context |
| 7.3 | **Request ID middleware** | Generate UUID per request, pass through context, include in all logs and responses |
| 7.4 | **Unit tests** | Test all repository methods, service logic, backoff calculation, HMAC signing, URL validation |
| 7.5 | **Integration tests** | Test full flow: publish event → job created → delivery attempted → status updated. Use `httptest.Server` as mock webhook receiver |
| 7.6 | **Dockerfile** | Multi-stage build: build in `golang:1.21-alpine`, run in `alpine:3.18`. Separate images for API and worker |
| 7.7 | **Docker Compose** | Full stack: API, Worker, PostgreSQL, Prometheus, Grafana. Single `docker-compose up` to run everything |
| 7.8 | **Grafana dashboard** | Pre-built dashboard showing: throughput, success rate, retry rate, latency percentiles, queue depth |
| 7.9 | **Makefile targets** | `make run-api`, `make run-worker`, `make test`, `make docker-up`, `make migrate`, `make lint` |

### Prometheus Metrics

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `hookflow_events_total` | Counter | `event_type` | Total events received |
| `hookflow_deliveries_total` | Counter | `status`, `event_type` | Delivery outcomes |
| `hookflow_delivery_duration_seconds` | Histogram | `status` | Delivery latency |
| `hookflow_delivery_attempts_total` | Counter | `attempt_number` | Attempts by number |
| `hookflow_queue_depth` | Gauge | `status` | Jobs by status |
| `hookflow_workers_active` | Gauge | — | Currently busy workers |

### Docker Compose Services

```yaml
services:
  postgres:      # PostgreSQL 15
  api:           # HookFlow API server
  worker:        # HookFlow delivery workers
  prometheus:    # Metrics scraping
  grafana:       # Dashboards
```

### Key Go Concepts Practiced
- `slog` structured logging
- Prometheus client library
- `testing` package, table-driven tests
- `httptest.Server` for mock HTTP servers
- Multi-stage Docker builds
- Docker Compose orchestration

---

## Phase 8 — Load Testing, Polish & Documentation
> **Goal**: Validate the system under load, handle edge cases, write documentation, and prepare for portfolio/interview presentation.

### Features

| # | Feature | Description |
|---|---------|-------------|
| 8.1 | **Load test script** | Use `k6` or `vegeta` to simulate: 1000 events/second, 50 subscriptions, measure delivery latency |
| 8.2 | **Performance tuning** | Based on load test results: tune worker count, batch size, connection pool size, poll interval |
| 8.3 | **Event pagination** | Cursor-based pagination for all list endpoints (not offset-based) |
| 8.4 | **Cleanup job** | Background job that archives/deletes delivered jobs older than N days |
| 8.5 | **API documentation** | Complete REST API docs with request/response examples for every endpoint |
| 8.6 | **README** | Architecture diagram, setup instructions, configuration reference, API overview |
| 8.7 | **Example receiver** | A small Go HTTP server that receives webhooks, verifies signatures, and logs them — for demo purposes |
| 8.8 | **Interview preparation** | Document design decisions, trade-offs, and "what I would do differently" |

---

## Complete API Reference (All Phases)

```
# Health
GET    /health                                Health check

# Auth (Phase 5)
POST   /api/v1/auth/keys                     Create API key

# Events (Phase 1)
POST   /api/v1/events                        Publish event
GET    /api/v1/events                        List events
GET    /api/v1/events/{id}                   Get event

# Subscriptions (Phase 2)
POST   /api/v1/subscriptions                 Create subscription
GET    /api/v1/subscriptions                 List subscriptions
GET    /api/v1/subscriptions/{id}            Get subscription
PUT    /api/v1/subscriptions/{id}            Update subscription
DELETE /api/v1/subscriptions/{id}            Deactivate subscription
PUT    /api/v1/subscriptions/{id}/secret     Rotate secret (Phase 5)
POST   /api/v1/subscriptions/{id}/ping       Test ping (Phase 6)

# Deliveries (Phase 2-4)
GET    /api/v1/events/{id}/deliveries        List deliveries for event
GET    /api/v1/deliveries/{id}               Get delivery details
GET    /api/v1/deliveries/{id}/attempts      List delivery attempts
GET    /api/v1/deliveries?status=exhausted   Filter deliveries

# Replay (Phase 6)
POST   /api/v1/deliveries/{id}/replay        Replay single delivery
POST   /api/v1/events/{id}/replay            Replay all failed for event

# Metrics (Phase 7)
GET    /metrics                               Prometheus metrics
```

---

## Phase Summary & Complexity

| Phase | Name | Focus Area | Complexity | Estimated Days |
|-------|------|------------|------------|----------------|
| **1** | Foundation & Event Ingestion | HTTP server, PostgreSQL, event CRUD | ⭐⭐ | 3–4 days |
| **2** | Subscriptions & Routing | CRUD, transactions, job fan-out | ⭐⭐ | 3–4 days |
| **3** | Delivery Engine & Workers | Goroutines, channels, job claiming | ⭐⭐⭐ | 4–5 days |
| **4** | Retry Engine | Backoff, jitter, crash recovery | ⭐⭐⭐ | 3–4 days |
| **5** | Auth & Signatures | API keys, HMAC-SHA256, security | ⭐⭐⭐ | 3–4 days |
| **6** | Replay, Rate Limit, SSRF | Advanced features, safety | ⭐⭐⭐⭐ | 4–5 days |
| **7** | Observability & Docker | Prometheus, testing, containers | ⭐⭐⭐ | 4–5 days |
| **8** | Load Testing & Docs | Performance, polish, docs | ⭐⭐ | 3–4 days |

**Total estimated**: ~27–35 days

---

## What Makes This Interview-Worthy

> [!IMPORTANT]
> The three levels of success:

| Level | Description |
|-------|-------------|
| **Working** | Events published → subscribers receive HTTP POSTs |
| **Strong** | Auth, retries, delivery history, crash recovery, idempotency |
| **Interview-Ready** | Failure recovery demo, design decision docs, test coverage, load test results, Grafana dashboards |

### Key Talking Points for Interviews

1. **Why PostgreSQL as a job queue?** — `SELECT FOR UPDATE SKIP LOCKED` gives you a durable, transactional job queue without adding Kafka/Redis complexity. You can explain when you'd upgrade.

2. **Why separate API and Worker processes?** — Independent scaling. API handles bursty ingestion. Workers scale based on delivery throughput.

3. **Why at-least-once, not exactly-once?** — Exactly-once across network boundaries is impossible without receiver cooperation. HookFlow guarantees delivery; receivers implement idempotency.

4. **How do you handle thundering herd?** — Jitter in retry backoff prevents all failed jobs from retrying simultaneously.

5. **How do you prevent SSRF?** — Custom `net.Dialer` that resolves DNS first, checks the resolved IP against a blocklist before connecting.

---

> [!TIP]
> **Recommended approach**: Complete each phase fully before moving to the next. Each phase builds on the previous one, and having a working system at every phase means you always have something demonstrable.
