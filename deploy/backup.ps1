param(
    [string]$DbPath = "D:\reed\data\messages.db",
    [string]$BackupDir = "D:\reed\backups",
    [int]$KeepDays = 14
)

$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force -Path $BackupDir | Out-Null

$stamp = Get-Date -Format "yyyyMMdd-HHmmss"
$dest = Join-Path $BackupDir "messages-$stamp.db"

if (Get-Command sqlite3 -ErrorAction SilentlyContinue) {
    sqlite3 $DbPath ".backup '$dest'"
} else {
    Write-Error "sqlite3 CLI not found. Install sqlite3 for consistent backups while the service is running."
}

Get-ChildItem -Path $BackupDir -Filter "messages-*.db" |
    Where-Object { $_.LastWriteTime -lt (Get-Date).AddDays(-$KeepDays) } |
    Remove-Item -Force

