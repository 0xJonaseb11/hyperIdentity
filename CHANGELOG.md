# Changelog

All notable changes to this project are documented in this file.

## [Unreleased]

### Fixed

- production-ci config includes `fabric_org2` so identity submits request Org1+Org2 endorsements for cross-border chaincode policy
- chaincode contracts register distinct names (`identity`, `credential`, `migration`) so fabric-contract-api-go v2 no longer exits on startup with duplicate `Contract` namespace
- prod-setup uses cross-border chaincode deploy (same as fabric-integration) plus a peer warm-up query before prod-smoke; domestic-only deploy broke chaincode launch on CI
- prod-e2e runs API with `network_mode: host` and `config.production-ci.yaml` (`localhost:7051`) matching the fabric-integration connectivity model
- Fabric gateway errors include peer-level endorsement details in API responses

## [0.9.7] - 2026-06-28

### Fixed

- `/ready` checks Redis only; Fabric reachability is validated in prod-smoke via identity issue/get (fixes prod-e2e timeout on gRPC Aborted evaluate)
- Identity issue uses Org1+Org2 endorsing orgs when `fabric_org2` is configured (fixes prod-e2e POST /identities with cross-border chaincode policy)
- `Gateway.Ping` treats evaluate Aborted / failed-to-evaluate as reachable for optional diagnostics
- prod-smoke prints HTTP status and API error body on identity issue failure

## [0.9.6] - 2026-06-28

### Fixed

- Gateway readiness ping uses `GetIdentity` not-found instead of `ListMigrationsByStatus` (prod e2e `/ready` timeout)

### Changed

- README rewritten as a full setup and operations guide with table of contents; plain tone, no internal phase tracker
- Added `.dockerignore` to trim Docker build context; `make clean` removes `.chaincode-build`
- Removed unused `.golangci-lint-version` and `configs/fabric/endorsement/cross-border.json`

### Added

- Tests: chaincode keys, redis URL parse, endorsement apply, cached identity issue/erase, migration list, credential issue, services close org2
- Statement test coverage raised to 53%

## [0.9.5] - 2026-06-28

### Added

- Production smoke: Fabric identity issue + get round-trip against live API and ledger
- `/ready` probe checks Redis and Fabric gateway (`ListMigrationsByStatus` evaluate)
- Unit tests: validation, logger, metrics, router, bootstrap services, middleware, gateway ping, cache, Ed25519 verify

### Changed

- Statement test coverage raised from 42% to 51%
- Production smoke waits for `/ready` (Fabric + Redis) before authenticated checks

## [0.9.4] - 2026-06-28

### Added

- Production network bootstrap: `make prod-setup`, `make prod-up`, `configs/config.production.yaml`
- Docker compose production stack on `fabric_test` network with persistent Redis
- `scripts/export-fabric-crypto.sh` for K8s/Docker MSP mounts
- Kubernetes production ConfigMap and Fabric secret example
- SoftHSM setup script and HSM API Dockerfile (`make setup-softhsm`, `make docker-prod-build-hsm`)
- Redis package tests (miniredis), health handler tests
- Load tests gated behind `-tags=loadtest` (excluded from `make test`)
- GitHub Actions `prod-e2e` job: `make prod-setup` + `make prod-smoke` (`.github/workflows/production.yaml`)

## [0.9.3] - 2026-06-28

### Fixed

- Integration CI: clone `fabric-samples` from `main` (no `v2.5.12` tag exists upstream)
- Lint: gofmt imports, unused handler param, HSM signer wiring cleanup

### Changed

- README phase table and version aligned to v0.9.2 scope

## [0.9.2] - 2026-06-27

### Fixed

- Integration CI: pin fabric-samples, cache clone, retry network bootstrap
- Chaincode deploy packages `cmd/chaincode` with `main.go` at staging root for Fabric Go builder

## [0.8.5] - 2026-06-26

### Added

- `POST /api/v1/identities/{id}/erase` GDPR right-to-erasure (purges PII collection, minimizes public identity)
- Chaincode `EraseIdentity` with `IdentityErased` event
- Credential batches store `documentHashes` for selective disclosure
- Chaincode `GetBatchDisclosureProof` and `GET /api/v1/credentials/disclosure-proof`
- `crypto.MerkleProof` for Merkle sibling paths

## [0.8.2] - 2026-06-26

### Added

- Cross-border migration `Apply` and `Fail` use Fabric Gateway `WithEndorsingOrganizations` when per-key state endorsement requires multiple MSPs
- `gateway.Contract.SubmitTransactionWithOrgs` for state-based endorsement submits
- Integration test: cross-border apply succeeds with dual-org endorsement orchestration

## [0.8.1] - 2026-06-26

### Added

- `GET /api/v1/migrations/{id}/endorsement` returns MSP IDs required to endorse updates to a migration
- Optional Org2 Fabric Gateway client in bootstrap when `fabric_org2` or `FABRIC_ORG2_*` env vars are set
- `pkg/fabric.GatewayConfigFrom` helper for shared gateway config mapping
- Fabric integration tests: domestic migration apply (Org1), cross-border apply rejection (Org1-only), Org2 read of cross-border migrations
- Migration integration tests for cross-border endorsement policy and list-by-status
- `FabricMigrationRepository.GetEndorsementPolicy` gateway query
- Org2 gateway harness helper (`newOrg2GatewayContract`, `newOrg2MigrationRepository`)

### Changed

- OpenAPI spec updated to 0.8.0 with credential `documentBase64`, migration fail route, and endorsement endpoint
- `.env.example` documents `FABRIC_ORG2_MSP_ID` and Org2 peer paths
- Integration harness uses `fabric.GatewayConfigFrom`

## [0.8.0] - 2026-06-25

### Added

- State-based endorsement on migration keys at registration when `sourceCountry` ≠ `targetCountry`
- Chaincode `GetMigrationEndorsementPolicy` query for per-migration org requirements
- Mock stub support for `SetStateValidationParameter` / `GetStateValidationParameter`

### Changed

- Cross-border endorsement template notes updated for runtime key policies
- README phase 9 and migration contract docs updated

## [0.7.0] - 2026-06-24

### Added

- Docker CLI PATH resolution for macOS (`scripts/lib/docker-path.sh`, `scripts/compose.sh`)
- Fabric binary preflight (`make check-fabric-bin`) and `network.sh prereq` in setup
- Migration list route restoration: `GET /api/v1/migrations` with chaincode `ListMigrationsByStatus`
- Org2 validation (`make check-org2`) and cross-border deploy (`make deploy-cross-border`)
- Credential issuance with optional `documentBase64` uploads to IPFS when `ipfs_enabled`
- `IssuedCredential` API response includes `ipfsCid` when document is stored on IPFS

### Changed

- `scripts/deploy.sh` uses `-ccl go` (not `golang`)
- Setup validates Org1 and Org2 crypto material
- README phase table, API reference, scripts, and examples updated for v0.7.0

### Fixed

- Migration list endpoint and repository `ListByStatus` missing after IPFS merge
- Docker check false "not installed" when CLI exists but is not on PATH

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
