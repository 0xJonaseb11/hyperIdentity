# Changelog

All notable changes to this project are documented in this file.

## [Unreleased]

## [0.6.0] - 2026-06-24

### Added

- GitHub Actions CI: unit tests and golangci-lint on pull requests
- Docker preflight checks (`make check-docker`) before compose and Fabric setup
- Cross-border migration REST API: register, get, apply (chaincode + handlers)
- IPFS document storage client and `POST /api/v1/documents` endpoint
- Migration list by status: `GET /api/v1/migrations?status=PENDING`
- Fail migration workflow: `POST /api/v1/migrations/{id}/fail`
- CouchDB index for migration status and country queries
- Cross-border endorsement policy templates and optional `FABRIC_SIGNATURE_POLICY` on deploy

### Changed

- Router restores migration routes (fix from IPFS merge)
- README phase table, troubleshooting, and roadmap updated

## [0.5.0] - 2026-06-24

### Added

- Sanctions oracle HTTP client (`POST /v1/check`) with Redis cache (24h TTL)
- Sanctions screening in verification flow (loads PII from chaincode when `sanctions_enabled`)
- Prometheus metrics registry: HTTP requests, verify duration, sanctions counters
- Metrics server on `metrics_port` (default 9090) when `metrics_enabled`
- Identity repository `GetPII` for private data collection reads
- Benchmarks: Merkle root, issue input validation, sanctions cache key (`make bench`)

### Changed

- Verification response includes `sanctionsClear` field
- Metrics use injected registry (no global default)
- Config: `sanctions_enabled`, `sanctions_api_key`, `sanctions_cache_ttl`, `metrics_enabled`, `metrics_port`

## [0.4.0] - 2026-06-24

### Added

- Docker Compose stack: Redis always-on, API behind `api` profile with healthchecks
- `configs/config.docker.yaml` for containerized API (host peer via `host.docker.internal`)
- `.env.example` template for local development
- `deployments/docker/docker-compose.dev.yaml` dev stack without profiles
- `deployments/docker/Dockerfile.api` with wget-based healthcheck
- Fabric scripts: `teardown.sh`, `wait-for-fabric.sh`, hardened `setup.sh` and `deploy.sh`
- `scripts/test.sh` modes: `unit`, `integration`, `all`
- Integration test harness in `test/fabric_integration/` (`fabric_integration` build tag)
- Kubernetes manifests: API deployment with probes, Redis, ConfigMap, Services
- Makefile targets: `setup`, `teardown`, `integration-test`, `docker-up-api`, `docker-dev`, `k8s-apply`

### Changed

- Integration tests moved from `test/integration/` to `test/fabric_integration/`
- README expanded with project status, features, commands, and API examples

## [0.3.0] - 2026-06-23

### Added

- REST API v1: identity, credential, and verification endpoints
- API bootstrap with config, Fabric services, Redis, and middleware chain
- Bearer/`X-API-Key` auth middleware (optional via `api_key` config)
- Per-IP rate limiting middleware (`rate_limit_rps`)
- OpenAPI 3.0 spec at `configs/api/openapi.yaml`

## [0.2.0] - 2026-06-23

### Added

- Config loader with validation and environment overrides (`pkg/config`)
- Fabric Gateway connection via TLS and X.509 identity (`pkg/fabric`)
- Gateway contract client with mock support for testing
- Fabric-backed identity and credential repositories
- Redis read-through cache for identity lookups (5-minute TTL)
- Client bootstrap wiring config, gateway, redis, and services

### Changed

- `configs/config.yaml` now includes Fabric peer TLS and keystore paths for test-network

## [0.1.0] - 2026-06-23

### Added

- Project foundation: Go module, directory scaffold, Makefile, golangci-lint config
- Chaincode contracts: identity, credential, migration with PII private data collection
- Credential batch issuance with Merkle root
- CouchDB index definitions and Fabric collection config for identity PII
- API server with health and readiness endpoints
- Docker Compose, Kubernetes manifests, and deployment scripts
- Chaincode unit tests with in-memory mock stub
- Fabric test-network bootstrap in setup and deploy scripts

### Changed

- Git remote uses SSH host alias `github.com-0xjonaseb11` for pushes as 0xJonaseb11
