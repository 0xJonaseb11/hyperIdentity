#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NETWORK_DIR="${ROOT_DIR}/fabric-samples/test-network"
CHANNEL_NAME="${FABRIC_CHANNEL_NAME:-hyperidentity-channel}"
CC_NAME="${FABRIC_CONTRACT_NAME:-hyperidentity}"
CC_VERSION="${FABRIC_CC_VERSION:-1.0}"
CC_SEQUENCE="${FABRIC_CC_SEQUENCE:-1}"
CC_SRC="${ROOT_DIR}/.chaincode-build"
COLLECTIONS_CFG="${FABRIC_COLLECTIONS_CFG:-${ROOT_DIR}/configs/fabric/collections/identity-pii.json}"
SIGNATURE_POLICY="${FABRIC_SIGNATURE_POLICY:-}"
PEER_BIN="${ROOT_DIR}/fabric-samples/bin/peer"

"${ROOT_DIR}/scripts/package-chaincode.sh"

if [ ! -f "${CC_SRC}/main.go" ]; then
  echo "error: packaged chaincode missing main.go at ${CC_SRC}"
  exit 1
fi

if [ ! -f "${NETWORK_DIR}/network.sh" ]; then
  echo "Run scripts/setup.sh first to bootstrap fabric test-network"
  exit 1
fi

chmod +x "${ROOT_DIR}/scripts/package-chaincode.sh"

if [ ! -x "${PEER_BIN}" ]; then
  echo "error: Fabric peer binary not found at ${PEER_BIN}"
  echo "  run: make setup"
  exit 1
fi

if [ ! -f "${COLLECTIONS_CFG}" ]; then
  echo "collection config not found: ${COLLECTIONS_CFG}"
  exit 1
fi

pushd "${NETWORK_DIR}" >/dev/null
DEPLOY_ARGS=(
  -ccn "${CC_NAME}"
  -ccp "${CC_SRC}"
  -ccl go
  -ccv "${CC_VERSION}"
  -ccs "${CC_SEQUENCE}"
  -c "${CHANNEL_NAME}"
  -cccg "${COLLECTIONS_CFG}"
)

if [ -n "${SIGNATURE_POLICY}" ]; then
  DEPLOY_ARGS+=(-ccep "${SIGNATURE_POLICY}")
fi

./network.sh deployCC "${DEPLOY_ARGS[@]}"
popd >/dev/null

echo "Deployed chaincode ${CC_NAME} v${CC_VERSION} (seq ${CC_SEQUENCE}) on ${CHANNEL_NAME}"
