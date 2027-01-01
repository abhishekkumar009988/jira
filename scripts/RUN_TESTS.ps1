# ProjectOS — Complete Automated Test Runner

param(
    [switch]$WithE2E
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
$env:PATH = "C:\Program Files\Go\bin;" + $env:PATH

Set-Location $RepoRoot
Write-Output "=== 1. WCAG 2.2 AA Contrast Check ==="
pnpm contrast:check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Output "`n=== 2. Monorepo Typecheck & Build ==="
pnpm build
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Output "`n=== 3. Frontend & API Client Unit Tests ==="
pnpm test
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Output "`n=== 4. Go Backend Unit + PG17 Integration Tests ==="
$env:TEST_DATABASE_URL = "postgres://postgres@127.0.0.1:5433/projectos_test?sslmode=disable"
Push-Location (Join-Path $RepoRoot "apps\api")
go test -cover -v ./...
$goExit = $LASTEXITCODE
Pop-Location
if ($goExit -ne 0) { exit $goExit }

Write-Output "`n=== 5. Python AI Service Tests ==="
Push-Location (Join-Path $RepoRoot "services\ai")
.venv\Scripts\python.exe -m pytest -v
$pyExit = $LASTEXITCODE
Pop-Location
if ($pyExit -ne 0) { exit $pyExit }

if ($WithE2E) {
    Write-Output "`n=== 6. Playwright E2E Suite ==="
    pnpm exec playwright test --config=tests/e2e/playwright.config.ts --reporter=list
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

Write-Output "`nALL SELECTED TEST SUITES PASSED."
