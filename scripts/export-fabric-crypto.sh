#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NETWORK_DIR="${ROOT_DIR}/fabric-samples/test-network"
DEST="${ROOT_DIR}/deployments/fabric/crypto"

ORG1_USER="${NETWORK_DIR}/organizations/peerOrganizations/org1.example.com/users/User1@org1.example.com/msp"
ORG1_TLS="${NETWORK_DIR}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls"
ORG2_USER="${NETWORK_DIR}/organizations/peerOrganizations/org2.example.com/users/User1@org2.example.com/msp"
ORG2_TLS="${NETWORK_DIR}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls"

if [ ! -f "${ORG1_USER}/signcerts/cert.pem" ]; then
  echo "error: Org1 crypto not found; run make prod-setup or make setup first"
  exit 1
fi

rm -rf "${DEST}"
mkdir -p "${DEST}/org1/msp" "${DEST}/org1/tls" "${DEST}/org2/msp" "${DEST}/org2/tls"

rsync -a "${ORG1_USER}/" "${DEST}/org1/msp/"
rsync -a "${ORG1_TLS}/" "${DEST}/org1/tls/"
rsync -a "${ORG2_USER}/" "${DEST}/org2/msp/"
rsync -a "${ORG2_TLS}/" "${DEST}/org2/tls/"

# shellcheck source=lib/crypto-perms.sh
source "${ROOT_DIR}/scripts/lib/crypto-perms.sh"
normalize_fabric_crypto_permissions "${DEST}"

echo "Exported Fabric MSP material to ${DEST}"
echo "  Org1 cert: ${DEST}/org1/msp/signcerts/cert.pem"
echo "  Org2 cert: ${DEST}/org2/msp/signcerts/cert.pem"
