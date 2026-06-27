#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE="${ROOT_DIR}/deployments/docker/docker-compose.prod.yaml"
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

COMPOSE_ARGS=(-f "${COMPOSE}")
if [ "${PROD_SMOKE_HOST_NETWORK:-}" = "1" ]; then
  COMPOSE_ARGS+=(-f "${ROOT_DIR}/deployments/docker/docker-compose.prod.ci.yaml")
fi

exec "${ROOT_DIR}/scripts/compose.sh" "${COMPOSE_ARGS[@]}" --profile api up -d --build
