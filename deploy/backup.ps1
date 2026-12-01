# Backup aman SQLite untuk wa-reader (Windows PowerShell)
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
    Write-Error "sqlite3 CLI tidak ditemukan. Install sqlite3 agar backup konsisten saat service berjalan."
}

Get-ChildItem -Path $BackupDir -Filter "messages-*.db" |
    Where-Object { $_.LastWriteTime -lt (Get-Date).AddDays(-$KeepDays) } |
    Remove-Item -Force
