#!/usr/bin/env bash

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROD_COMPOSE=( -f "${ROOT_DIR}/deployments/docker/docker-compose.prod.yaml" )

if [ "${PROD_SMOKE_HOST_NETWORK:-}" = "1" ]; then
  PROD_COMPOSE+=( -f "${ROOT_DIR}/deployments/docker/docker-compose.prod.ci.yaml" )
fi
