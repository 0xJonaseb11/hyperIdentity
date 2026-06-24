#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=lib/docker-path.sh
source "${ROOT_DIR}/scripts/lib/docker-path.sh"

ensure_docker_path
exec docker compose "$@"
