#!/usr/bin/env bash
set -euo pipefail

WORK_DIR="/work"
CHANNEL_NAME="landchannel"
MARKER="${WORK_DIR}/crypto-config/.bootstrap-done"
ORDERER_CERT_DIR="${WORK_DIR}/crypto-config/ordererOrganizations/land.com/orderers/orderer.land.com/msp/signcerts"
STATE_TLS_CA="${WORK_DIR}/crypto-config/peerOrganizations/stategov.land.com/peers/peer0.stategov.land.com/tls/ca.crt"
OPERATOR_TLS_CA="${WORK_DIR}/crypto-config/peerOrganizations/operator.land.com/peers/peer0.operator.land.com/tls/ca.crt"
GENESIS_BLOCK="${WORK_DIR}/channel-artifacts/${CHANNEL_NAME}.block"

if [ -f "${MARKER}" ] && [ -f "${GENESIS_BLOCK}" ] && [ -f "${STATE_TLS_CA}" ] && [ -f "${OPERATOR_TLS_CA}" ] && [ -n "$(ls -A "${ORDERER_CERT_DIR}" 2>/dev/null || true)" ]; then
  echo ">>> Fabric crypto material and genesis block already initialized; skipping generation."
  exit 0
fi

echo ">>> Generating Fabric crypto material and ${CHANNEL_NAME} genesis block..."
rm -rf "${WORK_DIR}/crypto-config" "${WORK_DIR}/channel-artifacts"
mkdir -p "${WORK_DIR}/channel-artifacts"

cryptogen generate --config="${WORK_DIR}/crypto-config.yaml" --output="${WORK_DIR}/crypto-config"

FABRIC_CFG_PATH="${WORK_DIR}" configtxgen \
  -profile LandChannelGenesis \
  -outputBlock "${GENESIS_BLOCK}" \
  -channelID "${CHANNEL_NAME}"

touch "${MARKER}"
echo ">>> Fabric crypto material and genesis block ready."
