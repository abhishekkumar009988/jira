# Contributing to ProjectOS

## Architecture Rules
1. Follow strict backend layering: `handlers` → `services` → `repositories` (interface) → PostgreSQL implementation.
2. Never put business logic or raw SQL in HTTP handlers.
3. Never hardcode colors inside React components — use semantic tokens from `@projectos/design-tokens`.
4. Keep schema migrations (`database/migrations/*.sql`) strictly separate from development seeds.
5. Never use `MAX(number) + 1` for task keys — always allocate through `project_counters`.
6. Label unimplemented future capabilities honestly as `Preview` or `Planned`.

## Pre-Commit Verification
```powershell
pnpm contrast:check
pnpm build
pnpm test
cd apps/api; go build ./...; go test ./...
cd ../../services/ai; .venv\Scripts\python.exe -m pytest
```
