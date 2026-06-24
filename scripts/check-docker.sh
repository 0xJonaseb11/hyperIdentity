#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=lib/docker-path.sh
source "${ROOT_DIR}/scripts/lib/docker-path.sh"

if ! ensure_docker_path; then
  echo "error: docker CLI not found on PATH"
  echo "  Docker Desktop is installed but its CLI is not linked."
  echo "  fix: open Docker Desktop → Settings → Advanced → enable CLI tools"
  echo "  or add to your shell profile:"
  echo "    export PATH=\"/Applications/Docker.app/Contents/Resources/bin:\$PATH\""
  exit 1
fi

DOCKER_BIN="$(command -v docker)"

if ! "${DOCKER_BIN}" info >/dev/null 2>&1; then
  echo "error: docker daemon is not running (CLI: ${DOCKER_BIN})"
  echo "  start Docker Desktop and wait until it reports running"
  exit 1
fi

if "${DOCKER_BIN}" compose version >/dev/null 2>&1; then
  exit 0
fi

if command -v docker-compose >/dev/null 2>&1; then
  echo "warning: use 'docker compose' (plugin); legacy docker-compose detected"
  exit 0
fi

echo "error: docker compose is not available"
echo "  update Docker Desktop or install the compose plugin"
exit 1
