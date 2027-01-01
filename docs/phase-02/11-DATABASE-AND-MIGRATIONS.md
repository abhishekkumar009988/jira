# 11 — Database Schema & Migrations (PostgreSQL 17)

**Status:** Migrated, Rollback-Tested & Seeded on PostgreSQL 17.12

## Ordered Migrations (`database/migrations/`)
| Version | File | Tables / Objects Created |
|---|---|---|
| `000001` | `create_identity_foundation` | `pgcrypto`, `pg_trgm`, `set_updated_at()`, `organizations`, `users`, `roles`, `permissions`, `role_permissions` |
| `000002` | `create_organization_memberships` | `memberships`, `teams`, `team_members` |
| `000003` | `create_workflows` | `workflows`, `statuses`, `transitions` |
| `000004` | `create_projects` | `projects`, `project_members`, `project_counters` |
| `000005` | `create_work_items` | `work_types`, `work_items` (with stored `search_vector` & `prevent_work_item_cycle()` trigger), `work_item_assignments` |
| `000006` | `create_boards` | `boards`, `board_columns`, `column_statuses` |
| `000007` | `create_collaboration` | `labels`, `work_item_labels`, `comments`, `work_item_links` |
| `000008` | `create_history_and_audit` | `status_history`, `work_item_revisions`, `activity_logs`, `audit_logs` |
| `000009` | `create_notifications` | `notifications`, `notification_preferences` |
| `000010` | `create_outbox` | `outbox_events`, `processed_events`, `idempotency_keys` |
| `000011` | `create_indexes` | Partial active-row B-tree indexes, GIN FTS & `pg_trgm` indexes, unread notification & pending outbox indexes |
| `000012` | `create_user_preferences` | `user_preferences`, `saved_views` |

Total core tables created: **35** (plus `schema_migrations` ledger).

## Key Integrity Invariants
- **Tenant Isolation**: Composite foreign keys `(organization_id, id)` prevent cross-organization links across projects, workflows, statuses, work items, boards, comments, and labels.
- **Concurrency-Safe Keys**: `project_counters` uses atomic `INSERT ... ON CONFLICT (project_id) DO UPDATE SET last_number = last_number + 1 RETURNING last_number` — verified with 5 concurrent goroutines producing zero duplicate keys.
- **Optimistic Locking**: `version` integer incremented on every update; stale versions return `409 VERSION_CONFLICT` with the current version metadata.
- **Cycle Prevention**: `prevent_work_item_cycle()` recursive CTE trigger blocks self-parenting and arbitrary-depth ancestor cycles (`ERRCODE 23514`).
- **Soft Deletion**: Core entities retain `deleted_at` and `deleted_by` columns; active-row partial indexes exclude soft-deleted rows.

## Measured Query Plans (Seeded Dev DB, 12 items)
- Full-text search (`PAN`): `Index Scan`, execution time **0.120 ms**.
- Active work items ordered by `updated_at DESC LIMIT 20`: `Index Scan`, execution time **0.079 ms**.
*(Note: Representative benchmark timings at 10k/100k rows belong to Phase 12 load testing; generator `--count=N` is ready in `cmd/migrate seed`.)*

## Rollback / Forward-Fix Strategy
- Development rollback verified: `migrate down` cleanly reverted `000012_create_user_preferences`, and `migrate up` cleanly re-applied it.
- Production policy: prefer forward-fix additive migrations; `cmd/migrate down` explicitly refuses to run when `APP_ENV` is `staging` or `production`.
