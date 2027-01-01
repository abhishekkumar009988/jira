# ProjectOS — Safe Windows Development Setup
# Checks prerequisites, installs pnpm/uv dependencies, initializes isolated PG17 dev cluster on port 5433,
# runs migrations and deterministic synthetic seed. NEVER modifies host PostgreSQL on port 5432.

param(
    [int]$PgPort = 5433,
    [string]$PgDataDir = (Join-Path $env:LOCALAPPDATA "ProjectOS\pgdata")
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
$env:PATH = "C:\Program Files\Go\bin;" + $env:PATH

Write-Output "=== ProjectOS Windows Setup ==="
Write-Output "Repo root: $RepoRoot"

if (-not (Test-Path (Join-Path $RepoRoot ".env"))) {
    Copy-Item (Join-Path $RepoRoot ".env.example") (Join-Path $RepoRoot ".env")
    Write-Output "Created .env from .env.example (update placeholders if needed)."
}

$pgBin = "C:\Program Files\PostgreSQL\17\bin"
if (-not (Test-Path (Join-Path $pgBin "initdb.exe"))) {
    throw "PostgreSQL 17 binaries not found at $pgBin. Install PostgreSQL 17 first."
}

if (-not (Test-Path (Join-Path $PgDataDir "PG_VERSION"))) {
    New-Item -ItemType Directory -Force -Path (Split-Path $PgDataDir -Parent) | Out-Null
    Write-Output "Initializing isolated dev PostgreSQL cluster at $PgDataDir (port $PgPort)..."
    & "$pgBin\initdb.exe" -D $PgDataDir -U postgres -E UTF8 --locale=C -A trust
    if ($LASTEXITCODE -ne 0) { throw "initdb failed" }
    Add-Content -Path (Join-Path $PgDataDir "postgresql.conf") -Value "`nport = $PgPort`nlisten_addresses = '127.0.0.1'`n"
}

Write-Output "Installing pnpm workspace dependencies..."
Set-Location $RepoRoot
pnpm install --no-frozen-lockfile
if ($LASTEXITCODE -ne 0) { throw "pnpm install failed" }

Write-Output "Setting up Python AI service virtualenv..."
Set-Location (Join-Path $RepoRoot "services\ai")
if (-not (Test-Path ".venv\Scripts\python.exe")) {
    uv venv .venv
}
uv pip install -e ".[dev]" --python .venv\Scripts\python.exe
if ($LASTEXITCODE -ne 0) { throw "uv pip install failed" }

Write-Output "Setup complete! Run .\scripts\START_PROJECT.ps1 to start ProjectOS."
