# ProjectOS — Safe PostgreSQL Development Database Backup
# Uses pg_dump custom format (-Fc) and records SHA256 checksum. Never touches port 5432.

param(
    [string]$DatabaseName = "projectos_dev",
    [int]$PgPort = 5433,
    [string]$BackupDir = (Join-Path $env:LOCALAPPDATA "ProjectOS\backups")
)

$ErrorActionPreference = "Stop"
$pgDump = "C:\Program Files\PostgreSQL\17\bin\pg_dump.exe"
if (-not (Test-Path $pgDump)) { throw "pg_dump.exe not found at $pgDump" }
if ($PgPort -eq 5432) { throw "Refusing to backup port 5432 automatically; use explicit host credentials." }

New-Item -ItemType Directory -Force -Path $BackupDir | Out-Null
$ts = Get-Date -Format "yyyyMMdd-HHmmss"
$outFile = Join-Path $BackupDir ("$DatabaseName-$ts.dump")

& $pgDump -h 127.0.0.1 -p $PgPort -U postgres -d $DatabaseName -Fc -f $outFile
if ($LASTEXITCODE -ne 0) { throw "pg_dump failed with exit code $LASTEXITCODE" }

$hash = (Get-FileHash -Algorithm SHA256 $outFile).Hash
$sizeKB = [Math]::Round((Get-Item $outFile).Length / 1KB, 1)
Write-Output "BACKUP_OK file=$outFile sizeKB=$sizeKB sha256=$hash"
