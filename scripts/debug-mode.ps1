param(
    [Parameter(Position = 0)]
    [ValidateSet("on", "off", "status")]
    [string]$Mode = "status"
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
Push-Location $RepoRoot

try {
    if ($Mode -eq "on") {
        Write-Host "=== Enabling VS Code Live Breakpoint Debug Mode ===" -ForegroundColor Cyan

        Write-Host "[1/3] Ensuring Fabric peers, orderer, CouchDB, MariaDBs, and KeyDB are running..." -ForegroundColor Yellow
        docker.exe compose up -d `
            orderer.land.com couchdb.stategov couchdb.operator `
            peer0.stategov.land.com peer0.operator.land.com fabric-cli `
            customer-mariadb state-mariadb operator-mariadb payment-mariadb keydb

        Write-Host "[2/3] Stopping Docker Go backend containers so ports 8081-8084 are free for VS Code..." -ForegroundColor Yellow
        docker.exe compose stop customer-service state-service operator-service payment-service

        Write-Host "[3/3] Pointing frontend (http://localhost:3000) to host.docker.internal:8081-8083 (600s debug timeout)..." -ForegroundColor Yellow
        docker.exe compose -f docker-compose.yml -f docker-compose.debug.yml up -d --no-deps --force-recreate frontend

        Write-Host ""
        Write-Host "DEBUG MODE IS ON!" -ForegroundColor Green
        Write-Host "Next steps in VS Code:" -ForegroundColor White
        Write-Host "  1. Click red-dot breakpoints in any Go file (handler, service, gateway, events, repo, keydb)."
        Write-Host "  2. Open Run & Debug (Ctrl+Shift+D)."
        Write-Host "  3. Select 'Debug ALL Backends (Live Fabric)' and press F5."
        Write-Host "  4. Wait ~2s until Debug Console prints listening on :8081..:8084."
        Write-Host "  5. Open http://localhost:3000 and click any action -> VS Code pauses at your breakpoint!"
        Write-Host "     Use F5 (Continue), F10 (Step Over), F11 (Step Into), Shift+F11 (Step Out)."
        Write-Host ""
        Write-Host "When done debugging, run: .\debug off" -ForegroundColor Cyan
    }
    elseif ($Mode -eq "off") {
        Write-Host "=== Restoring Full Docker Mode ===" -ForegroundColor Cyan
        Write-Host "[1/3] Stopping any active VS Code Delve debug binaries on 8081-8084..." -ForegroundColor Gray
        Get-Process -Name "dlv*","__debug_bin*" -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
        Start-Sleep -Seconds 1
        Write-Host "[2/3] Starting Docker backend services..." -ForegroundColor Gray
        docker.exe compose -f docker-compose.yml up -d customer-service state-service operator-service payment-service
        Write-Host "[3/3] Recreating frontend nginx to bind to Docker backend IPs..." -ForegroundColor Gray
        docker.exe compose -f docker-compose.yml up -d --no-deps --force-recreate frontend
        Write-Host "All Go services are now running back inside Docker on http://localhost:3000." -ForegroundColor Green
    }
    else {
        Write-Host "=== Debug Mode Port Status (8081..8084) ===" -ForegroundColor Cyan
        $running = docker.exe ps --format "{{.Names}}"
        foreach ($svc in @("customer-service", "state-service", "operator-service", "payment-service", "land-portal-frontend", "peer0.stategov.land.com", "peer0.operator.land.com", "orderer.land.com")) {
            if ($running -contains $svc) {
                Write-Host ("  [DOCKER UP]   {0}" -f $svc) -ForegroundColor Green
            } else {
                Write-Host ("  [DOCKER OFF]  {0} (free for VS Code F5)" -f $svc) -ForegroundColor Yellow
            }
        }
    }
}
finally {
    Pop-Location
}
