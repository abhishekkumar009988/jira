# ProjectOS — OAuth 2.0 / OIDC & SMTP Configuration Guide

External OAuth providers are **honestly marked `Pending Creds` and disabled** until authorized credentials are supplied via environment variables (never hardcoded or committed):

- **Google OIDC**: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` (callback: `${APP_URL}/oauth/callback?provider=google`)
- **Microsoft Entra / Personal**: `MICROSOFT_CLIENT_ID`, `MICROSOFT_CLIENT_SECRET`, `MICROSOFT_TENANT_ID` (default `common`, callback: `${APP_URL}/oauth/callback?provider=microsoft`)
- **GitHub Login** *(minimal identity scopes `read:user user:email`, never repo write)*: `GITHUB_OAUTH_CLIENT_ID`, `GITHUB_OAUTH_CLIENT_SECRET` (callback: `${APP_URL}/oauth/callback?provider=github`)
- **SMTP Email Delivery** *(optional; defaults to `LocalCaptureSender` in dev)*: `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `SMTP_FROM`
- **Production Secrets**: `SESSION_SECRET` (min 32 chars), `DATA_ENCRYPTION_KEY` (32+ chars for AES-256-GCM TOTP/PKCE encryption), `COOKIE_SECURE=true`, `WEBAUTHN_RP_ID`, `WEBAUTHN_RP_ORIGINS`.

> **Pending External Verification**: Live Google, Microsoft, and GitHub sign-in flows require user-supplied OAuth app credentials and remain marked **PENDING_CREDENTIALS**.
