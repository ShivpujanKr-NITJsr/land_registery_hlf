#!/usr/bin/env bash
set -euo pipefail

WORK_DIR="/work"
META_DIR="/meta"
CHANNEL_NAME="landchannel"

WORK_CLUSTER_FILE="${WORK_DIR}/crypto-config/.cluster-id"
META_CLUSTER_FILE="${META_DIR}/.cluster-id"
ORDERER_CERT_DIR="${WORK_DIR}/crypto-config/ordererOrganizations/land.com/orderers/orderer.land.com/msp/signcerts"
STATE_TLS_CA="${WORK_DIR}/crypto-config/peerOrganizations/stategov.land.com/peers/peer0.stategov.land.com/tls/ca.crt"
OPERATOR_TLS_CA="${WORK_DIR}/crypto-config/peerOrganizations/operator.land.com/peers/peer0.operator.land.com/tls/ca.crt"
GENESIS_BLOCK="${WORK_DIR}/channel-artifacts/${CHANNEL_NAME}.block"

WORK_ID=""
META_ID=""
[ -f "${WORK_CLUSTER_FILE}" ] && WORK_ID="$(cat "${WORK_CLUSTER_FILE}" 2>/dev/null || true)"
[ -f "${META_CLUSTER_FILE}" ] && META_ID="$(cat "${META_CLUSTER_FILE}" 2>/dev/null || true)"

if [ -n "${WORK_ID}" ] && [ "${WORK_ID}" = "${META_ID}" ] && [ -f "${GENESIS_BLOCK}" ] && [ -f "${STATE_TLS_CA}" ] && [ -f "${OPERATOR_TLS_CA}" ] && [ -n "$(ls -A "${ORDERER_CERT_DIR}" 2>/dev/null || true)" ]; then
  echo ">>> Fabric crypto material, genesis block, and volumes match cluster (${WORK_ID}); skipping generation."
  exit 0
fi

echo ">>> Fresh or mismatched Fabric state detected; resetting stale runtime volumes and regenerating crypto..."
rm -rf "${WORK_DIR}/crypto-config" "${WORK_DIR}/channel-artifacts"
mkdir -p "${WORK_DIR}/channel-artifacts" "${META_DIR}"

for d in /data/*; do
  if [ -d "${d}" ]; then
    echo ">>> Clearing stale volume data in ${d}..."
    find "${d}" -mindepth 1 -delete
  fi
done

cryptogen generate --config="${WORK_DIR}/crypto-config.yaml" --output="${WORK_DIR}/crypto-config"

FABRIC_CFG_PATH="${WORK_DIR}" configtxgen \
  -profile LandChannelGenesis \
  -outputBlock "${GENESIS_BLOCK}" \
  -channelID "${CHANNEL_NAME}"

NEW_CLUSTER_ID="$(cat /proc/sys/kernel/random/uuid)"
echo "${NEW_CLUSTER_ID}" > "${WORK_CLUSTER_FILE}"
echo "${NEW_CLUSTER_ID}" > "${META_CLUSTER_FILE}"
echo ">>> Fabric crypto material and genesis block ready (cluster=${NEW_CLUSTER_ID})."
