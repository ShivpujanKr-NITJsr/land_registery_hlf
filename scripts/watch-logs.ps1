param(
  [switch]$History,
  [switch]$VerboseFlow,
  [switch]$IncludePeers,
  [int]$Tail = 0
)

if ($History -and $Tail -eq 0) {
  $Tail = 25
}

Clear-Host

$services = @("customer-service", "state-service", "operator-service", "payment-service")
if ($IncludePeers) {
  $services += @("peer0.stategov.land.com", "peer0.operator.land.com")
}

Write-Host "TerraChain Live Flow Logs (IST) | Press Ctrl+C to stop | Run '.\logs -History' for past logs" -ForegroundColor Cyan
Write-Host ("-" * 92) -ForegroundColor DarkGray

docker.exe compose logs -f --no-log-prefix --tail=$Tail @services 2>&1 | ForEach-Object {
  $line = $_.ToString()
  if ([string]::IsNullOrWhiteSpace($line)) { return }
  if ($line -notmatch '\[FLOW\]') {
    if ($IncludePeers -and $line -match 'Committed block') {
      Write-Host "[PEER] $line" -ForegroundColor Cyan
    }
    return
  }

  # Hide duplicate internal listener echoes & redundant deposit/withdraw pre-log by default
  if (-not $VerboseFlow) {
    if ($line -match '\[CUSTOMER-LISTENER\]|\[STATE-LISTENER\]') { return }
    if ($line -match '\[CUSTOMER\] POST /api/v1/wallet/(deposit|withdraw)') { return }
  }

  $clean = $line -replace '^(\d{4}/\d{2}/\d{2}\s+\d{2}:\d{2}:\d{2})\s+\[FLOW\]\s+', '[$1] '

  if ($clean -match '\[FABRIC\]') {
    Write-Host $clean -ForegroundColor Green
  } elseif ($clean -match '\[HLF\]') {
    Write-Host $clean -ForegroundColor Cyan
  } elseif ($clean -match 'FAILED|rejected|ERROR') {
    Write-Host $clean -ForegroundColor Red
  } elseif ($clean -match '\[PAYMENT\]') {
    Write-Host $clean -ForegroundColor Magenta
  } else {
    Write-Host $clean -ForegroundColor Yellow
  }
}
