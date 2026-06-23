# Changelog

All notable changes to this project are documented in this file.

## [Unreleased]

### Added

- Identity chaincode: PII private data collection, composite status indexes, suspend lifecycle
- Credential chaincode: batch issuance with Merkle root
- CouchDB index definitions and Fabric collection config for identity PII
- Chaincode unit tests with in-memory mock stub
- Fabric test-network bootstrap in setup and deploy scripts

### Changed

- Git remote uses SSH host alias `github.com-0xjonaseb11` for pushes as 0xJonaseb11

## [0.1.0] - 2026-06-23

### Added

- Project foundation: Go module, directory scaffold, Makefile, golangci-lint config
- Chaincode contracts: identity, credential, migration (scaffold)
- API server with health and readiness endpoints
- Docker Compose, Kubernetes manifests, and deployment scripts (scaffold)
- Unit tests for identity validation and Merkle root computation
