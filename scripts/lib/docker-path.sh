#!/usr/bin/env bash

ensure_docker_path() {
  if command -v docker >/dev/null 2>&1; then
    return 0
  fi

  local candidates=(
    "/usr/bin/docker"
    "/usr/local/bin/docker"
    "/opt/homebrew/bin/docker"
    "/Applications/Docker.app/Contents/Resources/bin/docker"
    "${HOME}/.docker/bin/docker"
  )

  for candidate in "${candidates[@]}"; do
    if [ -x "${candidate}" ]; then
      export PATH="$(dirname "${candidate}"):${PATH}"
      return 0
    fi
  done

  return 1
}

docker_bin() {
  ensure_docker_path || return 1
  command -v docker
}
