#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
POLICY_FILE="${ROOT_DIR}/configs/fabric/endorsement/cross-border.policy"

"${ROOT_DIR}/scripts/check-org2.sh"

if [ ! -f "${POLICY_FILE}" ]; then
  echo "error: endorsement policy not found: ${POLICY_FILE}"
  exit 1
fi

export FABRIC_SIGNATURE_POLICY
FABRIC_SIGNATURE_POLICY="$(tr -d '[:space:]' < "${POLICY_FILE}")"

if [ -z "${FABRIC_SIGNATURE_POLICY}" ]; then
  echo "error: endorsement policy file is empty: ${POLICY_FILE}"
  exit 1
fi

echo "Deploying chaincode with cross-border policy: ${FABRIC_SIGNATURE_POLICY}"
exec "${ROOT_DIR}/scripts/deploy.sh"
