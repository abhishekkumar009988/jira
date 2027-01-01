# 10 — Backend Architecture (Go Modular Monolith)

**Status:** Implemented & Verified (Phase 2)  
**Module Path:** `github.com/projectos/api`  
**Runtime:** Go 1.27.5 (`windows/amd64`), `go 1.24` module target

## Design Choice: Modular Monolith
Rather than introducing premature microservices, Phase 2 delivers a clean modular monolith with clear internal package boundaries. Independent worker scaling is already supported via `cmd/worker` using PostgreSQL `FOR UPDATE SKIP LOCKED` over `outbox_events`.

## Dependency Direction
```text
HTTP Request
  → middleware (RequestID, Recover, SecureHeaders, CORS, StructuredLogger, BodyLimit, Timeout, RateLimit, DevIdentity)
  → handlers   (JSON decoding, query parsing, envelope responses)
  → services   (input validation, business rules, cache invalidation)
  → repositories.Repository (interface)
  → repositories.PostgresRepo (100% parameterized pgx/v5 SQL + transactions + outbox enqueue)
  → PostgreSQL 17
```

## Internal Packages (`apps/api/internal/`)
| Package | Responsibility |
|---|---|
| `configuration` | Validated env config loader; forces `EnableDevIdentityHeader=false` outside dev/test; requires 32+ char `SESSION_SECRET` in staging/prod. |
| `database` | `pgxpool` connection setup, ordered `.up.sql`/`.down.sql` migrator, deterministic synthetic seed runner with optional bulk generator (`--count=N`). |
| `cache` | `go-redis/v9` wrapper with 30s dashboard summary caching, invalidation on writes, and graceful DB fallback when Redis is absent. |
| `middleware` | Request ID propagation, panic recovery, defensive security headers, CORS allowlist, structured JSON request logging, body limits, rate limiter, fail-closed `DevIdentity`. |
| `authorization` | Context-scoped `Actor` struct and centralized role-to-capability mapping. |
| `validation` | Project key regex, priority/severity/template/status/visibility validators. |
| `errors` | Typed `AppError` with consistent JSON envelope (`error.code`, `error.message`, `error.fields`, `meta.requestId`). Never leaks raw SQL or stack traces. |
| `events` | Domain event struct and transactional `EnqueueOutbox` helper executed inside the caller's PostgreSQL transaction. |
| `workers` | `OutboxWorker` polling `outbox_events` with `FOR UPDATE SKIP LOCKED` and `processed_events` idempotency guard. |
| `realtime` | Tenant-scoped WebSocket `Hub` (`github.com/coder/websocket`) with 25s heartbeat pings and slow-consumer protection. |
| `observability` | `slog` JSON logger and Prometheus text `/metrics` handler (`projectos_http_requests_total`, cache hits/misses, WS connections, outbox count). |
| `repositories` | Domain models, repository interface, and PostgreSQL 17 implementation. |
| `services` | Application use-cases and cache invalidation. |
| `handlers` | HTTP/WebSocket handlers covering health, workspace, projects, work items, comments, boards, dashboards, search, notifications, preferences, and realtime. |

## Binaries (`apps/api/cmd/`)
- `cmd/server` — HTTP API + WebSocket hub + in-process outbox dispatcher (graceful SIGINT/SIGTERM shutdown).
- `cmd/worker` — Standalone outbox worker binary for horizontal scaling.
- `cmd/migrate` — CLI (`up`, `down`, `status`, `seed [--count=N]`). `down` and `seed` refuse to run outside `development`/`testing`.

## Verified Behavior
- `go build ./...` compiles all packages cleanly.
- `internal/configuration` unit tests verify staging/production fail-closed behavior.
- `internal/validation` unit tests verify key and enum validators.
- `internal/repositories` live PostgreSQL 17 integration test verifies concurrent key allocation, 409 optimistic locking, cycle prevention trigger, cross-tenant isolation, and FTS search.
