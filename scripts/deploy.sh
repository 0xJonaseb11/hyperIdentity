#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "HyperIdentity chaincode deploy scaffold"
echo "Project root: ${ROOT_DIR}"
echo "Next: package and install chaincode on hyperidentity-channel"
