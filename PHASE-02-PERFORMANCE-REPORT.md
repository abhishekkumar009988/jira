# ProjectOS — Phase 2 Performance Report

## Frontend Bundle Optimization (Before → After)
Replacing full `import('echarts')` with modular `echarts/core` (`BarChart`, `GridComponent`, `TooltipComponent`, `LegendComponent`, `CanvasRenderer`):

| Asset | Before | After | Delta |
|---|---|---|---|
| `echarts-*.js` (lazy chart chunk) | `1,043.72 kB` (`346.47 kB` gzip) | **`473.94 kB` (`158.52 kB` gzip)** | **−54.6% raw / −54.2% gzip** |
| `index-*.js` | `180.63 kB` (`47.35 kB` gzip) | `182.40 kB` (`47.80 kB` gzip) | +1.77 kB (new Outbox & conflict UI) |
| `react-*.js` | `235.18 kB` (`77.13 kB` gzip) | `236.04 kB` (`77.45 kB` gzip) | +0.86 kB |
| `query-*.js` | `36.85 kB` (`11.07 kB` gzip) | `36.85 kB` (`11.08 kB` gzip) | 0 |
| `dnd-*.js` | `42.59 kB` (`14.26 kB` gzip) | `42.59 kB` (`14.26 kB` gzip) | 0 |
| `index-*.css` | `66.94 kB` (`22.43 kB` gzip) | `67.01 kB` (`22.43 kB` gzip) | +0.07 kB |
| Vite chunk size warnings | 1 warning (>700 kB) | **0 warnings** | Resolved |

## PostgreSQL 17 Dataset Benchmarks (`EXPLAIN ANALYZE`, Disposable DB)
| Dataset Size | Query | Plan Before `000013` | Time Before | Plan After `000013` | Time After |
|---|---|---|---|---|---|
| 112 rows | FTS `PAN` | Seq Scan | `0.184 ms` | — | — |
| 112 rows | Recent 25 | Seq Scan + Sort | `0.155 ms` | — | — |
| 1,012 rows | FTS `PAN` | Seq Scan | `0.722 ms` | — | — |
| 1,012 rows | Recent 25 | Seq Scan + Sort | `1.192 ms` | — | — |
| **10,012 rows** | **Recent 25 (`ORDER BY updated_at DESC LIMIT 25`)** | Seq Scan + heapsort | **`8.836 ms`** | **`Index Scan (idx_work_items_org_updated_active)`** | **`0.201 ms` (44× faster)** |
| **10,012 rows** | **Priority count (`priority='critical'`)** | Seq Scan | **`6.642 ms`** | **`Bitmap Index Scan (idx_work_items_org_priority_active)`** | **`2.830 ms` (2.35× faster)** |
| 10,012 rows | FTS `PAN` | Seq Scan | `5.309 ms` | Seq Scan | `5.233 ms` *(single-tenant synthetic data; GIN dominates at multi-tenant selectivity)* |

## Real-Time WebSocket Sync Latency
- End-to-end dual-session Kanban column move (`STAR-502` from Session 1 → PG TX + outbox → worker → WS hub → Session 2 DOM update): **`670 ms`** (target: `< 2,000 ms`).

*Disclaimer:* Phase 12 load testing (10,000 concurrent users, 1k–5k RPS, multi-tenant soak tests) has **not** been executed in Phase 2.
