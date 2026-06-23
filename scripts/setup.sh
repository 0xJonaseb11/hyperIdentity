#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "HyperIdentity setup scaffold"
echo "Project root: ${ROOT_DIR}"
echo "Next: bootstrap Hyperledger Fabric test-network and generate crypto material"
