# Packages a clean, sanitized ZIP archive of the ProjectOS repository.
# Excludes node_modules, .venv, .env, build artifacts, caches, local DB data, logs, and existing zip files.

param(
    [string]$OutputZip = "ProjectOS-phase-02-sanitized.zip"
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
$TempDir = Join-Path ([System.IO.Path]::GetTempPath()) ("projectos-pack-" + [Guid]::NewGuid().ToString("N"))
$StageRoot = Join-Path $TempDir "ProjectOS"

try {
    New-Item -ItemType Directory -Force -Path $StageRoot | Out-Null

    $ExcludeDirs = @("node_modules", ".venv", ".git", ".pnpm-store", "__pycache__", ".pytest_cache", "dist", "build", "coverage", ".postgres-data", ".redis-data", "test-results", "playwright-report")
    $ExcludeFiles = @("*.zip", "*.log", "*.exe", "*.test", "*.out", "*.pem", "*.key", ".env", ".env.local")

    $rcArgs = @(
        $RepoRoot,
        $StageRoot,
        "/E",
        "/NFL", "/NDL", "/NJH", "/NJS", "/NC", "/NS",
        "/XD"
    ) + $ExcludeDirs + @("/XF") + $ExcludeFiles

    & robocopy @rcArgs | Out-Null
    if ($LASTEXITCODE -ge 8) {
        throw "robocopy failed with exit code $LASTEXITCODE"
    }

    $DestPath = Join-Path $RepoRoot $OutputZip
    if (Test-Path $DestPath) {
        Remove-Item -Force $DestPath
    }
    Compress-Archive -Path $StageRoot -DestinationPath $DestPath -CompressionLevel Optimal
    $Item = Get-Item $DestPath
    Write-Output "Created sanitized ZIP: $($Item.FullName) ($([Math]::Round($Item.Length / 1KB, 1)) KB)"
}
finally {
    if (Test-Path $TempDir) {
        Remove-Item -Recurse -Force $TempDir
    }
}
