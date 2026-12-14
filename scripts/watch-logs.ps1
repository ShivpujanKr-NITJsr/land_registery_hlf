param(
  [switch]$Debug,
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
if ($IncludePeers -or $Debug) {
  $services += @("peer0.stategov.land.com", "peer0.operator.land.com", "orderer.land.com")
}

Write-Host "TerraChain Live Flow Debugger (IST) | Mode: $(if ($Debug) {'FULL DEBUG (API + DB + CACHE + HLF + CHAINCODE + PEERS)'} else {'CLEAN FLOW'})" -ForegroundColor Cyan
Write-Host "Commands: '.\logs' (clean) | '.\logs -Debug' (full trace) | '.\logs -History' (last 25) | Ctrl+C to stop" -ForegroundColor DarkGray
Write-Host ("-" * 100) -ForegroundColor DarkGray

# In -Debug mode, also tail the dynamic chaincode containers in background jobs
$jobs = @()
if ($Debug) {
  $ccContainers = docker.exe ps --filter "name=dev-peer0" --format "{{.Names}}"
  foreach ($cc in $ccContainers) {
    $orgLabel = if ($cc -match "stategov") { "CC-STATEGOV" } else { "CC-OPERATOR" }
    $jobs += Start-Job -ScriptBlock {
      param($container, $label, $tailN)
      $ErrorActionPreference = "Continue"
      cmd /c "docker.exe logs -f --tail=$tailN $container 2>&1" | ForEach-Object {
        $l = $_.ToString()
        if ($l -match '\[CC-FLOW\]|\[CC-BP ') {
          "[$label] $l"
        }
      }
    } -ArgumentList $cc, $orgLabel, $Tail
  }
}

try {
  $composeJob = Start-Job -ScriptBlock {
    param($root, $svcs, $tailN, $isDebug, $isVerbose)
    $ErrorActionPreference = "Continue"
    Set-Location $root
    $svcArgs = $svcs -join " "
    cmd /c "docker.exe compose logs -f --no-log-prefix --tail=$tailN $svcArgs 2>&1" | ForEach-Object {
      $line = $_.ToString()
      if ([string]::IsNullOrWhiteSpace($line)) { return }

      if ($line -match '\[FLOW\]') {
        if (-not $isDebug -and -not $isVerbose) {
          if ($line -match '\[CUSTOMER-LISTENER\]|\[STATE-LISTENER\]|\[DB\]|\[CACHE\]|\[HTTP\]|\[BP ') { return }
          if ($line -match '\[CUSTOMER\] POST /api/v1/wallet/(deposit|withdraw)') { return }
        }
        $clean = $line -replace '^(\d{4}/\d{2}/\d{2}\s+\d{2}:\d{2}:\d{2})\s+\[FLOW\]\s+', '[$1] '
        return $clean
      }

      if ($isDebug) {
        if ($line -match 'Committed block \[\d+\]') {
          return "[PEER-LEDGER] $line"
        }
        if ($line -match 'Writing block \[\d+\]') {
          return "[ORDERER-RAFT] $line"
        }
      }
    }
  } -ArgumentList (Split-Path -Parent $PSScriptRoot), $services, $Tail, $Debug.IsPresent, $VerboseFlow.IsPresent

  $jobs += $composeJob

  while ($true) {
    $hadOutput = $false
    foreach ($j in $jobs) {
      $items = Receive-Job -Job $j -ErrorAction SilentlyContinue
      foreach ($item in $items) {
        $hadOutput = $true
        $msg = $item.ToString()
        if ($msg -match '\[FABRIC\]|\[PEER-LEDGER\]|\[ORDERER-RAFT\]') {
          Write-Host $msg -ForegroundColor Green
        } elseif ($msg -match '\[HLF\]') {
          Write-Host $msg -ForegroundColor Cyan
        } elseif ($msg -match '\[CC-STATEGOV\]|\[CC-OPERATOR\]|\[CC-FLOW\]|\[CC-BP ') {
          Write-Host $msg -ForegroundColor DarkCyan
        } elseif ($msg -match '\[BP ') {
          Write-Host $msg -ForegroundColor White
        } elseif ($msg -match '\[PAYMENT\]') {
          Write-Host $msg -ForegroundColor Magenta
        } elseif ($msg -match '\[DB\]|\[CACHE\]|\[HTTP\]') {
          Write-Host $msg -ForegroundColor Gray
        } elseif ($msg -match 'FAILED|DENIED|rejected|ERROR') {
          Write-Host $msg -ForegroundColor Red
        } else {
          Write-Host $msg -ForegroundColor Yellow
        }
      }
    }
    if (-not $hadOutput) {
      Start-Sleep -Milliseconds 150
    }
  }
} finally {
  foreach ($j in $jobs) {
    Stop-Job -Job $j -ErrorAction SilentlyContinue
    Remove-Job -Job $j -Force -ErrorAction SilentlyContinue
  }
}
