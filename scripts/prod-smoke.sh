#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
API_URL="${PROD_SMOKE_URL:-http://localhost:8080}"
API_KEY="${PROD_SMOKE_API_KEY:-change-me-in-production}"
ATTEMPTS="${PROD_SMOKE_ATTEMPTS:-36}"
SLEEP_SECS="${PROD_SMOKE_SLEEP:-5}"
COMPOSE="${ROOT_DIR}/deployments/docker/docker-compose.prod.yaml"

"${ROOT_DIR}/scripts/prod-up.sh"

echo "Waiting for API at ${API_URL} (max $((ATTEMPTS * SLEEP_SECS))s)..."
for i in $(seq 1 "${ATTEMPTS}"); do
  if curl -sf "${API_URL}/health" >/dev/null; then
    echo "API health OK (attempt ${i})"
    break
  fi
  if [ "${i}" -eq "${ATTEMPTS}" ]; then
    echo "error: API health check timed out"
    "${ROOT_DIR}/scripts/compose.sh" -f "${COMPOSE}" --profile api logs api || true
    exit 1
  fi
  sleep "${SLEEP_SECS}"
done

check_ready() {
  local body
  body="$(curl -sf "${API_URL}/ready")"
  echo "${body}" | grep -q '"status":"ready"' || {
    echo "error: /ready unexpected response: ${body}"
    return 1
  }
  echo "API ready OK"
}

check_jurisdictions() {
  local body
  body="$(curl -sf -H "X-API-Key: ${API_KEY}" "${API_URL}/api/v1/jurisdictions")"
  echo "${body}" | grep -q '"data"' || {
    echo "error: /api/v1/jurisdictions unexpected response: ${body}"
    return 1
  }
  echo "Jurisdictions OK"
}

check_docs() {
  local body
  body="$(curl -sf "${API_URL}/api/docs")"
  echo "${body}" | grep -qi swagger || {
    echo "error: /api/docs missing swagger UI markup"
    return 1
  }
  echo "Swagger docs OK"
}

check_ready
check_jurisdictions
check_docs

echo "Production stack smoke passed"
