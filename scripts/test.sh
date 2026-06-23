#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

MODE="${1:-unit}"

case "${MODE}" in
  unit)
    go test -race -coverprofile=coverage.out ./...
    ;;
  integration)
    if [ -f scripts/wait-for-fabric.sh ]; then
      scripts/wait-for-fabric.sh || {
        echo "Fabric not available; running integration tests (will skip if unreachable)"
      }
    fi
    go test -tags=fabric_integration -race -count=1 ./test/fabric_integration/...
    ;;
  all)
    go test -race -coverprofile=coverage.out ./...
    go test -tags=fabric_integration -race -count=1 ./test/fabric_integration/...
    ;;
  *)
    echo "usage: $0 [unit|integration|all]"
    exit 1
    ;;
esac

if [ "${MODE}" = "unit" ] || [ "${MODE}" = "all" ]; then
  go tool cover -func=coverage.out
fi
