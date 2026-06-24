#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PEER_BIN="${ROOT_DIR}/fabric-samples/bin/peer"

if [ ! -x "${PEER_BIN}" ]; then
  echo "error: Fabric peer binary not found at ${PEER_BIN}"
  echo "  run: make setup"
  echo "  setup installs Fabric binaries via fabric-samples test-network prereq"
  exit 1
fi
