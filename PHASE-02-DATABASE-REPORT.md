# ProjectOS — Phase 2 Database Verification Report

**Engine:** PostgreSQL `17.12` (`127.0.0.1:5433`, isolated dev cluster `%LOCALAPPDATA%\ProjectOS\pgdata`)  
**Host DB `127.0.0.1:5432`:** Untouched and unmodified.

## Live Schema Inventory (`projectos_dev`)
- **Base Tables:** `36` (`35` core tables + `schema_migrations`)
- **Indexes:** `87` (includes `000013` partial composite indexes)
- **Triggers:** `15` (including `trg_work_items_prevent_cycle` and `set_updated_at` triggers)
- **Functions:** `69` (custom PL/pgSQL + `pgcrypto` / `pg_trgm` extension functions)
- **Foreign Keys:** `81` (composite `(organization_id, id)` tenant integrity keys)
- **UNIQUE Constraints:** `31`
- **CHECK Constraints:** `314` (includes PG17 NOT NULL constraints)

## Migrations (`database/migrations/000001..000013`)
1. `000001_create_identity_foundation`
2. `000002_create_organization_memberships`
3. `000003_create_workflows`
4. `000004_create_projects`
5. `000005_create_work_items`
6. `000006_create_boards`
7. `000007_create_collaboration`
8. `000008_create_history_and_audit`
9. `000009_create_notifications`
10. `000010_create_outbox`
11. `000011_create_indexes`
12. `000012_create_user_preferences`
13. `000013_add_perf_indexes` *(added during final completion from 10k-row `EXPLAIN ANALYZE` findings)*

All migrations were applied from zero in a disposable database (`projectos_perf_verify`), reverted (`000012` down/up), re-applied cleanly, and seeded deterministically.

## Backup & Restore Evidence
- Pre-final safety backup: `C:\Users\samee\AppData\Local\ProjectOS\backups\projectos_dev_pre_final_20270101-130311.dump`
- Verified backup script output: `projectos_dev-20270101-130836.dump` (`127.3 KB`, SHA256 `BBE9256C2900D9C5DEA36EB7CF06F7231B3ED23E66383B700CC4DC2BB11B4D34`)
- Isolated restore (`projectos_restore_verify`): `projects=5`, `work_items=12`, `comments=2`, `users=9` — exact match, then dropped cleanly.

## ER Diagram
See [diagrams/database-erd.mmd](diagrams/database-erd.mmd).
