#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NETWORK_DIR="${ROOT_DIR}/fabric-samples/test-network"
ORG2_USER_MSP="${NETWORK_DIR}/organizations/peerOrganizations/org2.example.com/users/User1@org2.example.com/msp"
ORG2_PEER_TLS="${NETWORK_DIR}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt"

if [ ! -f "${NETWORK_DIR}/network.sh" ]; then
  echo "error: fabric test-network not found; run make setup"
  exit 1
fi

if [ ! -f "${ORG2_USER_MSP}/signcerts/cert.pem" ]; then
  echo "error: Org2 crypto material not found at ${ORG2_USER_MSP}"
  echo "  run: make setup"
  exit 1
fi

if [ ! -f "${ORG2_PEER_TLS}" ]; then
  echo "error: Org2 peer TLS cert not found at ${ORG2_PEER_TLS}"
  exit 1
fi

echo "Org2 peer ready: peer0.org2.example.com:9051"
echo "Org2 user cert: ${ORG2_USER_MSP}/signcerts/cert.pem"
