#!/usr/bin/env bash

normalize_fabric_crypto_permissions() {
  local dest="$1"

  if [ ! -d "${dest}" ]; then
    echo "error: crypto directory not found: ${dest}"
    return 1
  fi

  if chmod -R a+rX "${dest}" 2>/dev/null; then
    return 0
  fi

  local root_dir
  root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
  # shellcheck source=docker-path.sh
  source "${root_dir}/scripts/lib/docker-path.sh"
  if ! ensure_docker_path; then
    echo "error: cannot normalize crypto permissions at ${dest}"
    return 1
  fi

  docker run --rm -v "${dest}:/crypto:rw" alpine:3.21 chmod -R a+rX /crypto
}
