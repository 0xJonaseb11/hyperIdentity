#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NETWORK_DIR="${ROOT_DIR}/fabric-samples/test-network"
PEER_BIN="${ROOT_DIR}/fabric-samples/bin/peer"
CHANNEL_NAME="${FABRIC_CHANNEL_NAME:-hyperidentity-channel}"
CC_NAME="${FABRIC_CONTRACT_NAME:-hyperidentity}"
PROBE_DID="did:hyperidentity:0000000000000000000000000000000000000000000000000000000000000000"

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

echo "Warming chaincode ${CC_NAME} on ${CHANNEL_NAME}..."
set +e
output="$("${PEER_BIN}" chaincode query \
  -C "${CHANNEL_NAME}" \
  -n "${CC_NAME}" \
  -c "{\"Args\":[\"GetIdentity\",\"${PROBE_DID}\"]}" 2>&1)"
status=$?
set -e

if [ "${status}" -eq 0 ]; then
  echo "Chaincode warm OK"
  exit 0
fi

if echo "${output}" | grep -qi "not found\|does not exist"; then
  echo "Chaincode warm OK (probe identity not found)"
  exit 0
fi

if echo "${output}" | grep -qi "container exited with 1\|could not launch chaincode"; then
  echo "Chaincode container logs (last 50 lines per dev peer chaincode container):"
  docker ps -a --format '{{.Names}}' | grep -E 'dev-peer.*hyperidentity' | while read -r name; do
    echo "--- ${name} ---"
    docker logs "${name}" 2>&1 | tail -50 || true
  done
fi

echo "error: chaincode warm failed: ${output}"
exit 1
