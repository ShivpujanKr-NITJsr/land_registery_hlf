$ErrorActionPreference = "Stop"

$RootDir = Split-Path -Parent $PSScriptRoot
$NetworkDir = Join-Path $RootDir "network"
$ChannelName = "landchannel"

function Assert-LastExitCode {
  param([string]$Step)
  if ($LASTEXITCODE -ne 0) {
    throw "$Step failed with exit code $LASTEXITCODE."
  }
}

Write-Host "Checking Docker daemon..."
docker.exe info --format "{{.ServerVersion}}"
Assert-LastExitCode "docker info"

Write-Host "=== [1/6] Cleaning previous crypto-config and channel-artifacts ==="
if (Test-Path "$NetworkDir\crypto-config") { Remove-Item -Recurse -Force "$NetworkDir\crypto-config" }
if (Test-Path "$NetworkDir\channel-artifacts") { Remove-Item -Recurse -Force "$NetworkDir\channel-artifacts" }
New-Item -ItemType Directory -Force -Path "$NetworkDir\channel-artifacts" | Out-Null

Write-Host "=== [2/6] Generating crypto material using cryptogen ==="
docker.exe run --rm `
  -v "${NetworkDir}:/work" `
  --workdir /work `
  hyperledger/fabric-tools:2.5 `
  cryptogen generate --config=/work/crypto-config.yaml --output=/work/crypto-config
Assert-LastExitCode "cryptogen"

Write-Host "=== [3/6] Generating channel genesis block using configtxgen ==="
docker.exe run --rm `
  -v "${NetworkDir}:/work" `
  --workdir /work `
  -e FABRIC_CFG_PATH=/work `
  hyperledger/fabric-tools:2.5 `
  configtxgen -profile LandChannelGenesis -outputBlock "/work/channel-artifacts/${ChannelName}.block" -channelID $ChannelName
Assert-LastExitCode "configtxgen"

Write-Host "=== [4/6] Starting Fabric Orderer, Peers, CouchDBs, MariaDBs, and KeyDB ==="
Push-Location $RootDir
try {
  docker.exe compose up -d orderer.land.com couchdb.stategov couchdb.operator peer0.stategov.land.com peer0.operator.land.com fabric-cli customer-mariadb state-mariadb operator-mariadb payment-mariadb keydb
  Assert-LastExitCode "docker compose up infra"

  Write-Host "Waiting 8 seconds for Orderer and Peers to initialize..."
  Start-Sleep -Seconds 8

  Write-Host "=== [5/6] Joining Orderer and Both Peers to $ChannelName ==="
  docker.exe exec fabric-cli osnadmin channel join `
    --channelID $ChannelName `
    --config-block "/opt/gopath/src/github.com/hyperledger/fabric/peer/network/channel-artifacts/${ChannelName}.block" `
    -o orderer.land.com:7053 `
    --ca-file /opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/ordererOrganizations/land.com/orderers/orderer.land.com/tls/ca.crt `
    --client-cert /opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/ordererOrganizations/land.com/orderers/orderer.land.com/tls/server.crt `
    --client-key /opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/ordererOrganizations/land.com/orderers/orderer.land.com/tls/server.key
  Assert-LastExitCode "osnadmin channel join"

  docker.exe exec `
    -e CORE_PEER_LOCALMSPID=StateGovMSP `
    -e CORE_PEER_MSPCONFIGPATH=/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/stategov.land.com/users/Admin@stategov.land.com/msp `
    -e CORE_PEER_ADDRESS=peer0.stategov.land.com:7051 `
    -e CORE_PEER_TLS_ROOTCERT_FILE=/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/stategov.land.com/peers/peer0.stategov.land.com/tls/ca.crt `
    fabric-cli peer channel join -b "/opt/gopath/src/github.com/hyperledger/fabric/peer/network/channel-artifacts/${ChannelName}.block"
  Assert-LastExitCode "StateGov peer join"

  docker.exe exec `
    -e CORE_PEER_LOCALMSPID=LandOperatorMSP `
    -e CORE_PEER_MSPCONFIGPATH=/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/operator.land.com/users/Admin@operator.land.com/msp `
    -e CORE_PEER_ADDRESS=peer0.operator.land.com:9051 `
    -e CORE_PEER_TLS_ROOTCERT_FILE=/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/operator.land.com/peers/peer0.operator.land.com/tls/ca.crt `
    fabric-cli peer channel join -b "/opt/gopath/src/github.com/hyperledger/fabric/peer/network/channel-artifacts/${ChannelName}.block"
  Assert-LastExitCode "LandOperator peer join"

  Write-Host "=== [6/6] Deploying land-registry chaincode to both org peers ==="
  docker.exe exec fabric-cli bash /opt/gopath/src/github.com/hyperledger/fabric/peer/scripts/deploy-chaincode.sh
  Assert-LastExitCode "deploy-chaincode"

  Write-Host "=== Starting Go backends and Frontend ==="
  docker.exe compose up -d --build payment-service customer-service state-service operator-service frontend
  Assert-LastExitCode "docker compose up apps"
} finally {
  Pop-Location
}

Write-Host "Bootstrap complete! Frontend: http://localhost:3000"
