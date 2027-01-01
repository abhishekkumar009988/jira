# ProjectOS — Single-Command Safe Windows Startup Script
# Starts only ProjectOS-owned services (isolated PG17 on 5433, optional Redis/Memurai on 6379,
# Go API on 8090, Go Worker, Python AI service on 8091, Vite preview on 4173).
# Records PIDs in %LOCALAPPDATA%\ProjectOS\pids.json so STOP_PROJECT.ps1 never touches unrelated apps.

param(
    [switch]$NoBrowser,
    [switch]$DevMode
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
$StateDir = Join-Path $env:LOCALAPPDATA "ProjectOS"
$LogDir = Join-Path $StateDir "logs"
$PidFile = Join-Path $StateDir "pids.json"
$PgDataDir = Join-Path $StateDir "pgdata"
$PgBin = "C:\Program Files\PostgreSQL\17\bin"
New-Item -ItemType Directory -Force -Path $LogDir | Out-Null

$env:PATH = "C:\Program Files\Go\bin;" + $env:PATH

function Test-PortListening([int]$Port) {
    $c = Get-NetTCPConnection -State Listen -LocalPort $Port -ErrorAction SilentlyContinue
    return [bool]$c
}

function Wait-HttpOk([string]$Url, [int]$TimeoutSec = 30) {
    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    while ((Get-Date) -lt $deadline) {
        try {
            $r = Invoke-WebRequest -Uri $Url -UseBasicParsing -TimeoutSec 2
            if ($r.StatusCode -ge 200 -and $r.StatusCode -lt 300) { return $true }
        } catch {
            Start-Sleep -Milliseconds 500
        }
    }
    return $false
}

$pids = @{}
if (Test-Path $PidFile) {
    try { $raw = Get-Content $PidFile -Raw | ConvertFrom-Json; $raw.PSObject.Properties | ForEach-Object { $pids[$_.Name] = $_.Value } } catch {}
}

Write-Output "=== Starting ProjectOS (Phase 2 Local Stack) ==="

# 1. PostgreSQL 17 (isolated port 5433 — never touches host 5432)
if (-not (Test-PortListening 5433)) {
    if (-not (Test-Path (Join-Path $PgDataDir "PG_VERSION"))) {
        throw "Isolated PG17 cluster not initialized. Run .\scripts\SETUP_WINDOWS.ps1 first."
    }
    $pgProc = Start-Process -FilePath "$PgBin\postgres.exe" -ArgumentList @("-D", "`"$PgDataDir`"", "-p", "5433", "-h", "127.0.0.1") -PassThru -WindowStyle Hidden -RedirectStandardError (Join-Path $LogDir "postgres.err.log")
    $pids["postgres"] = $pgProc.Id
    Start-Sleep -Seconds 2
    Write-Output "[OK] Started isolated PostgreSQL 17 on 127.0.0.1:5433 (PID $($pgProc.Id))"
} else {
    Write-Output "[OK] PostgreSQL 17 already listening on 127.0.0.1:5433"
}

# 2. Optional Redis / Memurai (graceful fallback if unavailable)
$redisUrl = ""
if (Test-PortListening 6379) {
    $redisUrl = "redis://127.0.0.1:6379/0"
    Write-Output "[OK] Redis-compatible server listening on 127.0.0.1:6379"
} elseif (Test-Path "C:\Program Files\Memurai\memurai.exe") {
    $rProc = Start-Process -FilePath "C:\Program Files\Memurai\memurai.exe" -ArgumentList @("--port", "6379", "--bind", "127.0.0.1") -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $LogDir "redis.out.log") -RedirectStandardError (Join-Path $LogDir "redis.err.log")
    $pids["redis"] = $rProc.Id
    Start-Sleep -Seconds 1
    if (Test-PortListening 6379) {
        $redisUrl = "redis://127.0.0.1:6379/0"
        Write-Output "[OK] Started Memurai (Redis-compatible) on 127.0.0.1:6379 (PID $($rProc.Id))"
    }
} else {
    Write-Output "[WARN] Redis not available on 6379; API will run in PostgreSQL fallback mode."
}

# 3. Go API + WebSocket (8090)
if (-not (Test-PortListening 8090)) {
    $apiDir = Join-Path $RepoRoot "apps\api"
    $env:APP_ENV = "development"
    $env:API_PORT = "8090"
    $env:DATABASE_URL = "postgres://postgres@127.0.0.1:5433/projectos_dev?sslmode=disable"
    $env:REDIS_URL = $redisUrl
    $env:ALLOWED_ORIGINS = "http://localhost:5173,http://127.0.0.1:5173,http://localhost:4173,http://127.0.0.1:4173"
    $env:AI_PROVIDER = "disabled"
    $env:MIGRATIONS_DIR = Join-Path $RepoRoot "database\migrations"
    $apiExe = Join-Path $apiDir "bin\server.exe"
    New-Item -ItemType Directory -Force -Path (Split-Path $apiExe -Parent) | Out-Null
    Push-Location $apiDir; go build -o $apiExe ./cmd/server; Pop-Location
    $apiProc = Start-Process -FilePath $apiExe -WorkingDirectory $apiDir -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $LogDir "api.out.log") -RedirectStandardError (Join-Path $LogDir "api.err.log")
    $pids["api"] = $apiProc.Id
    if (-not (Wait-HttpOk "http://127.0.0.1:8090/health/ready" 25)) {
        throw "Go API failed readiness probe. Inspect $LogDir\api.err.log"
    }
    Write-Output "[OK] Go API ready at http://127.0.0.1:8090 (PID $($apiProc.Id))"
} else {
    Write-Output "[OK] Go API already listening on 127.0.0.1:8090"
}

# 4. Standalone Go Outbox Worker (if not already tracked)
if (-not ($pids["worker"] -and (Get-Process -Id $pids["worker"] -ErrorAction SilentlyContinue))) {
    $apiDir = Join-Path $RepoRoot "apps\api"
    $workerExe = Join-Path $apiDir "bin\worker.exe"
    Push-Location $apiDir; go build -o $workerExe ./cmd/worker; Pop-Location
    $workerProc = Start-Process -FilePath $workerExe -WorkingDirectory $apiDir -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $LogDir "worker.out.log") -RedirectStandardError (Join-Path $LogDir "worker.err.log")
    $pids["worker"] = $workerProc.Id
    Write-Output "[OK] Go Outbox Worker started (PID $($workerProc.Id))"
}

# 5. Python AI Service (8091, provider disabled by default)
if (-not (Test-PortListening 8091)) {
    $aiDir = Join-Path $RepoRoot "services\ai"
    $pyExe = Join-Path $aiDir ".venv\Scripts\python.exe"
    if (Test-Path $pyExe) {
        $aiProc = Start-Process -FilePath $pyExe -ArgumentList @("-m", "uvicorn", "app.main:app", "--host", "127.0.0.1", "--port", "8091") -WorkingDirectory $aiDir -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $LogDir "ai.out.log") -RedirectStandardError (Join-Path $LogDir "ai.err.log")
        $pids["ai"] = $aiProc.Id
        if (Wait-HttpOk "http://127.0.0.1:8091/health/ready" 20) {
            Write-Output "[OK] Python AI service ready at http://127.0.0.1:8091 (PID $($aiProc.Id))"
        } else {
            Write-Output "[WARN] Python AI service did not respond promptly. Inspect $LogDir\ai.err.log"
        }
    }
} else {
    Write-Output "[OK] Python AI service already listening on 127.0.0.1:8091"
}

# 6. Web App (4173 preview by default, or 5173 with -DevMode)
$webPort = if ($DevMode) { 5173 } else { 4173 }
if (-not (Test-PortListening $webPort)) {
    $webDir = Join-Path $RepoRoot "apps\web"
    $argsList = if ($DevMode) { @("exec", "vite", "--host", "127.0.0.1", "--port", "5173", "--strictPort") } else { @("exec", "vite", "preview", "--host", "127.0.0.1", "--port", "4173", "--strictPort") }
    $webProc = Start-Process -FilePath "pnpm.cmd" -ArgumentList $argsList -WorkingDirectory $webDir -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $LogDir "web.out.log") -RedirectStandardError (Join-Path $LogDir "web.err.log")
    $pids["web"] = $webProc.Id
    if (-not (Wait-HttpOk "http://127.0.0.1:$webPort/" 25)) {
        throw "Web app failed readiness probe on port $webPort. Inspect $LogDir\web.err.log"
    }
    Write-Output "[OK] Web App ready at http://127.0.0.1:$webPort (PID $($webProc.Id))"
} else {
    Write-Output "[OK] Web App already listening on 127.0.0.1:$webPort"
}

$pids | ConvertTo-Json | Set-Content -Path $PidFile -Encoding UTF8

Write-Output "`n=== ProjectOS URLs ==="
Write-Output "Web App    : http://127.0.0.1:$webPort"
Write-Output "Go API     : http://127.0.0.1:8090/health/ready"
Write-Output "AI Service : http://127.0.0.1:8091/health/ready"
Write-Output "Metrics    : http://127.0.0.1:8090/metrics"
Write-Output "PostgreSQL : 127.0.0.1:5433 (projectos_dev)"
if ($redisUrl) { Write-Output "Redis      : $redisUrl" }
Write-Output "Logs       : $LogDir"

if (-not $NoBrowser) {
    Start-Process "http://127.0.0.1:$webPort"
}
