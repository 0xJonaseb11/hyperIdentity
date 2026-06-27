#!/usr/bin/env bash

if [ -z "${ROOT_DIR:-}" ]; then
  ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
fi

PROD_COMPOSE=( -f "${ROOT_DIR}/deployments/docker/docker-compose.prod.yaml" )

if [ "${PROD_SMOKE_HOST_NETWORK:-}" = "1" ]; then
  PROD_COMPOSE+=( -f "${ROOT_DIR}/deployments/docker/docker-compose.prod.ci.yaml" )
fi
