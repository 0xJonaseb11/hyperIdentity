#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NETWORK_DIR="${ROOT_DIR}/fabric-samples/test-network"
PEER_BIN="${ROOT_DIR}/fabric-samples/bin/peer"
CHANNEL_NAME="${FABRIC_CHANNEL_NAME:-hyperidentity-channel}"
CC_NAME="${FABRIC_CONTRACT_NAME:-hyperidentity}"

if [ ! -x "${PEER_BIN}" ]; then
  echo "error: peer binary not found at ${PEER_BIN}"
  exit 1
fi

export FABRIC_CFG_PATH="${NETWORK_DIR}/../config"
export CORE_PEER_LOCALMSPID=Org1MSP
export CORE_PEER_TLS_ENABLED=true
export CORE_PEER_ADDRESS=localhost:7051
export CORE_PEER_TLS_ROOTCERT_FILE="${NETWORK_DIR}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt"
export CORE_PEER_MSPCONFIGPATH="${NETWORK_DIR}/organizations/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp"

echo "Committed chaincode on ${CHANNEL_NAME}:"
"${PEER_BIN}" lifecycle chaincode querycommitted \
  --channelID "${CHANNEL_NAME}" \
  --name "${CC_NAME}" \
  --output json
