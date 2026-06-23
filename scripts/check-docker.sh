#!/usr/bin/env bash
set -euo pipefail

if ! command -v docker >/dev/null 2>&1; then
  echo "error: docker is not installed or not on PATH"
  echo "  install Docker Desktop: https://docs.docker.com/desktop/"
  echo "  on macOS, ensure /usr/local/bin or /Applications/Docker.app is on PATH"
  exit 1
fi

if ! docker info >/dev/null 2>&1; then
  echo "error: docker daemon is not running"
  echo "  start Docker Desktop and wait until it is ready"
  exit 1
fi

if docker compose version >/dev/null 2>&1; then
  exit 0
fi

if docker-compose version >/dev/null 2>&1; then
  echo "warning: use 'docker compose' (plugin); legacy docker-compose detected"
  exit 0
fi

echo "error: docker compose is not available"
echo "  update Docker Desktop or install the compose plugin"
exit 1
