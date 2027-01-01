# ProjectOS — Phase 2 Engineering Foundation

**Status:** Phase 2 Implemented & Locally Verified (Synthetic Development Data)  
**Version:** `0.2.0`  
**Phase 3 Ready:** Yes (real OIDC/SSO authentication, PostgreSQL RLS, and full RBAC remain cleanly scoped to Phase 3).

ProjectOS is an enterprise project management, software engineering, and business operations platform built as a clean modular monolith.

## What Actually Runs in Phase 2

| Layer | Technology | Status | Port |
|---|---|---|---|
| **Web App** | React 18, TypeScript (strict), Vite 6, Tailwind CSS, TanStack Query, dnd-kit, ECharts (lazy-loaded), Zod, Zustand, Fontsource (Inter, Noto Sans Devanagari, Noto Sans Gurmukhi, JetBrains Mono) | Built, unit-tested, live API wired | `5173` (dev) / `4173` (preview) |
| **API Backend** | Go 1.27 (`net/http`, Chi v5, `pgx/v5`, `go-redis/v9`, `coder/websocket`, `slog`) | Compiled, unit + PG17 integration tested, running | `8090` |
| **Background Worker** | Go outbox dispatcher (`FOR UPDATE SKIP LOCKED` + `processed_events` idempotency) | Compiled; runs in-process in API dev mode and as standalone `cmd/worker` | — |
| **Database** | PostgreSQL 17.12 — 12 ordered `.up.sql`/`.down.sql` migrations, 35 core tables, composite tenant FKs, cycle-prevention trigger, `pg_trgm`, `tsvector` FTS | Migrated, rolled back & re-applied, seeded deterministically | `5433` (isolated local cluster) / `5432` (Docker) |
| **Cache** | Redis 7 client with graceful fallback (30s TTL on dashboard summary, explicit invalidation on mutations) | Fallback verified; Redis server not installed on host Windows machine | `6379` (Docker) |
| **AI Service** | Python FastAPI (`services/ai`) — `AI_PROVIDER=disabled` by default, active PII redaction for PAN/Aadhaar/tokens/emails/phones | Unit tested (`pytest`: 4/4 passed), running | `8091` |

## Honest Scope Notes (No False Claims)

- **Authentication**: Phase 2 uses a **fail-closed development identity middleware** (`APP_ENV=development|testing` only). Outside dev/test it returns `401 Unauthorized` and rejects dev headers. Real email/MFA/passkey/OIDC/SSO ships in Phase 3.
- **External Integrations**: GitHub App, VS Code extension, MCP server, Slack/Teams, email delivery, and live payment/AI providers are **not connected**. Their UI pages are honestly labeled as `Preview` / `Planned` with disabled action buttons.
- **Docker**: `docker-compose.yml` and Dockerfiles are authored and ready, but Docker Desktop Linux engine cannot start on this Windows host because WSL2 is not installed (`wsl --list` reports WSL not installed). Local PostgreSQL 17 + Go + pnpm + uv verified instead.
- **Redis**: No local Windows Redis service was present; the Go API gracefully degrades to direct PostgreSQL queries when `REDIS_URL` is unset or unreachable.

## Repository Layout

```text
apps/
  web/                # React + TypeScript + Vite frontend (all 48 routes resolved)
  api/                # Go modular monolith (cmd/server, cmd/worker, cmd/migrate, internal/*)
services/
  ai/                 # Python FastAPI AI foundation (disabled provider, PII redaction)
packages/
  design-tokens/      # Single source of truth CSS tokens + WCAG 2.2 AA contrast checker
  shared-types/       # Shared TypeScript DTO interfaces
  api-client/         # Typed fetch client (abort, timeout, safe retry, request IDs)
  ui/                 # Shared class/state contract helpers
  configuration/      # Shared tsconfig base
database/
  migrations/         # 000001..000012 ordered up/down SQL migrations (35 tables)
  queries/            # sqlc config & SQL query files
  seeds/              # Seed documentation (deterministic Go seed runner)
infrastructure/       # Dockerfiles, nginx config, Prometheus scrape config
integrations/         # Phase 5/8 contract specs (github, vscode, mcp)
tests/e2e/            # Playwright desktop/tablet/mobile E2E tests
docs/                 # Phase 1 preserved docs, Phase 2 architecture/handover, OpenAPI 3.1
```

## Quick Start (Local Development)

1. **Copy environment template:**
   ```powershell
   Copy-Item .env.example .env
   ```
2. **Start PostgreSQL 17** (adjust `DATABASE_URL` to your local port/credentials).
3. **Run migrations & deterministic synthetic seed:**
   ```powershell
   cd apps/api
   $env:APP_ENV="development"
   $env:DATABASE_URL="postgres://postgres@127.0.0.1:5433/projectos_dev?sslmode=disable"
   $env:MIGRATIONS_DIR="../../database/migrations"
   go run ./cmd/migrate up
   go run ./cmd/migrate seed
   ```
4. **Start Go API server (`:8090`):**
   ```powershell
   go run ./cmd/server
   ```
5. **Start Python AI service (`:8091`, optional; provider disabled by default):**
   ```powershell
   cd ../../services/ai
   uv venv .venv
   uv pip install -e ".[dev]" --python .venv\Scripts\python.exe
   .venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8091
   ```
6. **Install & run Web App (`:5173`):**
   ```powershell
   cd ../..
   pnpm install
   pnpm dev
   ```
7. **Run Verification Suites:**
   ```powershell
   pnpm contrast:check
   pnpm build
   pnpm test
   cd apps/api && go test -v ./...
   cd ../../services/ai && .venv\Scripts\python.exe -m pytest -v
   ```

## Keyboard Shortcuts

- `Ctrl/Cmd + K` — Open global search & command palette
- `C` — Quick Create work item / project (ignored inside inputs)
- `/` — Focus search / palette (ignored inside inputs)
- `Esc` — Close topmost modal or task detail drawer

## Key Documents

- [Backend Architecture](docs/phase-02/10-BACKEND-ARCHITECTURE.md)
- [Database & Migrations](docs/phase-02/11-DATABASE-AND-MIGRATIONS.md)
- [Design System & Accessibility](docs/phase-02/12-DESIGN-SYSTEM.md)
- [Docker & Local Setup](docs/phase-02/15-DOCKER-AND-LOCAL-SETUP.md)
- [Security Foundation](docs/phase-02/18-SECURITY-FOUNDATION.md)
- [Phase 3 Handover](docs/phase-02/20-PHASE-03-HANDOVER.md)
- [OpenAPI 3.1 Specification](docs/api/openapi.yaml)
- [Progress Tracker](PHASE-02-PROGRESS.md) | [Resume State](PHASE-02-RESUME.md)
