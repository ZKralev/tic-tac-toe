Param(
    [string]$Player1 = "",
    [string]$Player2 = ""
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$repoRoot = (Resolve-Path "$PSScriptRoot\..").Path

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Error "Go is not installed or not in PATH. Please install Go and ensure 'go' is available."
    exit 1
}

Write-Host "Starting server window..." -ForegroundColor Cyan
Start-Process -FilePath "powershell" -ArgumentList @(
    "-NoExit",
    "-Command",
    "Set-Location -Path '$repoRoot'; go run ./cmd/server"
) | Out-Null

Start-Sleep -Seconds 2

$client1Cmd = "Set-Location -Path '$repoRoot'; go run ./cmd/client"
if ($Player1) { $client1Cmd += " -name '$Player1'" }

$client2Cmd = "Set-Location -Path '$repoRoot'; go run ./cmd/client"
if ($Player2) { $client2Cmd += " -name '$Player2'" }

Write-Host "Starting Player 1 window..." -ForegroundColor Cyan
Start-Process -FilePath "powershell" -ArgumentList @(
    "-NoExit",
    "-Command",
    $client1Cmd
) | Out-Null

Write-Host "Starting Player 2 window..." -ForegroundColor Cyan
Start-Process -FilePath "powershell" -ArgumentList @(
    "-NoExit",
    "-Command",
    $client2Cmd
) | Out-Null

Write-Host "Launched server, Player 1, and Player 2 windows." -ForegroundColor Green
