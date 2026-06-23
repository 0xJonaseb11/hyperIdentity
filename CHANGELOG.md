# Changelog

All notable changes to this project are documented in this file.

## [Unreleased]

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
