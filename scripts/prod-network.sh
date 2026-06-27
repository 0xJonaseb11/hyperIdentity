#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

chmod +x "${ROOT_DIR}/scripts/"*.sh "${ROOT_DIR}/scripts/lib/"*.sh 2>/dev/null || true

echo "HyperIdentity production network bootstrap"
echo "  1. Fabric test-network (Org1 + Org2, persistent until teardown)"
echo "  2. Domestic chaincode deploy (Org1 endorsement for containerized API)"
echo "  3. Export MSP material for API/K8s mounts"

"${ROOT_DIR}/scripts/setup.sh"
"${ROOT_DIR}/scripts/wait-for-fabric.sh"
"${ROOT_DIR}/scripts/deploy-domestic.sh"
"${ROOT_DIR}/scripts/export-fabric-crypto.sh"
"${ROOT_DIR}/scripts/verify-fabric-deploy.sh"

echo ""
echo "Production network is ready."
echo "  Next: make prod-up     # Redis + API on fabric_test docker network"
echo "  API:   http://localhost:8080/health"
echo "  Docs:  http://localhost:8080/api/docs"
