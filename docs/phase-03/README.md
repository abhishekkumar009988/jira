# ProjectOS — Phase 3 Documentation (Authentication, Organizations & Tenant Isolation)

## Delivered Scope
- **Migrations (`000014..000017`, additive over `000001..000013`)**: 67 total PostgreSQL 17 tables, 21 RBAC system role templates, 39 granular permissions, 28 `FORCE ROW LEVEL SECURITY` tables under non-superuser `projectos_app` (`NOBYPASSRLS`), and immutable triggers protecting `audit_logs` & `authentication_events`.
- **Backend Packages (`apps/api/internal/`)**:
  - `security/`: Argon2id (`64 MiB, t=3, p=2`, 15–128 char passphrases, common-password blocklist, constant-time verify), AES-256-GCM secret encryption, SHA-256 token digests, CSPRNG recovery codes, log redactor.
  - `email/`: Provider-independent `Sender` interface, `LocalCaptureSender`, `SMTPSender`, and **20 responsive HTML + plain-text email templates**.
  - `auth/`: Registration (anti-enumeration), POST-only email verification (link + 6-digit code, 24h expiry, 60s cooldown, 5 attempts), login (progressive throttling, remember-me, new-device alerts), forgot/reset/change password, TOTP MFA (`pquerna/otp`, replay-protected, 10 hashed recovery codes), WebAuthn passkeys (`go-webauthn/webauthn`), Google/Microsoft/GitHub OAuth 2.0 + PKCE S256 adapters, session/device management, login history.
  - `org/`: Multi-org creation & switching, 8-step onboarding, org settings & MFA policy, departments, teams, employee directory, invitations, CSV bulk dry-run preview (200 rows max), suspend/reactivate/offboard (clears open task assignments & kills WS/sessions), ownership transfer, 21 RBAC templates + custom role builder (anti-escalation guard), audit logs, dev-only mail capture viewer.
  - `middleware/auth.go`: Server-managed `HttpOnly` cookie session middleware + `X-CSRF-Token` validation on mutations + automatic client/guest expiry + DB-backed permission hydration (strictly fails closed outside dev/test).
  - `realtime/hub.go`: Role-filtered WS broadcasts (internal comments never delivered to `client`/`guest`) + forced `RevokeSession` / `RevokeUser`.
- **Frontend (`apps/web/src/pages/phase3/`)**: All **35** Phase 3 UI pages + Audit Logs + Local Dev Mail Capture viewer wired into React Router and sidebar navigation.
