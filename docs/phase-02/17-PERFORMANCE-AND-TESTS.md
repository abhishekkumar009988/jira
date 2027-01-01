# ProjectOS — Phase 2 Performance & Test Verification Report

**Measured Date:** 2027-01-01  
**Environment:** Windows (local), Node v26.15.1, Go 1.27.5, PostgreSQL 17.12 (`127.0.0.1:5433`), Python 3.14.10 (`uv` venv)

## Automated Test Suites (Actual Runs)

| Suite | Command | Result |
|---|---|---|
| WCAG 2.2 AA Contrast Check | `node packages/design-tokens/scripts/check-contrast.mjs` | **29 / 29 PASS** |
| `@projectos/api-client` Vitest | `pnpm --filter @projectos/api-client test` | **3 / 3 PASS** (13 ms) |
| `@projectos/web` Vitest + RTL | `pnpm --filter @projectos/web test` | **4 / 4 PASS** (111 ms) |
| Go Unit Tests (`configuration`, `validation`) | `go test -v ./...` | **4 / 4 PASS** |
| Go Live PG17 Integration (`repositories`) | `TEST_DATABASE_URL=... go test -v ./...` | **PASS** (0.90 s) — concurrent `project_counters`, 409 optimistic lock, cycle trigger, cross-tenant block, FTS search |
| Python AI Service (`pytest`) | `.venv\Scripts\python.exe -m pytest -v` | **4 / 4 PASS** (0.84 s) |
| PG17 Migrations (`up` → `down` → `up` → `seed`) | `go run ./cmd/migrate ...` | **12 / 12 PASS** (rollback verified on `000012`) |
| Live HTTP API Smoke (`:8090` & `:8091`) | PowerShell `Invoke-RestMethod` | **PASS** (DB latency 0.506 ms, cross-org 403, PAN/email redaction verified) |
| Playwright E2E Spec Files | `tests/e2e/smoke.spec.ts` | Authored; browser visual verification run via Chrome subagent |

## Measured Frontend Production Bundle (`apps/web/dist`)
| Chunk | Raw Size | Gzip Size | Notes |
|---|---|---|---|
| `index.html` | 0.74 kB | 0.42 kB | SPA entry |
| `index-*.css` | 66.94 kB | 22.43 kB | Tailwind + tokens + font CSS |
| `index-*.js` | 180.63 kB | 47.35 kB | Shell, nav, shared UI |
| `react-*.js` | 235.18 kB | 77.13 kB | React, React DOM, Router |
| `query-*.js` | 36.85 kB | 11.07 kB | TanStack Query / Table / Virtual |
| `dnd-*.js` | 42.59 kB | 14.26 kB | dnd-kit core/sortable |
| Route chunks (14 lazy pages) | 1.19–11.10 kB | 0.61–3.67 kB | Code-split per route |
| `echarts-*.js` | 1,043.72 kB | 346.47 kB | **Dynamically imported only on `/` charts** |

*Target Note:* Performance targets from Phase 1 (LCP <= 2.5s, 10k concurrent users, 1k–5k RPS) are long-term Phase 12 load-testing targets — NOT claimed as verified in Phase 2.

## Measured PostgreSQL 17 Query Plans (12 Seeded Items)
- FTS (`PAN`): `Index Scan using idx_work_items_org_owner` — **0.120 ms** execution time.
- Recent work items (`LIMIT 20`): `Index Scan` — **0.079 ms** execution time.
