# 18 — Security Foundation (Phase 2)

## Implemented Controls
1. **Fail-Closed Dev Identity**: `DevIdentity` middleware refuses requests outside `APP_ENV=development|testing`, and `configuration.Load()` forcibly disables `ENABLE_DEV_IDENTITY_HEADER` in `staging`/`production`.
2. **Environment Validation**: `staging`/`production` reject startup without `SESSION_SECRET` >= 32 characters.
3. **Database Safety**: 100% parameterized `pgx/v5` queries; composite `(organization_id, id)` foreign keys; check constraints; cycle-prevention trigger; `migrate down` and `seed` blocked outside dev/test.
4. **Defensive HTTP Layer**: Request IDs, panic recovery masking internal errors, `nosniff`, `DENY` framing, `Referrer-Policy`, `Permissions-Policy`, strict CORS origin allowlist, 1 MiB body limit, fixed-window rate limiter.
5. **AI Data Governance**: `AI_PROVIDER=disabled` by default; `AI_LOCAL_ONLY_POLICY=true`; active regex redaction for PAN, Aadhaar, Bearer tokens, API keys, passwords, emails, and Indian phone numbers.

## Deferred to Phase 3 (Explicitly Tracked)
- Password/Passkey/MFA/OIDC/SSO authentication
- Session tokens, rotation, remote logout, device tracking
- PostgreSQL Row-Level Security (`ALTER TABLE ... ENABLE ROW LEVEL SECURITY`)
- Field-level permissions and client-only API projections
- Secret rotation and KMS integration
