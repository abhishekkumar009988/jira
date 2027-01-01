# Database Seeds

Schema migrations (`database/migrations/`) are strictly separated from seed data.

Run deterministic synthetic seed data via the Go migrate CLI:

```powershell
# Default synthetic workspace (ProjectOS Demo Technologies, 5 projects, 9 roles, STAR-501..BILL-102)
cd apps/api
go run ./cmd/migrate seed

# Optional larger synthetic performance dataset (ONLY against an explicitly selected dev/perf DB)
go run ./cmd/migrate seed --count=100
go run ./cmd/migrate seed --count=1000
go run ./cmd/migrate seed --count=10000
go run ./cmd/migrate seed --count=100000
```

All seeded data is 100% synthetic. Never store real PAN, Aadhaar, payment credentials, or private employee records here.
