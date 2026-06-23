#!/usr/bin/env bash
set -euo pipefail

HOST="${FABRIC_PEER_ENDPOINT:-localhost:7051}"
TIMEOUT_SECS="${FABRIC_WAIT_TIMEOUT:-120}"
INTERVAL=2

echo "Waiting for Fabric peer at ${HOST} (timeout ${TIMEOUT_SECS}s)..."

elapsed=0
while [ "${elapsed}" -lt "${TIMEOUT_SECS}" ]; do
  if nc -z "${HOST%:*}" "${HOST##*:}" 2>/dev/null; then
    echo "Fabric peer is reachable"
    exit 0
  fi
  sleep "${INTERVAL}"
  elapsed=$((elapsed + INTERVAL))
done

echo "Timed out waiting for Fabric peer at ${HOST}"
exit 1
