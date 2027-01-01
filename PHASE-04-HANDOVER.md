# ProjectOS — Phase 4 Handover (Task Management, Boards & Recovery)

**Baseline Locked:** Phase 3 RC3 (`ProjectOS-Phase-03-Complete-RC3.zip` — `856,289 bytes`, SHA-256 `0021D01DDB25EA4C35AF708BFF8CF109695B13BB538D35A5D51B82FF55747B8A`, preserved unchanged as recovery point).  
**Phase 4 Status:** **NOT STARTED** (`phase_4_allowed: false`, `phase_4_started: false`). Awaiting complete Phase 4 master specification and explicit authorization.  
**Production Readiness:** **`false`**

## Foundation Preserved from Phase 3 RC3
- **19 additive migration pairs (`000001..000019`, `38` SQL files)**, `67` PostgreSQL 17 tables, **`41` `FORCE ROW LEVEL SECURITY` tables** under non-superuser `projectos_app`, immutable triggers on `audit_logs` & `authentication_events`.
- **6-container Docker Compose stack** (`postgres:17-alpine`, `redis:7-alpine`, `ai-service`, `api`, `worker`, `web`).
- **Cross-process realtime fanout**: PostgreSQL transactional outbox → `cmd/server` or `cmd/worker` → Redis Pub/Sub (`projectos:v1:realtime:events`) → all subscribed API hubs → authorized WebSocket clients (`30/30` live Docker stress pass, `0` misses, `0` duplicates, median `315 ms`, avg `435 ms`).
- **Rate limiting**: Dual NAT-safe limiter (`60/min` strict per-IP auth, `1,200/min` per-user business API, `5,000/min` IP ceiling, `/api/v1/realtime` exempted from REST bucket).
- **Auth, Org, RBAC & Audit**: Argon2id, email verify/change, password reset/change, TOTP MFA + recovery codes, WebAuthn passkeys (CDP virtual CTAP2 verified), OAuth2 PKCE adapters, 20 email templates, 21 RBAC templates, 39 permissions, 306 grants, custom roles (anti-escalation), Employee Details, Task Reassignment, Departments, Teams, Field Permissions, Project Roles, Onboarding.
- **Verification**: Linux `go test -race -p=1 -count=1 ./...` (`9/9` packages, `0` races), `pnpm build` (`2,279` modules), Vitest (`11/11`), Python AI `pytest` (`6/6`), Playwright 39-slot matrix (`36` passed, `2` intentional skips, `1` mobile timeout passed on targeted re-run).

## Regression Follow-Up (Recorded)
- **`mobile smoke.spec.ts:71`**: Timed out once at `45s` during end-of-matrix CPU contention in the full 39-slot run; passed cleanly on targeted re-run (`3/3` mobile smoke, `12.2s` for test #39). Track as a Phase 4 mobile/CI performance stability follow-up.

## Preserved Pending External Dependencies
- Live Google, Microsoft, and GitHub OAuth credentials (`EXTERNAL_CREDENTIAL_REQUIRED`)
- External SMTP server credentials (`EXTERNAL_CREDENTIAL_REQUIRED`; `LocalCaptureSender` verified & blocked `403` in prod)
- Physical FIDO2 / Touch ID / Windows Hello WebAuthn device check (`IMPLEMENTED_NOT_VERIFIED`)
- Remote GitHub Actions CI run (`NOT_RUN`)
- Production hardening (TLS termination, WAF, KMS/vault, external pentest, Phase 12 load testing)

## Phase 4 Priorities (Do Not Implement Until Authorized)
1. Soft-deleted project & work item Recycle Bin (`JRACLOUD-36415`, `JRACLOUD-30430`) with parent/child restore.
2. Ranked backlog grooming, sprint planning, sprint estimate history (`JRACLOUD-90470`), burndown/velocity.
3. Bulk task transitions/updates with transactional audit logs.
4. Persistent TipTap rich-text project documentation & milestones.
5. Enforce configurable `field_permissions` dynamically across work-item DTO projections, search, and exports.
