#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
API_URL="${PROD_SMOKE_URL:-http://localhost:8080}"
ATTEMPTS="${PROD_SMOKE_ATTEMPTS:-36}"
SLEEP_SECS="${PROD_SMOKE_SLEEP:-5}"

"${ROOT_DIR}/scripts/prod-up.sh"

echo "Waiting for API at ${API_URL} (max $((ATTEMPTS * SLEEP_SECS))s)..."
for i in $(seq 1 "${ATTEMPTS}"); do
  if curl -sf "${API_URL}/health" >/dev/null; then
    echo "API health OK (attempt ${i})"
    break
  fi
  if [ "${i}" -eq "${ATTEMPTS}" ]; then
    echo "error: API health check timed out"
    "${ROOT_DIR}/scripts/compose.sh" -f "${ROOT_DIR}/deployments/docker/docker-compose.prod.yaml" --profile api logs api || true
    exit 1
  fi
  sleep "${SLEEP_SECS}"
done

curl -sf "${API_URL}/ready" | grep -q '"status":"ready"'
curl -sf "${API_URL}/api/v1/jurisdictions" | grep -q '"data"'
curl -sf "${API_URL}/api/docs" | grep -qi swagger

echo "Production stack smoke passed"
