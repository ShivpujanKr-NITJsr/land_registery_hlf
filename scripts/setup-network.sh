#!/usr/bin/env bash
set -euo pipefail

PEER_ROOT="/opt/gopath/src/github.com/hyperledger/fabric/peer"
NETWORK_DIR="${PEER_ROOT}/network"
CHANNEL_NAME="landchannel"
CC_NAME="landregistry"
GENESIS_BLOCK="${NETWORK_DIR}/channel-artifacts/${CHANNEL_NAME}.block"

ORDERER_TLS_DIR="${NETWORK_DIR}/crypto-config/ordererOrganizations/land.com/orderers/orderer.land.com/tls"
STATE_ADMIN_MSP="${NETWORK_DIR}/crypto-config/peerOrganizations/stategov.land.com/users/Admin@stategov.land.com/msp"
STATE_TLS_CA="${NETWORK_DIR}/crypto-config/peerOrganizations/stategov.land.com/peers/peer0.stategov.land.com/tls/ca.crt"
OPERATOR_ADMIN_MSP="${NETWORK_DIR}/crypto-config/peerOrganizations/operator.land.com/users/Admin@operator.land.com/msp"
OPERATOR_TLS_CA="${NETWORK_DIR}/crypto-config/peerOrganizations/operator.land.com/peers/peer0.operator.land.com/tls/ca.crt"

wait_for_orderer() {
  echo ">>> Waiting for orderer.land.com:7053..."
  for i in $(seq 1 30); do
    if osnadmin channel list \
      -o orderer.land.com:7053 \
      --ca-file "${ORDERER_TLS_DIR}/ca.crt" \
      --client-cert "${ORDERER_TLS_DIR}/server.crt" \
      --client-key "${ORDERER_TLS_DIR}/server.key" >/dev/null 2>&1; then
      echo ">>> orderer.land.com is ready."
      return 0
    fi
    sleep 2
  done
  echo "ERROR: orderer.land.com did not become ready in time."
  exit 1
}

wait_for_peer() {
  local label="$1"
  local msp_id="$2"
  local msp_dir="$3"
  local addr="$4"
  local tls_ca="$5"

  echo ">>> Waiting for ${label} (${addr})..."
  for i in $(seq 1 30); do
    if CORE_PEER_LOCALMSPID="${msp_id}" \
       CORE_PEER_MSPCONFIGPATH="${msp_dir}" \
       CORE_PEER_ADDRESS="${addr}" \
       CORE_PEER_TLS_ROOTCERT_FILE="${tls_ca}" \
       peer channel list >/dev/null 2>&1; then
      echo ">>> ${label} is ready."
      return 0
    fi
    sleep 2
  done
  echo "ERROR: ${label} did not become ready in time."
  exit 1
}

wait_for_orderer

echo ">>> Checking orderer channel membership for ${CHANNEL_NAME}..."
if osnadmin channel list \
  -o orderer.land.com:7053 \
  --ca-file "${ORDERER_TLS_DIR}/ca.crt" \
  --client-cert "${ORDERER_TLS_DIR}/server.crt" \
  --client-key "${ORDERER_TLS_DIR}/server.key" | grep -q "\"name\": \"${CHANNEL_NAME}\""; then
  echo ">>> Orderer already joined ${CHANNEL_NAME}."
else
  echo ">>> Joining orderer.land.com to ${CHANNEL_NAME}..."
  osnadmin channel join \
    --channelID "${CHANNEL_NAME}" \
    --config-block "${GENESIS_BLOCK}" \
    -o orderer.land.com:7053 \
    --ca-file "${ORDERER_TLS_DIR}/ca.crt" \
    --client-cert "${ORDERER_TLS_DIR}/server.crt" \
    --client-key "${ORDERER_TLS_DIR}/server.key"
fi

wait_for_peer "peer0.stategov.land.com" "StateGovMSP" "${STATE_ADMIN_MSP}" "peer0.stategov.land.com:7051" "${STATE_TLS_CA}"
if CORE_PEER_LOCALMSPID="StateGovMSP" \
   CORE_PEER_MSPCONFIGPATH="${STATE_ADMIN_MSP}" \
   CORE_PEER_ADDRESS="peer0.stategov.land.com:7051" \
   CORE_PEER_TLS_ROOTCERT_FILE="${STATE_TLS_CA}" \
   peer channel list | grep -qx "${CHANNEL_NAME}"; then
  echo ">>> StateGov peer already joined ${CHANNEL_NAME}."
else
  echo ">>> Joining StateGov peer to ${CHANNEL_NAME}..."
  CORE_PEER_LOCALMSPID="StateGovMSP" \
  CORE_PEER_MSPCONFIGPATH="${STATE_ADMIN_MSP}" \
  CORE_PEER_ADDRESS="peer0.stategov.land.com:7051" \
  CORE_PEER_TLS_ROOTCERT_FILE="${STATE_TLS_CA}" \
  peer channel join -b "${GENESIS_BLOCK}"
fi

wait_for_peer "peer0.operator.land.com" "LandOperatorMSP" "${OPERATOR_ADMIN_MSP}" "peer0.operator.land.com:9051" "${OPERATOR_TLS_CA}"
if CORE_PEER_LOCALMSPID="LandOperatorMSP" \
   CORE_PEER_MSPCONFIGPATH="${OPERATOR_ADMIN_MSP}" \
   CORE_PEER_ADDRESS="peer0.operator.land.com:9051" \
   CORE_PEER_TLS_ROOTCERT_FILE="${OPERATOR_TLS_CA}" \
   peer channel list | grep -qx "${CHANNEL_NAME}"; then
  echo ">>> LandOperator peer already joined ${CHANNEL_NAME}."
else
  echo ">>> Joining LandOperator peer to ${CHANNEL_NAME}..."
  CORE_PEER_LOCALMSPID="LandOperatorMSP" \
  CORE_PEER_MSPCONFIGPATH="${OPERATOR_ADMIN_MSP}" \
  CORE_PEER_ADDRESS="peer0.operator.land.com:9051" \
  CORE_PEER_TLS_ROOTCERT_FILE="${OPERATOR_TLS_CA}" \
  peer channel join -b "${GENESIS_BLOCK}"
fi

echo ">>> Checking chaincode ${CC_NAME} on ${CHANNEL_NAME}..."
if CORE_PEER_LOCALMSPID="StateGovMSP" \
   CORE_PEER_MSPCONFIGPATH="${STATE_ADMIN_MSP}" \
   CORE_PEER_ADDRESS="peer0.stategov.land.com:7051" \
   CORE_PEER_TLS_ROOTCERT_FILE="${STATE_TLS_CA}" \
   peer lifecycle chaincode querycommitted --channelID "${CHANNEL_NAME}" --name "${CC_NAME}" >/dev/null 2>&1; then
  echo ">>> Chaincode ${CC_NAME} is already committed on ${CHANNEL_NAME}."
else
  bash "${PEER_ROOT}/scripts/deploy-chaincode.sh"
fi

echo ">>> Hyperledger Fabric network setup complete."
