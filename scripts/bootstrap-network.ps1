$ErrorActionPreference = "Stop"

$RootDir = Split-Path -Parent $PSScriptRoot
$NetworkDir = Join-Path $RootDir "network"

function Assert-LastExitCode {
  param([string]$Step)
  if ($LASTEXITCODE -ne 0) {
    throw "$Step failed with exit code $LASTEXITCODE."
  }
}

Write-Host "Checking Docker daemon..."
docker.exe info --format "{{.ServerVersion}}"
Assert-LastExitCode "docker info"

Push-Location $RootDir
try {
  Write-Host "=== [1/3] Resetting existing containers, volumes, and generated network artifacts ==="
  docker.exe compose down --volumes --remove-orphans
  Assert-LastExitCode "docker compose down"

  if (Test-Path "$NetworkDir\crypto-config") { Remove-Item -Recurse -Force "$NetworkDir\crypto-config" }
  if (Test-Path "$NetworkDir\channel-artifacts") { Remove-Item -Recurse -Force "$NetworkDir\channel-artifacts" }

  Write-Host "=== [2/3] Building images and starting full stack (auto-generates crypto, joins channel, deploys chaincode) ==="
  docker.exe compose up -d --build
  Assert-LastExitCode "docker compose up"

  Write-Host "=== [3/3] Current service status ==="
  docker.exe compose ps
  Assert-LastExitCode "docker compose ps"
} finally {
  Pop-Location
}

Write-Host ""
Write-Host "Bootstrap complete! Open http://localhost:3000"
