#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NETWORK_DIR="${ROOT_DIR}/network"
CHANNEL_NAME="landchannel"

echo "=== [1/6] Cleaning previous crypto-config and channel-artifacts ==="
rm -rf "${NETWORK_DIR}/crypto-config" "${NETWORK_DIR}/channel-artifacts"
mkdir -p "${NETWORK_DIR}/channel-artifacts"

echo "=== [2/6] Generating crypto material using cryptogen ==="
docker run --rm \
  -v "${NETWORK_DIR}:/work" \
  -w /work \
  hyperledger/fabric-tools:2.5 \
  cryptogen generate --config=/work/crypto-config.yaml --output=/work/crypto-config

echo "=== [3/6] Generating channel genesis block using configtxgen ==="
docker run --rm \
  -v "${NETWORK_DIR}:/work" \
  -w /work \
  -e FABRIC_CFG_PATH=/work \
  hyperledger/fabric-tools:2.5 \
  configtxgen -profile LandChannelGenesis -outputBlock /work/channel-artifacts/${CHANNEL_NAME}.block -channelID ${CHANNEL_NAME}

echo "=== [4/6] Starting Fabric Orderer, Peers, CouchDBs, MariaDBs, and KeyDB ==="
cd "${ROOT_DIR}"
docker compose up -d orderer.land.com couchdb.stategov couchdb.operator peer0.stategov.land.com peer0.operator.land.com fabric-cli customer-mariadb state-mariadb operator-mariadb payment-mariadb keydb

echo "Waiting 8 seconds for Orderer and Peers to initialize..."
sleep 8

echo "=== [5/6] Joining Orderer and Both Peers to ${CHANNEL_NAME} ==="
docker exec fabric-cli osnadmin channel join \
  --channelID ${CHANNEL_NAME} \
  --config-block /opt/gopath/src/github.com/hyperledger/fabric/peer/network/channel-artifacts/${CHANNEL_NAME}.block \
  -o orderer.land.com:7053 \
  --ca-file /opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/ordererOrganizations/land.com/orderers/orderer.land.com/tls/ca.crt \
  --client-cert /opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/ordererOrganizations/land.com/orderers/orderer.land.com/tls/server.crt \
  --client-key /opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/ordererOrganizations/land.com/orderers/orderer.land.com/tls/server.key

# Join StateGov Peer
docker exec \
  -e CORE_PEER_LOCALMSPID=StateGovMSP \
  -e CORE_PEER_MSPCONFIGPATH=/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/stategov.land.com/users/Admin@stategov.land.com/msp \
  -e CORE_PEER_ADDRESS=peer0.stategov.land.com:7051 \
  -e CORE_PEER_TLS_ROOTCERT_FILE=/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/stategov.land.com/peers/peer0.stategov.land.com/tls/ca.crt \
  fabric-cli peer channel join -b /opt/gopath/src/github.com/hyperledger/fabric/peer/network/channel-artifacts/${CHANNEL_NAME}.block

# Join LandOperator Peer
docker exec \
  -e CORE_PEER_LOCALMSPID=LandOperatorMSP \
  -e CORE_PEER_MSPCONFIGPATH=/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/operator.land.com/users/Admin@operator.land.com/msp \
  -e CORE_PEER_ADDRESS=peer0.operator.land.com:9051 \
  -e CORE_PEER_TLS_ROOTCERT_FILE=/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/operator.land.com/peers/peer0.operator.land.com/tls/ca.crt \
  fabric-cli peer channel join -b /opt/gopath/src/github.com/hyperledger/fabric/peer/network/channel-artifacts/${CHANNEL_NAME}.block

echo "=== [6/6] Deploying land-registry chaincode to both org peers ==="
docker exec fabric-cli bash /opt/gopath/src/github.com/hyperledger/fabric/peer/scripts/deploy-chaincode.sh

echo "=== Starting Go backends and Frontend ==="
docker compose up -d --build payment-service customer-service state-service operator-service frontend

echo "Bootstrap complete! Frontend: http://localhost:3000"
