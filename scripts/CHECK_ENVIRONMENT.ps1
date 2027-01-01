# ProjectOS — Read-Only Environment & Prerequisite Checker
# Supports paths with spaces. Never modifies host services or installs software.

$ErrorActionPreference = "Continue"
Write-Output "=== ProjectOS Environment Check ==="
Write-Output ("Date: " + (Get-Date -Format "o"))
Write-Output ("OS: " + (Get-CimInstance Win32_OperatingSystem).Caption + " (Build " + (Get-CimInstance Win32_OperatingSystem).BuildNumber + ")")
Write-Output ("CPU Virtualization Enabled: " + (Get-CimInstance Win32_Processor | Select-Object -First 1).VirtualizationFirmwareEnabled)

$checks = @(
    @{ Name = "Node.js"; Cmd = "node"; Args = @("-v") },
    @{ Name = "pnpm"; Cmd = "pnpm"; Args = @("-v") },
    @{ Name = "Go"; Cmd = "go"; Args = @("version") },
    @{ Name = "Python"; Cmd = "python"; Args = @("--version") },
    @{ Name = "uv"; Cmd = "uv"; Args = @("--version") },
    @{ Name = "Git"; Cmd = "git"; Args = @("--version") },
    @{ Name = "Docker CLI"; Cmd = "docker"; Args = @("--version") }
)

foreach ($c in $checks) {
    $found = Get-Command $c.Cmd -ErrorAction SilentlyContinue
    if (-not $found -and $c.Cmd -eq "go" -and (Test-Path "C:\Program Files\Go\bin\go.exe")) {
        $ver = & "C:\Program Files\Go\bin\go.exe" version
        Write-Output ("[OK]  {0,-12} {1} (not yet on shell PATH; add C:\Program Files\Go\bin)" -f $c.Name, $ver)
        continue
    }
    if ($found) {
        $ver = (& $c.Cmd @($c.Args) 2>&1 | Select-Object -First 1)
        Write-Output ("[OK]  {0,-12} {1}" -f $c.Name, $ver)
    } else {
        Write-Output ("[MISS]{0,-12} Not found in PATH" -f $c.Name)
    }
}

foreach ($pg in @("C:\Program Files\PostgreSQL\17\bin\psql.exe", "C:\Program Files\PostgreSQL\16\bin\psql.exe")) {
    if (Test-Path $pg) {
        Write-Output ("[OK]  PostgreSQL   " + (& $pg --version))
    }
}

foreach ($redisCmd in @("redis-server", "memurai", "valkey-server")) {
    $r = Get-Command $redisCmd -ErrorAction SilentlyContinue
    if ($r) {
        Write-Output ("[OK]  Redis-compat " + $r.Source)
    }
}

Write-Output "`n=== Key Ports ==="
foreach ($port in @(4173, 5173, 5432, 5433, 6379, 8090, 8091)) {
    $conn = Get-NetTCPConnection -State Listen -LocalPort $port -ErrorAction SilentlyContinue
    if ($conn) {
        $pidVal = ($conn | Select-Object -First 1).OwningProcess
        $procName = (Get-Process -Id $pidVal -ErrorAction SilentlyContinue).ProcessName
        Write-Output ("Port {0,-5}: IN USE (PID {1} - {2})" -f $port, $pidVal, $procName)
    } else {
        Write-Output ("Port {0,-5}: FREE" -f $port)
    }
}

Write-Output "`n=== WSL2 & Docker Engine ==="
$wslStatus = wsl --status 2>&1 | Out-String
if ($LASTEXITCODE -eq 0) {
    Write-Output "[OK] WSL available:"
    Write-Output $wslStatus.Trim()
} else {
    Write-Output "[WARN] WSL2 not installed. Required for Docker Desktop Linux containers."
    Write-Output "       Admin setup: wsl --install (requires elevation and restart)."
}

docker info --format "{{.ServerVersion}}" 2>$null | Out-Null
if ($LASTEXITCODE -eq 0) {
    Write-Output ("[OK] Docker engine running: " + (docker info --format "{{.ServerVersion}}"))
} else {
    Write-Output "[WARN] Docker Linux engine is not running."
}
