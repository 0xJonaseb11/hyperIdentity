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

check_fabric_identity() {
  local did payload issue_body get_body attempt http_code
  did="did:hyperidentity:$(openssl rand -hex 32)"
  payload="$(cat <<EOF
{"id":"${did}","givenNames":["ProdSmoke"],"familyName":"Test","birthDate":631152000,"nationality":"US","issuingCountry":"US"}
EOF
)"
  issue_body="$(curl -s -w "\n%{http_code}" -X POST \
    -H "Content-Type: application/json" \
    -H "X-API-Key: ${API_KEY}" \
    -d "${payload}" \
    "${API_URL}/api/v1/identities")"
  http_code="${issue_body##*$'\n'}"
  issue_body="${issue_body%$'\n'*}"
  if [ "${http_code}" -lt 200 ] || [ "${http_code}" -ge 300 ]; then
    echo "error: POST /api/v1/identities failed (HTTP ${http_code}): ${issue_body}"
    "${ROOT_DIR}/scripts/compose.sh" -f "${COMPOSE}" --profile api logs api || true
    return 1
  fi
  echo "${issue_body}" | grep -q "\"id\":\"${did}\"" || {
    echo "error: issue identity unexpected response: ${issue_body}"
    return 1
  }
  echo "Fabric issue identity OK (${did})"

  for attempt in $(seq 1 12); do
    if get_body="$(curl -sf -H "X-API-Key: ${API_KEY}" "${API_URL}/api/v1/identities/${did}")"; then
      if echo "${get_body}" | grep -q "\"id\":\"${did}\""; then
        echo "Fabric get identity OK"
        return 0
      fi
    fi
    sleep 2
  done
  echo "error: GET /api/v1/identities/${did} failed after issue: ${get_body:-empty}"
  return 1
}

wait_for_ready() {
  echo "Waiting for API ready (Redis, max $((ATTEMPTS * SLEEP_SECS))s)..."
  local body
  for i in $(seq 1 "${ATTEMPTS}"); do
    body="$(curl -s "${API_URL}/ready")"
    if echo "${body}" | grep -q '"status":"ready"'; then
      echo "API ready OK (attempt ${i})"
      return 0
    fi
    if [ "${i}" -eq "${ATTEMPTS}" ]; then
      echo "error: /ready timed out; last response: ${body}"
      "${ROOT_DIR}/scripts/compose.sh" -f "${COMPOSE}" --profile api logs api || true
      return 1
    fi
    sleep "${SLEEP_SECS}"
  done
}

wait_for_ready
check_jurisdictions
check_docs
check_fabric_identity

echo "Production stack smoke passed"
