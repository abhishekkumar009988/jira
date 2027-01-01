# ProjectOS — Security & PostgreSQL RLS Guide (Phase 3)

## Tenant Isolation Guarantees
1. **Non-Superuser App Role**: `projectos_app` is created with `NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS`.
2. **FORCE ROW LEVEL SECURITY**: Enabled and forced on 28 tenant-scoped tables (`projects`, `work_items`, `boards`, `comments`, `departments`, `employee_profiles`, `organization_invitations`, `audit_logs`, etc.) using `organization_id = app_current_org_id()`.
3. **Transaction-Local Context**: `database.WithTenantTx` executes `SET LOCAL ROLE projectos_app` and `SELECT set_config('app.current_org_id', $1, true)` inside every isolated transaction.
4. **Immutable Audit Trail**: `trg_audit_logs_immutable` and `trg_auth_events_immutable` raise exceptions on `UPDATE` or `DELETE`.
5. **External Client/Guest Projection**: `handlers.ListComments` and `realtime.Hub.Broadcast` strip internal comments (`is_internal = true`) for `client`/`guest` actors; `CreateComment` forces `is_internal = false`.
6. **Anti-Escalation RBAC**: `org.CreateCustomRole` and `org.CreateInvitation` block callers from granting permissions they do not hold or inviting roles at/above their rank.
7. **Anti-Bot Verification Links**: `VerifyEmailPage` requires an explicit button click (`POST /api/v1/auth/verify-email`). `GET` never consumes verification tokens.
