# ProjectOS — Phase 3 Security & Complete 67-Table Isolation Report

**Generated:** 2027-01-01  
**Database Engine:** PostgreSQL `17.12` (dev `127.0.0.1:5433` & Docker `postgres:17-alpine`)  
**Migrations Applied:** `18` (`000001..000018`, `36` SQL files)  
**`FORCE ROW LEVEL SECURITY` Tables:** **`41`** (verified in PG17 `pg_class`!)

## 1. Application Role Separation
- **`projectos_app`**: `NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS NOLOGIN` (used via `SET LOCAL ROLE projectos_app` inside `database.WithTenantTx`).
- **Migration role**: Separate elevated DDL role runs `cmd/migrate` only; runtime API uses `WithTenantTx` for isolated tenant transactions.
- **Pool-reuse safety**: Verified on a constrained **2-connection pool** alternating `Alpha → Beta → empty context` (`4` iterations): `SET LOCAL app.current_org_id` always resets at transaction end; empty context returns **`0` rows**!

## 2. Complete 67-Table Classification & Protection Inventory

### A. `FORCE ROW LEVEL SECURITY` Tenant-Scoped Tables (**41 tables**)
All enforce `USING (organization_id = app_current_org_id()) WITH CHECK (organization_id = app_current_org_id())` (except `roles`, which allows `SELECT` of global templates `organization_id IS NULL` OR active org, and restricts writes strictly to active org):
`activity_logs`, `audit_logs`, `board_columns`, `boards`, `client_memberships`, `column_statuses`, `comments`, `departments`, `employee_profiles`, `field_permissions`, `guest_access`, `idempotency_keys`, `labels`, `membership_roles`, `notification_preferences`, `notifications`, `onboarding_progress`, `organization_invitations`, `organization_security_policies`, `organization_settings`, `ownership_transfer_requests`, `project_counters`, `project_members`, `project_roles`, `projects`, `roles`, `saved_views`, `security_notifications`, `status_history`, `statuses`, `team_members`, `teams`, `transitions`, `user_preferences`, `work_item_assignments`, `work_item_labels`, `work_item_links`, `work_item_revisions`, `work_items`, `work_types`, `workflows`.

### B. Remaining 26 Tables (Classified & Protected by Alternative Controls)
- **Global Catalog / Reference (`3`)**: `permissions`, `role_permissions`, `project_role_permissions` — read-only catalogs referenced by RBAC engine; no tenant PII.
- **Global Organization Registry (`2`)**: `organizations` (lookup by slug/membership before org context), `memberships` (user's cross-org membership list hydrated prior to selecting active org; all queries parameterized by `user_id` + `organization_id`).
- **Global / User-Scoped Identity & Authentication (`15`)**: `users`, `email_addresses`, `user_identities`, `password_credentials`, `email_verifications`, `password_reset_challenges`, `user_devices`, `authentication_sessions`, `mfa_factors`, `mfa_challenges`, `recovery_codes`, `webauthn_credentials`, `webauthn_challenges`, `oauth_connections`, `oauth_states` — strictly owned by `internal/auth`, never exposed cross-user, zero plaintext passwords/tokens/TOTP secrets stored (Argon2id + SHA-256 digests + AES-256-GCM).
- **Nullable-Org Security/Audit Event Logs (`3`)**: `authentication_events` (`trg_auth_events_immutable`), `email_delivery_events` (dev mail capture blocked with `403` in production!), `invitation_attempts` — nullable `organization_id` supports pre-org registration/login events.
- **Operational / Worker / Migration (`3`)**: `outbox_events`, `processed_events` (background worker `FOR UPDATE SKIP LOCKED` + exact-once idempotency), `schema_migrations` (DDL migration tracking only).

## 3. Verified Security Controls
- **Argon2id** (`64 MiB, t=3, p=2`), 15–128 char Unicode passphrases, common-password blocklist, constant-time compare.
- **Email normalization** preserves dots & `+` tags (lowercase/trim only).
- **Anti-enumeration** on registration & forgot-password; **POST-only** email verification (GET never consumes tokens).
- **CSRF** double-submit cookie/header verification on all `POST/PATCH/PUT/DELETE` authenticated calls; `HttpOnly; SameSite=Lax; Secure(prod)` cookies.
- **WebAuthn Passkeys** verified end-to-end via Chromium CDP **virtual CTAP2 platform authenticator** across `desktop-chrome` (`3.9s`), `tablet` (`5.0s`), and `mobile` (`3.0s`) — Register → Sign Out All Devices → Passkey Sign In. *(Distinct from physical FIDO2/TouchID/Windows Hello hardware.)* During verification, two real configuration/persistence bugs were caught and fixed: `WEBAUTHN_RP_ID` must be a domain (`localhost`, not `127.0.0.1`), and `mfa_webauthn.go` now initializes `transports := []string{}` (non-nil) and checks PostgreSQL `23505` explicitly before returning `409 PASSKEY_EXISTS`.
- **OAuth 2.0 / PKCE S256** tested with controlled fixtures: silent email merge blocked, replayed state blocked, explicit linking allowed, last-auth-method disconnect blocked.
- **Immutable audit trail**: PostgreSQL triggers block `UPDATE` & `DELETE` on `audit_logs` and `authentication_events`.
- **RBAC anti-escalation & last-owner protection**: Verified on `CreateCustomRole`, `CreateInvitation`, `ChangeMemberRole`, and `SuspendOrOffboard`.
- **Independent multi-org safety**: Suspending user in `Alpha` leaves `Beta` membership `active`.
- **Client/Guest isolation**: REST `ListComments` strips `is_internal=true`; `CreateComment` forces `is_internal=false`; WS hub drops internal comment events for `client`/`guest` sockets.
- **Production lockdown**: Local dev mail capture returns `403` when `APP_ENV=production`; `DevIdentity` fails closed (`401`).
- **Linux Race Detector (`-race`)**: **0 data races** across all 9 tested Go packages inside `golang:1.26-alpine` with `CGO_ENABLED=1` & `gcc`.
