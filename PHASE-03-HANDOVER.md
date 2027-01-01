# ProjectOS — Phase 3 Handover (Authentication, Organizations & Tenant Isolation)

**Phase 3 has NOT been started.** This document summarizes the exact handoff from Phase 2 (`v0.2.0`).

## Verified Foundation Handed Over
- Full runnable monorepo (`apps/web`, `apps/api`, `services/ai`, `packages/*`, `database/*`, `scripts/*`).
- 36-table PostgreSQL 17 schema (`13` migrations, `87` indexes, `15` triggers, `81` FKs) with 44× optimized 10k-row listing index.
- 38 REST & WebSocket endpoints documented in `docs/api/openapi.yaml`.
- React 18 strict TypeScript web app (`53` explicit routes, `0` broken routes, modular ECharts `473.94 kB`, 20 real screenshots verified, `9/9`+`10/10` Playwright tests passed, `670 ms` live dual-session WS sync).
- Safe Windows scripts (`CHECK_ENVIRONMENT.ps1`, `SETUP_WINDOWS.ps1`, `START_PROJECT.ps1`, `STOP_PROJECT.ps1`, `RUN_TESTS.ps1`, `BACKUP_DEV_DATABASE.ps1`, `RESTORE_TEST_DATABASE.ps1`, `.bat` launchers).

## Required Phase 3 Implementation Tasks
1. Add `identities`, `sessions`, `devices`, and `invitations` migrations (never modify `000001..000013`).
2. Replace `middleware.DevIdentity` with real session/OIDC authentication middleware while keeping fail-closed defaults.
3. Implement email/password + Argon2id, email verification, MFA/TOTP, passkeys (WebAuthn), and Google/Microsoft/GitHub OAuth wired to `/login`.
4. Enable PostgreSQL Row-Level Security (`ALTER TABLE ... ENABLE ROW LEVEL SECURITY`) with per-tx `SET LOCAL app.current_org_id`.
5. Enforce DB-backed `role_permissions` RBAC and field-level permissions in `services/`.
6. Build strict server-side `client` DTO projections so internal comments/logs/metadata are never transmitted to client sessions.
7. Emit immutable `audit_logs` records for all auth, role, permission, and org-management events.
