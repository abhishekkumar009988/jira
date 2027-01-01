# 15 — Docker & Local Development Setup

## Host Environment Observed (2027-01-01)
| Tool | Status |
|---|---|
| Node.js | `v26.15.1` |
| pnpm | `10.0.0` (installed via npm) |
| Go | `go1.27.5 windows/amd64` (installed via winget) |
| Python | `3.13.15` (system) + `3.14.10` (`uv` venv for `services/ai`) |
| PostgreSQL | `17.12` (host service on `5432` auth-protected; isolated local dev cluster initialized on `127.0.0.1:5433`) |
| Docker CLI | `29.10.2` installed — daemon unavailable because WSL2 is not installed on this Windows host |
| Redis | Not installed as a Windows service (API verified in graceful fallback mode) |

## Using Docker Compose (Linux / macOS / Windows with WSL2)
```bash
cp .env.example .env
docker compose up --build -d
docker compose exec api /app/migrate up
docker compose exec api /app/migrate seed
```

## Using Native Local Services (No Docker/WSL2 Required)
See root `README.md` for step-by-step PowerShell commands.

## Ports Used
- Web App (Vite dev): `5173` (or `4173` for built `vite preview`)
- Go API + WebSocket: `8090`
- Python AI Service: `8091`
- PostgreSQL 17 (isolated dev cluster): `5433` (Docker default: `5432`)
- Redis (Docker default): `6379`
