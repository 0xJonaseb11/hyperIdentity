#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# shellcheck source=lib/prod-compose.sh
source "${ROOT_DIR}/scripts/lib/prod-compose.sh"

exec "${ROOT_DIR}/scripts/compose.sh" "${PROD_COMPOSE[@]}" --profile api down
