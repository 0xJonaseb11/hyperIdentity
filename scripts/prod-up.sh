#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CRYPTO="${ROOT_DIR}/deployments/fabric/crypto/org1/msp/signcerts/cert.pem"

# shellcheck source=lib/docker-path.sh
source "${ROOT_DIR}/scripts/lib/docker-path.sh"
ensure_docker_path || { echo "error: docker not found"; exit 1; }

if [ ! -f "${CRYPTO}" ]; then
  echo "error: production crypto not exported; run make prod-setup first"
  exit 1
fi

if ! docker network inspect fabric_test >/dev/null 2>&1; then
  echo "error: docker network fabric_test not found; run make prod-setup first"
  exit 1
fi

CRYPTO_DIR="${ROOT_DIR}/deployments/fabric/crypto"
# shellcheck source=lib/crypto-perms.sh
source "${ROOT_DIR}/scripts/lib/crypto-perms.sh"
normalize_fabric_crypto_permissions "${CRYPTO_DIR}"

# shellcheck source=lib/prod-compose.sh
source "${ROOT_DIR}/scripts/lib/prod-compose.sh"

exec "${ROOT_DIR}/scripts/compose.sh" "${PROD_COMPOSE[@]}" --profile api up -d --build
