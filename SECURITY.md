# Security Policy (ProjectOS Phase 2)

## Reporting & Secret Hygiene
- Never commit `.env` files, private keys, API tokens, or real customer documents.
- Do not prefix backend secrets with `VITE_`.
- Sensitive identity records (PAN, Aadhaar, insurance documents) MUST remain local-only and are blocked from external AI provider submission.

## Phase 2 Security Controls Implemented
- **Fail-Closed Development Identity**: `middleware.DevIdentity` honors `X-Dev-Org-Id` / `X-Dev-User-Id` ONLY when `APP_ENV` is `development` or `testing`. In `staging`/`production`, `EnableDevIdentityHeader` is forced `false` and requests fail closed with `401`.
- **Parameterized SQL**: All Go repository queries use `pgx/v5` positional parameters (`$1`, `$2`, ...); zero string-concatenated untrusted input.
- **Tenant Integrity**: Composite foreign keys `(organization_id, id)` prevent cross-tenant linking at the PostgreSQL layer, supplemented by service-level org checks.
- **Defensive HTTP Middleware**: Request IDs, panic recovery without leaking stack traces, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`, strict CORS allowlist, 1 MiB body limit, and fixed-window IP rate limiting.
- **AI Redaction**: `services/ai/app/redaction/sanitizer.py` strips PAN, Aadhaar, Bearer tokens, API keys, passwords, emails, and Indian phone numbers before any future provider call.

## Known Pre-Production Gaps (Scheduled for Phase 3+)
- Real user authentication (MFA, passkeys, OIDC/SSO), session rotation, PostgreSQL Row-Level Security (RLS), field-level access control, and full RBAC matrix enforcement are NOT yet implemented. Do not expose this Phase 2 dev build to the public internet.
