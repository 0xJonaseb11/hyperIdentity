#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NETWORK_DIR="${ROOT_DIR}/fabric-samples/test-network"
CHANNEL_NAME="${FABRIC_CHANNEL_NAME:-hyperidentity-channel}"

if [ ! -f "${NETWORK_DIR}/network.sh" ]; then
  echo "fabric test-network not found; nothing to tear down"
  exit 0
fi

pushd "${NETWORK_DIR}" >/dev/null
./network.sh down
popd >/dev/null

echo "Fabric test-network stopped (channel was ${CHANNEL_NAME})"
