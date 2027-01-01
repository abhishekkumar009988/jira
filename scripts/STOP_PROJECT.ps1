# ProjectOS — Safe Shutdown Script
# Stops ONLY processes whose PIDs were recorded by START_PROJECT.ps1.
# Never terminates unrelated user applications or PostgreSQL port 5432.

$ErrorActionPreference = "Continue"
$StateDir = Join-Path $env:LOCALAPPDATA "ProjectOS"
$PidFile = Join-Path $StateDir "pids.json"

if (-not (Test-Path $PidFile)) {
    Write-Output "No ProjectOS PID file found at $PidFile. Nothing to stop."
    exit 0
}

$pids = Get-Content $PidFile -Raw | ConvertFrom-Json
foreach ($name in @("web", "ai", "worker", "api", "redis", "postgres")) {
    $pidVal = $pids.$name
    if ($pidVal) {
        $proc = Get-Process -Id $pidVal -ErrorAction SilentlyContinue
        if ($proc) {
            Stop-Process -Id $pidVal -Force -ErrorAction SilentlyContinue
            Write-Output "[STOPPED] $name (PID $pidVal - $($proc.ProcessName))"
        } else {
            Write-Output "[SKIP]    $name (PID $pidVal not running)"
        }
    }
}

Remove-Item -Force $PidFile -ErrorAction SilentlyContinue
Write-Output "ProjectOS shutdown complete."
