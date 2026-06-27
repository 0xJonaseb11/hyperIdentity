#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
STAGING="${ROOT_DIR}/.chaincode-build"

rm -rf "${STAGING}"
mkdir -p "${STAGING}/internal"

cp "${ROOT_DIR}/go.mod" "${ROOT_DIR}/go.sum" "${STAGING}/"
cp "${ROOT_DIR}/cmd/chaincode/main.go" "${STAGING}/main.go"

rsync -a --exclude='*_test.go' "${ROOT_DIR}/internal/chaincode/" "${STAGING}/internal/chaincode/"
rsync -a --exclude='*_test.go' "${ROOT_DIR}/internal/pkg/" "${STAGING}/internal/pkg/"

echo "Packaged chaincode at ${STAGING}"
