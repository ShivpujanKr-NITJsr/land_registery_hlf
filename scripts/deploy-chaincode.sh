#!/usr/bin/env bash
set -euo pipefail

CHANNEL_NAME="landchannel"
CC_NAME="landregistry"
CC_VERSION="1.0"
CC_SEQUENCE="1"
CC_PATH="/opt/gopath/src/github.com/hyperledger/fabric/peer/chaincode/land-registry"
ORDERER_CA="/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/ordererOrganizations/land.com/orderers/orderer.land.com/msp/tlscacerts/tlsca.land.com-cert.pem"
STATE_TLS_CA="/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/stategov.land.com/peers/peer0.stategov.land.com/tls/ca.crt"
OPERATOR_TLS_CA="/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/operator.land.com/peers/peer0.operator.land.com/tls/ca.crt"
ENDORSEMENT_POLICY="AND('StateGovMSP.peer','LandOperatorMSP.peer')"

echo ">>> Vendoring Go chaincode dependencies..."
pushd "${CC_PATH}" >/dev/null
GO111MODULE=on go mod tidy
GO111MODULE=on go mod vendor
popd >/dev/null

echo ">>> Packaging chaincode ${CC_NAME}..."
peer lifecycle chaincode package ${CC_NAME}.tar.gz \
  --path ${CC_PATH} \
  --lang golang \
  --label ${CC_NAME}_${CC_VERSION}

echo ">>> Installing chaincode on StateGov peer (peer0.stategov.land.com)..."
export CORE_PEER_LOCALMSPID="StateGovMSP"
export CORE_PEER_TLS_ROOTCERT_FILE="${STATE_TLS_CA}"
export CORE_PEER_MSPCONFIGPATH="/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/stategov.land.com/users/Admin@stategov.land.com/msp"
export CORE_PEER_ADDRESS="peer0.stategov.land.com:7051"
peer lifecycle chaincode install ${CC_NAME}.tar.gz

echo ">>> Installing chaincode on LandOperator peer (peer0.operator.land.com)..."
export CORE_PEER_LOCALMSPID="LandOperatorMSP"
export CORE_PEER_TLS_ROOTCERT_FILE="${OPERATOR_TLS_CA}"
export CORE_PEER_MSPCONFIGPATH="/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/operator.land.com/users/Admin@operator.land.com/msp"
export CORE_PEER_ADDRESS="peer0.operator.land.com:9051"
peer lifecycle chaincode install ${CC_NAME}.tar.gz

PACKAGE_ID=$(peer lifecycle chaincode queryinstalled --output json | jq -r ".installed_chaincodes[] | select(.label==\"${CC_NAME}_${CC_VERSION}\") | .package_id")
if [ -z "${PACKAGE_ID}" ]; then
  echo "ERROR: Could not find package ID for ${CC_NAME}_${CC_VERSION}"
  exit 1
fi
echo ">>> Package ID: ${PACKAGE_ID}"

echo ">>> Approving chaincode for LandOperatorMSP..."
peer lifecycle chaincode approveformyorg \
  -o orderer.land.com:7050 \
  --ordererTLSHostnameOverride orderer.land.com \
  --tls --cafile "${ORDERER_CA}" \
  --channelID ${CHANNEL_NAME} \
  --name ${CC_NAME} \
  --version ${CC_VERSION} \
  --package-id "${PACKAGE_ID}" \
  --sequence ${CC_SEQUENCE} \
  --signature-policy "${ENDORSEMENT_POLICY}"

echo ">>> Approving chaincode for StateGovMSP..."
export CORE_PEER_LOCALMSPID="StateGovMSP"
export CORE_PEER_TLS_ROOTCERT_FILE="${STATE_TLS_CA}"
export CORE_PEER_MSPCONFIGPATH="/opt/gopath/src/github.com/hyperledger/fabric/peer/network/crypto-config/peerOrganizations/stategov.land.com/users/Admin@stategov.land.com/msp"
export CORE_PEER_ADDRESS="peer0.stategov.land.com:7051"
peer lifecycle chaincode approveformyorg \
  -o orderer.land.com:7050 \
  --ordererTLSHostnameOverride orderer.land.com \
  --tls --cafile "${ORDERER_CA}" \
  --channelID ${CHANNEL_NAME} \
  --name ${CC_NAME} \
  --version ${CC_VERSION} \
  --package-id "${PACKAGE_ID}" \
  --sequence ${CC_SEQUENCE} \
  --signature-policy "${ENDORSEMENT_POLICY}"

echo ">>> Checking commit readiness..."
peer lifecycle chaincode checkcommitreadiness \
  --channelID ${CHANNEL_NAME} \
  --name ${CC_NAME} \
  --version ${CC_VERSION} \
  --sequence ${CC_SEQUENCE} \
  --signature-policy "${ENDORSEMENT_POLICY}" \
  --output json

echo ">>> Committing chaincode definition to ${CHANNEL_NAME} (targeting both org peers)..."
peer lifecycle chaincode commit \
  -o orderer.land.com:7050 \
  --ordererTLSHostnameOverride orderer.land.com \
  --tls --cafile "${ORDERER_CA}" \
  --channelID ${CHANNEL_NAME} \
  --name ${CC_NAME} \
  --version ${CC_VERSION} \
  --sequence ${CC_SEQUENCE} \
  --signature-policy "${ENDORSEMENT_POLICY}" \
  --peerAddresses peer0.stategov.land.com:7051 --tlsRootCertFiles "${STATE_TLS_CA}" \
  --peerAddresses peer0.operator.land.com:9051 --tlsRootCertFiles "${OPERATOR_TLS_CA}"

echo ">>> Querying committed chaincode..."
peer lifecycle chaincode querycommitted --channelID ${CHANNEL_NAME} --name ${CC_NAME}
