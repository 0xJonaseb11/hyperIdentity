#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SAMPLES_DIR="${ROOT_DIR}/fabric-samples"
NETWORK_DIR="${SAMPLES_DIR}/test-network"
CHANNEL_NAME="${FABRIC_CHANNEL_NAME:-hyperidentity-channel}"
FABRIC_SAMPLES_REF="${FABRIC_SAMPLES_REF:-v2.5.12}"
PEER_BIN="${SAMPLES_DIR}/bin/peer"

echo "HyperIdentity Fabric setup"
echo "Project root: ${ROOT_DIR}"

# shellcheck source=lib/docker-path.sh
source "${ROOT_DIR}/scripts/lib/docker-path.sh"
if ! ensure_docker_path; then
  echo "error: docker CLI not found; run make check-docker"
  exit 1
fi

if [ ! -d "${NETWORK_DIR}" ]; then
  echo "Cloning fabric-samples (${FABRIC_SAMPLES_REF})..."
  git clone --depth 1 --branch "${FABRIC_SAMPLES_REF}" https://github.com/hyperledger/fabric-samples.git "${SAMPLES_DIR}"
fi

if [ ! -f "${NETWORK_DIR}/network.sh" ]; then
  echo "fabric test-network not found at ${NETWORK_DIR}"
  exit 1
fi

if [ ! -x "${PEER_BIN}" ]; then
  echo "Installing Fabric binaries, config, and Docker images..."
  pushd "${NETWORK_DIR}" >/dev/null
  ./network.sh prereq
  popd >/dev/null
fi

if [ ! -x "${PEER_BIN}" ]; then
  echo "Fabric peer binary still missing after prereq: ${PEER_BIN}"
  exit 1
fi

pushd "${NETWORK_DIR}" >/dev/null
attempt=1
max_attempts=3
while [ "${attempt}" -le "${max_attempts}" ]; do
  if ./network.sh up createChannel -c "${CHANNEL_NAME}" -ca; then
    break
  fi
  if [ "${attempt}" -eq "${max_attempts}" ]; then
    echo "error: network.sh up failed after ${max_attempts} attempts"
    exit 1
  fi
  echo "network.sh up failed (attempt ${attempt}); retrying in 15s..."
  ./network.sh down >/dev/null 2>&1 || true
  sleep 15
  attempt=$((attempt + 1))
done
popd >/dev/null

CRYPTO_DIR="${NETWORK_DIR}/organizations/peerOrganizations/org1.example.com/users/User1@org1.example.com/msp"
ORG2_CRYPTO_DIR="${NETWORK_DIR}/organizations/peerOrganizations/org2.example.com/users/User1@org2.example.com/msp"
if [ ! -f "${CRYPTO_DIR}/signcerts/cert.pem" ]; then
  echo "expected fabric crypto material was not generated"
  exit 1
fi

if [ ! -f "${ORG2_CRYPTO_DIR}/signcerts/cert.pem" ]; then
  echo "expected Org2 crypto material was not generated"
  exit 1
fi

echo "Network is up on channel ${CHANNEL_NAME}"
echo "Org1 crypto material: ${CRYPTO_DIR}"
echo "Org2 crypto material: ${ORG2_CRYPTO_DIR}"
echo "Org2 peer endpoint: peer0.org2.example.com:9051"
echo "Fabric peer: ${PEER_BIN}"
echo "Next: make deploy"
echo "Cross-border deploy: make deploy-cross-border"
