#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SAMPLES_DIR="${ROOT_DIR}/fabric-samples"
NETWORK_DIR="${SAMPLES_DIR}/test-network"
CHANNEL_NAME="${FABRIC_CHANNEL_NAME:-hyperidentity-channel}"
CC_NAME="${FABRIC_CONTRACT_NAME:-hyperidentity}"

echo "HyperIdentity Fabric setup"
echo "Project root: ${ROOT_DIR}"

if [ ! -d "${NETWORK_DIR}" ]; then
  echo "Cloning fabric-samples..."
  git clone --depth 1 https://github.com/hyperledger/fabric-samples.git "${SAMPLES_DIR}"
fi

if [ ! -f "${NETWORK_DIR}/network.sh" ]; then
  echo "fabric test-network not found at ${NETWORK_DIR}"
  exit 1
fi

pushd "${NETWORK_DIR}" >/dev/null
./network.sh up createChannel -c "${CHANNEL_NAME}" -ca
popd >/dev/null

CRYPTO_DIR="${NETWORK_DIR}/organizations/peerOrganizations/org1.example.com/users/User1@org1.example.com/msp"
if [ ! -f "${CRYPTO_DIR}/signcerts/cert.pem" ]; then
  echo "expected fabric crypto material was not generated"
  exit 1
fi

echo "Network is up on channel ${CHANNEL_NAME}"
echo "Crypto material: ${CRYPTO_DIR}"
echo "Next: ./scripts/deploy.sh"
