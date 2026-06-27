#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TOKEN_LABEL="${FABRIC_HSM_TOKEN_LABEL:-hyperidentity}"
KEY_LABEL="${FABRIC_HSM_KEY_LABEL:-gateway-signer}"
PIN="${FABRIC_HSM_PIN:-1234}"
SO_PIN="${FABRIC_HSM_SO_PIN:-123456}"
SLOT="${FABRIC_HSM_SLOT:-0}"
LIB="${FABRIC_HSM_LIBRARY:-/usr/lib/softhsm/libsofthsm2.so}"

if ! command -v softhsm2-util >/dev/null 2>&1; then
  echo "error: softhsm2-util not found"
  echo "  macOS:  brew install softhsm"
  echo "  Ubuntu: apt install softhsm2"
  exit 1
fi

echo "Initializing SoftHSM token (slot=${SLOT}, label=${TOKEN_LABEL})"
if softhsm2-util --show-slots 2>/dev/null | grep -q "Label: *${TOKEN_LABEL}"; then
  echo "Token ${TOKEN_LABEL} already exists; skipping init"
else
  softhsm2-util --init-token --slot "${SLOT}" --label "${TOKEN_LABEL}" \
    --pin "${PIN}" --so-pin "${SO_PIN}"
fi

KEY_DIR="${ROOT_DIR}/deployments/fabric/hsm"
mkdir -p "${KEY_DIR}"
KEY_PEM="${KEY_DIR}/gateway.key"
CERT_PEM="${KEY_DIR}/gateway.crt"

if [ ! -f "${KEY_PEM}" ]; then
  echo "Generating EC key pair for gateway signer..."
  openssl ecparam -name prime256v1 -genkey -noout -out "${KEY_PEM}"
  openssl req -new -x509 -key "${KEY_PEM}" -out "${CERT_PEM}" -days 3650 \
    -subj "/CN=hyperidentity-gateway"
fi

if command -v pkcs11-tool >/dev/null 2>&1; then
  echo "Importing key into SoftHSM (label=${KEY_LABEL})..."
  pkcs11-tool --module "${LIB}" --login --pin "${PIN}" \
    --write-object "${KEY_PEM}" --type privkey --label "${KEY_LABEL}" \
    --id 01 2>/dev/null || echo "warning: key import skipped (may already exist)"
else
  echo "warning: pkcs11-tool not found; import ${KEY_PEM} manually"
fi

echo ""
echo "SoftHSM ready. Set for production API build:"
echo "  export FABRIC_HSM_ENABLED=true"
echo "  export FABRIC_HSM_LIBRARY=${LIB}"
echo "  export FABRIC_HSM_PIN=${PIN}"
echo "  export FABRIC_HSM_TOKEN_LABEL=${TOKEN_LABEL}"
echo "  export FABRIC_HSM_KEY_LABEL=${KEY_LABEL}"
echo "  make build-hsm-api"
