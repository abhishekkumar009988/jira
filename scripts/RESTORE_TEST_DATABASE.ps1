# ProjectOS — Safe Restore into an ISOLATED Test Database Only
# Refuses to overwrite projectos_dev or port 5432.

param(
    [Parameter(Mandatory = $true)][string]$BackupFile,
    [string]$TargetDatabase = "projectos_restore_verify",
    [int]$PgPort = 5433
)

$ErrorActionPreference = "Stop"
if (-not (Test-Path $BackupFile)) { throw "Backup file not found: $BackupFile" }
if ($PgPort -eq 5432) { throw "Refusing to touch host PostgreSQL port 5432." }
if ($TargetDatabase -eq "projectos_dev" -or $TargetDatabase -eq "postgres") {
    throw "Refusing to overwrite '$TargetDatabase'. Restore ONLY into an isolated verification database."
}

$pgBin = "C:\Program Files\PostgreSQL\17\bin"
& "$pgBin\dropdb.exe" --if-exists -h 127.0.0.1 -p $PgPort -U postgres $TargetDatabase
& "$pgBin\createdb.exe" -h 127.0.0.1 -p $PgPort -U postgres $TargetDatabase
if ($LASTEXITCODE -ne 0) { throw "createdb failed" }

& "$pgBin\pg_restore.exe" -h 127.0.0.1 -p $PgPort -U postgres -d $TargetDatabase --no-owner --no-privileges $BackupFile
if ($LASTEXITCODE -ne 0) { throw "pg_restore failed with exit code $LASTEXITCODE" }

Write-Output "RESTORE_OK target=$TargetDatabase source=$BackupFile"
& "$pgBin\psql.exe" -h 127.0.0.1 -p $PgPort -U postgres -d $TargetDatabase -c "SELECT 'projects=' || count(*) FROM projects UNION ALL SELECT 'work_items=' || count(*) FROM work_items UNION ALL SELECT 'comments=' || count(*) FROM comments UNION ALL SELECT 'users=' || count(*) FROM users;"
