# HyperIdentity

Cross-border digital identity and credential verification platform built on Hyperledger Fabric.

## Project status

| Phase | Scope | Status |
|-------|-------|--------|
| 0 | Foundation, scaffold, chaincode stubs | Done |
| 1 | Chaincode core, PDC, batch issuance, CouchDB indexes | Done |
| 2 | Fabric Gateway client, repositories, Redis cache | Done |
| 3 | REST API v1, auth, rate limiting, OpenAPI | Done |
| 4 | Docker stack, scripts, integration tests, Kubernetes | Done |
| 5 | Sanctions oracle, Prometheus metrics, benchmarks | Done |
| 6 | CI, Docker checks, migration API, IPFS documents | Done |
| 7 | Migration list/fail, CouchDB index, endorsement templates | Done |
| 8 | Deploy hardening, Org2 cross-border deploy, credential IPFS | Done |
| 9 | State-based endorsement on migration keys at runtime | Done |
| 10 | Migration endorsement policy REST API | Done |
| 11 | Org2 gateway client + cross-border apply integration tests | Done |
| 12 | Dual-org migration apply via state endorsement orchestration | Done |
| 13 | Multi-jurisdiction validator registry + REST API | Done |
| 14 | Identity/credential cross-border state endorsement | Done |
| 15 | GDPR erasure + credential selective disclosure proofs | Done |
| 16 | Swagger UI + embedded OpenAPI spec | Done |
| 17 | Load test harness + CI latency gates | Done |
| 18 | HSM PKCS#11 gateway signing (production build `-tags=hsm`) | Done |
| 19 | Production network stack + K8s secrets + SoftHSM | Done |
| 20 | Prod smoke Fabric round-trip, `/ready` Fabric probe, coverage push | Done |

**Version:** 0.9.5 (see [CHANGELOG.md](CHANGELOG.md))

## Features supported now

### Chaincode (Hyperledger Fabric)

- CouchDB indexes: `configs/couchdb/indexes/` (identity, credential, migration)
- Private data collection: `configs/fabric/collections/identity-pii.json` (`identityPII`, Org1+Org2 policy)
- Cross-border endorsement templates: `configs/fabric/endorsement/`
- **Identity contract**
  - Issue identity with public state on ledger and PII in `identityPII` private data collection
  - Get public identity, suspend identity, get PII (collection-scoped), GDPR erasure
  - State-based cross-border endorsement when `nationality` ≠ `issuingCountry`
  - Composite keys for status and issuing-country queries
- **Credential contract**
  - Issue single credential with optional `documentHash` (SHA-256 of backing document)
  - Batch credential issuance with Merkle root and selective disclosure proofs
  - State-based cross-border endorsement when `holderCountry` ≠ `issuerCountry`
  - Get credential by ID
- **Migration contract**
  - Register, get, apply, and fail cross-border migrations
  - List migrations by status (`PENDING`, `APPLIED`, `FAILED`) via composite-key query
  - State-based endorsement on migration keys (`Org1MSP` + `Org2MSP`) when source and target countries differ
- **Events** on identity, credential, and migration lifecycle operations
- **Unit tests** with in-memory mock stub

### Client layer

- YAML config loader with validation and environment overrides
- Fabric Gateway connection (TLS + X.509 identity or PKCS#11 HSM via `FABRIC_HSM_*`); optional second gateway for Org2 (`fabric_org2` / `FABRIC_ORG2_*`)
- Fabric-backed identity, credential, and migration repositories
- Cross-border migration apply/fail submit with `WithEndorsingOrganizations` when per-key policy requires multiple MSPs
- Redis read-through cache for identity lookups (5-minute TTL, configurable)
- Sanctions oracle HTTP client with 24h Redis cache
- IPFS HTTP store for off-chain document storage (`ipfs_enabled`)
- Credential issuance uploads to IPFS when `documentBase64` is provided and IPFS is enabled
- Prometheus metrics registry (injected, no globals)
- Bootstrap wiring: config → Redis → gateway → services

### REST API v1

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness probe |
| GET | `/ready` | Readiness (Redis + Fabric connectivity) |
| GET | `/api/v1/identities/{id}` | Get public identity |
| POST | `/api/v1/identities` | Issue identity |
| POST | `/api/v1/identities/{id}/erase` | GDPR erasure (purge PII, minimize public state) |
| GET | `/api/v1/credentials/{id}` | Get credential |
| GET | `/api/v1/credentials/disclosure-proof` | Merkle disclosure proof for batch credential (`batchId`, `leafIndex`) |
| POST | `/api/v1/credentials` | Issue credential (`documentHash` and/or `documentBase64` for IPFS upload) |
| POST | `/api/v1/verifications` | Verify identity (+ sanctions when enabled) |
| GET | `/api/v1/migrations` | List migrations by `status` query (default `PENDING`) |
| GET | `/api/v1/migrations/{id}` | Get migration |
| GET | `/api/v1/migrations/{id}/endorsement` | Get MSP IDs required to endorse updates to this migration |
| POST | `/api/v1/migrations` | Register migration |
| POST | `/api/v1/migrations/{id}/apply` | Apply migration |
| POST | `/api/v1/migrations/{id}/fail` | Fail migration |
| POST | `/api/v1/documents` | Store document on IPFS (when `ipfs_enabled`) |
| GET | `/api/v1/jurisdictions` | List supported jurisdiction validators |
| POST | `/api/v1/jurisdictions/validate` | Validate identity across country codes |

- Optional Bearer / `X-API-Key` authentication (`api_key` in config)
- Per-IP rate limiting (`rate_limit_rps`, default 100)
- Sanctions oracle: `POST {sanctions_api_url}/v1/check` with 24h Redis cache (`sanctions_enabled`)
- Prometheus: `GET http://localhost:9090/metrics` when `metrics_enabled: true`
- OpenAPI 3.0 spec: `configs/api/openapi.yaml`
- Swagger UI: `GET /api/docs` (loads embedded spec from `/api/openapi.yaml`)

### Infrastructure and tooling

- **CI:** GitHub Actions — unit tests, golangci-lint, benchmark smoke, load gates (`.github/workflows/ci.yaml`); Fabric integration (`.github/workflows/integration.yaml`); production stack e2e (`.github/workflows/production.yaml`)
- **Docker Compose:** Redis (always), API (optional `api` profile), dev stack without profiles
- **Kubernetes:** API deployment, Redis, ConfigMap, Services (`deployments/kubernetes/`)
- **Fabric scripts:** setup (clone samples, `prereq`, up + channel), deploy, cross-border deploy, teardown, wait
- **Docker helpers:** `check-docker` with macOS PATH resolution, `compose.sh` wrapper
- **Preflight checks:** `check-fabric-bin`, `check-org2`
- **Integration tests:** `test/fabric_integration/` (`fabric_integration` build tag)

## Architecture

```
                    ┌──────────────┐
                    │  IPFS node   │  optional (documents)
                    └──────▲───────┘
                           │
┌─────────────┐     ┌──────┴───────┐     ┌─────────────────────┐
│  REST API   │────▶│ Client layer │────▶│ Hyperledger Fabric  │
│  cmd/api    │     │ + Redis cache│     │ chaincode + PDC       │
└─────────────┘     └──────────────┘     └─────────────────────┘
```

- **Chaincode** (`cmd/chaincode`): identity, credential, migration contracts
- **Client** (`cmd/client`): Fabric Gateway client for off-chain services
- **API** (`cmd/api`): HTTP gateway over client services

## Prerequisites

- Go 1.25+
- Docker and Docker Compose (Docker Desktop on macOS)
- `golangci-lint` (optional, for `make lint`; required in CI)
- For Fabric integration: ~8 GB RAM, Docker resources for test-network

Copy environment template:

```bash
cp .env.example .env
```

## Quick start

### 1. Build

```bash
make build
```

Binaries are written to `bin/chaincode`, `bin/client`, and `bin/api`.

### 2. Unit tests

```bash
make test
```

### 3. Start Redis

```bash
make docker-up
```

### 4. Fabric test-network (local development)

```bash
make check-docker   # verify Docker CLI + daemon
make setup          # clone fabric-samples, install binaries, start network, create channel
make deploy         # deploy chaincode with PDC config
make wait-fabric    # optional: wait for peer
```

Cross-border chaincode (Org1 + Org2 endorsement):

```bash
make check-org2
make deploy-cross-border
```

### 5. Run API locally

Requires Redis and a running Fabric network with deployed chaincode.

```bash
CONFIG_PATH=configs/config.yaml go run cmd/api/main.go
```

Or use the built binary:

```bash
CONFIG_PATH=configs/config.yaml ./bin/api
```

### 6. Run client

```bash
CONFIG_PATH=configs/config.yaml go run cmd/client/main.go
```

## Docker

### Redis only (default)

```bash
make docker-up
```

### Redis + API container

Fabric must be running on the host (`make setup && make deploy`). The API container mounts crypto material and connects to the peer via `host.docker.internal`.

```bash
make docker-up-api
```

### Dev stack (no profile)

```bash
make docker-dev
```

### Stop containers

```bash
make docker-down
```

## Kubernetes

Apply manifests (expects a built `hyperidentity/api:latest` image and reachable Fabric peer):

```bash
make k8s-apply
```

Manifests live under `deployments/kubernetes/`.

## API examples

Health:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
```

With API key (when `api_key` is set in config):

```bash
export API_KEY=your-key
curl -H "Authorization: Bearer $API_KEY" http://localhost:8080/api/v1/identities/did:hyperidentity:abc123
```

Issue identity:

```bash
curl -X POST http://localhost:8080/api/v1/identities \
  -H "Content-Type: application/json" \
  -d '{
    "id": "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    "givenNames": ["Jane"],
    "familyName": "Doe",
    "birthDate": 631152000,
    "nationality": "US"
  }'
```

Issue credential (with optional IPFS document upload when `ipfs_enabled: true`):

```bash
DOC_B64=$(echo -n '{"type":"passport","number":"X123"}' | base64)
curl -X POST http://localhost:8080/api/v1/credentials \
  -H "Content-Type: application/json" \
  -d "{
    \"id\": \"cred-passport-001\",
    \"holderDid\": \"did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\",
    \"issuerDid\": \"did:hyperidentity:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\",
    \"type\": \"passport\",
    \"documentBase64\": \"${DOC_B64}\"
  }"
```

Verify identity:

```bash
curl -X POST http://localhost:8080/api/v1/verifications \
  -H "Content-Type: application/json" \
  -d '{"identityId": "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}'
```

Register and list migrations:

```bash
curl -X POST http://localhost:8080/api/v1/migrations \
  -H "Content-Type: application/json" \
  -d '{
    "id": "migration-001",
    "identityDid": "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    "sourceCountry": "US",
    "targetCountry": "GB",
    "version": "1.0.0"
  }'

curl "http://localhost:8080/api/v1/migrations?status=PENDING"
curl "http://localhost:8080/api/v1/migrations/migration-001/endorsement"
curl -X POST "http://localhost:8080/api/v1/migrations/migration-001/apply"
curl -X POST "http://localhost:8080/api/v1/migrations/migration-001/fail"
```

Store document on IPFS (`ipfs_enabled: true`):

```bash
curl -X POST http://localhost:8080/api/v1/documents \
  -H "Content-Type: application/octet-stream" \
  --data-binary @document.pdf
```

## Make targets

| Target | Description |
|--------|-------------|
| `make help` | List all targets |
| `make build` | Build all binaries |
| `make test` | Unit tests with coverage |
| `make integration-test` | Fabric integration tests |
| `make bench` | Go benchmarks |
| `make lint` | golangci-lint |
| `make fmt` | gofmt + go mod tidy |
| `make clean` | Remove `bin/` and coverage files |
| `make check-docker` | Verify Docker CLI, daemon, and compose |
| `make check-fabric-bin` | Verify Fabric `peer` binary is installed |
| `make check-org2` | Verify Org2 crypto material from test-network |
| `make setup` | Start Fabric test-network and create channel |
| `make teardown` | Stop Fabric test-network |
| `make deploy` | Deploy chaincode with PDC config |
| `make deploy-cross-border` | Deploy with Org1+Org2 endorsement policy |
| `make wait-fabric` | Wait for peer endpoint |
| `make docker-up` | Start Redis |
| `make docker-up-api` | Start Redis + API |
| `make docker-down` | Stop compose stack |
| `make docker-dev` | Dev compose stack |
| `make docker-build` | Build API image |
| `make k8s-apply` | Apply Kubernetes manifests |

## Scripts

| Script | Purpose |
|--------|---------|
| `scripts/setup.sh` | Clone fabric-samples, run `prereq`, start test-network, create channel |
| `scripts/deploy.sh` | Deploy chaincode with PDC and optional `FABRIC_SIGNATURE_POLICY` |
| `scripts/deploy-cross-border.sh` | Deploy with `configs/fabric/endorsement/cross-border.policy` |
| `scripts/teardown.sh` | Tear down test-network |
| `scripts/wait-for-fabric.sh` | Block until peer is reachable |
| `scripts/check-docker.sh` | Docker CLI/daemon/compose preflight |
| `scripts/check-fabric-bin.sh` | Verify `fabric-samples/bin/peer` exists |
| `scripts/check-org2.sh` | Verify Org2 crypto material |
| `scripts/compose.sh` | Docker compose wrapper with PATH resolution |
| `scripts/test.sh [unit\|integration\|all]` | Run test suites |

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `CONFIG_PATH` | `configs/config.yaml` | Application config file |
| `API_PORT` | `8080` | API listen port |
| `API_KEY` | optional | Bearer or `X-API-Key` for protected routes |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `SANCTIONS_API_KEY` | optional | Bearer token for sanctions oracle |
| `SANCTIONS_ENABLED` | `false` in local config | Enable sanctions screening on verify |
| `METRICS_ENABLED` | `true` in local config | Expose Prometheus metrics server |
| `METRICS_PORT` | `9090` | Metrics listen port |
| `IPFS_API_URL` | `http://127.0.0.1:5001` | IPFS HTTP API |
| `IPFS_ENABLED` | `false` | Enable IPFS document upload and credential `documentBase64` flow |
| `FABRIC_MSP_ID` | `Org1MSP` | Fabric MSP ID |
| `FABRIC_CHANNEL_NAME` | `hyperidentity-channel` | Fabric channel |
| `FABRIC_CONTRACT_NAME` | `hyperidentity` | Chaincode name |
| `FABRIC_CERT_PATH` | from `.env.example` | Org1 user certificate |
| `FABRIC_KEY_PATH` | from `.env.example` | Org1 private key or keystore directory |
| `FABRIC_TLS_CERT_PATH` | from `.env.example` | Org1 peer TLS CA certificate |
| `FABRIC_PEER_ENDPOINT` | `localhost:7051` | gRPC peer endpoint |
| `FABRIC_GATEWAY_PEER` | `peer0.org1.example.com` | Gateway peer hostname |
| `FABRIC_CC_VERSION` | `1.0` | Chaincode version for deploy |
| `FABRIC_CC_SEQUENCE` | `1` | Chaincode sequence for deploy (increment on upgrade) |
| `FABRIC_SIGNATURE_POLICY` | optional | Custom endorsement policy (see `make deploy-cross-border`) |

See `.env.example` for Org2 path references and a full local development template.

## Project layout

```
cmd/              Application entrypoints (chaincode, client, api)
internal/
  chaincode/      Fabric smart contracts
  client/         Gateway client, repositories, services, IPFS
  api/            HTTP handlers, middleware, router
pkg/              Shared libraries (config, fabric, redis, logger)
configs/          YAML config, OpenAPI, CouchDB indexes, PDC, endorsement policies
deployments/      Docker and Kubernetes manifests
scripts/          Setup, deploy, teardown, preflight, test helpers
test/             Integration tests and benchmarks
.github/          CI workflows
```

## Integration tests

Requires a running Fabric test-network with deployed chaincode:

```bash
make setup
make deploy-cross-border
make integration-test
```

For Org2 gateway tests, uncomment `FABRIC_ORG2_*` paths in `.env` (see `.env.example`).

Tests use the `fabric_integration` build tag and skip gracefully when Fabric is unreachable. Cross-border apply tests expect Org1-only submit to fail when state endorsement requires both orgs.

GitHub Actions runs the same suite on pushes to `main` via `.github/workflows/integration.yaml` (also available via **workflow_dispatch**).

## Troubleshooting

### Docker

`make docker-up`, `make setup`, and other Docker targets run `make check-docker` first. The check script also looks for the Docker CLI under common macOS install paths when it is missing from `PATH` (typical in IDE terminals before Docker Desktop links `/usr/local/bin/docker`).

| Error | Fix |
|-------|-----|
| `docker CLI not found on PATH` | Open Docker Desktop once (Settings → Advanced → enable CLI tools), or add `/Applications/Docker.app/Contents/Resources/bin` to your shell `PATH`. |
| `docker daemon is not running` | Start Docker Desktop and wait until it reports running. |
| `docker compose is not available` | Update Docker Desktop to a version with the Compose V2 plugin. |

```bash
make check-docker
```

### Fabric deploy

| Error | Fix |
|-------|-----|
| `peer: command not found` or `Fabric peer binary not found` | Run `make setup` (installs binaries via `network.sh prereq`). |
| `The chaincode language golang is not supported` | Current deploy uses `-ccl go` (not `golang`). |
| Chaincode already defined | Increment `FABRIC_CC_SEQUENCE` and redeploy. |

```bash
make setup
make deploy
```

### Multi-org endorsement

Cross-border migrations can require multiple org signatures. Policy templates live in `configs/fabric/endorsement/`.

The Fabric test-network includes Org1 and Org2 on the same channel after `make setup`.

```bash
make check-org2
make deploy-cross-border
```

Or set a custom policy:

```bash
export FABRIC_SIGNATURE_POLICY="AND('Org1MSP.member','Org2MSP.member')"
make deploy
```

Requires both orgs on the channel (default test-network setup). Cross-border migrations (`sourceCountry` ≠ `targetCountry`) also get per-key state endorsement at registration via `RegisterMigration`.

## Production deployment

HyperIdentity production splits into **stateless API** (Redis + HTTP) and **Fabric connectivity** (gateway identity, TLS material, peer endpoints). The API does not embed a Fabric peer; it connects to your organization's gateway peer(s).

### One-command staging stack (local production-like)

Requires Docker with ~8 GB RAM for Fabric peers.

```bash
make prod-setup    # Fabric Org1+Org2, cross-border chaincode, export MSP crypto
make prod-up       # Redis (AOF) + API on docker network fabric_test
curl http://localhost:8080/health
curl http://localhost:8080/api/docs
make prod-down     # stop API + Redis (Fabric keeps running until make teardown)
make prod-smoke    # health, ready (Redis + Fabric), jurisdictions, swagger, identity issue/get
```

Crypto exports to `deployments/fabric/crypto/` (gitignored). The API container mounts this read-only and connects to peers by hostname on the `fabric_test` network.

### HSM signing (SoftHSM)

```bash
make setup-softhsm          # init token + generate/import gateway key
make build-hsm-api          # CGO build with -tags=hsm
make docker-prod-build-hsm  # API image with PKCS#11 support
```

Set `FABRIC_HSM_*` env vars (see `.env.example`) and use the HSM cert for gateway identity in production.

### Prerequisites

| Component | Requirement |
|-----------|-------------|
| Fabric | Channel with deployed `hyperidentity` chaincode; Org1 + Org2 for cross-border |
| Redis | Persistent deployment (AOF/RDB or managed Redis) |
| API secrets | `API_KEY`, `SANCTIONS_API_KEY`, Fabric cert/key paths or mounted secrets |
| TLS | Mutual TLS between API and Fabric peers; terminate HTTP TLS at ingress |

### Kubernetes (reference manifests)

```bash
make docker-build
make k8s-apply-prod   # production ConfigMap + base manifests
```

See `deployments/kubernetes/secret-fabric.example.yaml` for MSP Secret layout. Create secrets before applying:

```bash
make prod-export-crypto
kubectl create secret generic hyperidentity-fabric-org1 \
  --from-file=signcerts=deployments/fabric/crypto/org1/msp/signcerts/cert.pem \
  --from-file=keystore=deployments/fabric/crypto/org1/msp/keystore/$(ls deployments/fabric/crypto/org1/msp/keystore) \
  --from-file=tls-ca.crt=deployments/fabric/crypto/org1/tls/ca.crt
```

Manifests live in `deployments/kubernetes/`. Before production:

1. Replace `hyperidentity/api:latest` with your registry image and digest-pinned tag.
2. Mount Fabric MSP material via **Secrets** (never commit certs/keys to git).
3. Inject env overrides: `FABRIC_CERT_PATH`, `FABRIC_KEY_PATH`, `FABRIC_TLS_CERT_PATH`, `FABRIC_PEER_ENDPOINT`, `FABRIC_ORG2_*` when cross-border apply is required.
4. Set `api_key` in ConfigMap/Secret and enforce auth on all `/api/v1/*` routes.
5. Scale API replicas horizontally; use a single Redis with persistence or a managed cache.

### Environment hardening

| Setting | Production guidance |
|---------|---------------------|
| `api_key` | Required; rotate via secret manager |
| `rate_limit_rps` | Tune per ingress capacity (default 100) |
| `sanctions_enabled` | Enable with live oracle URL and key |
| `metrics_enabled` | Enable; scrape `:9090/metrics` from Prometheus |
| `ipfs_enabled` | Enable only when IPFS cluster is production-grade |

### Fabric operations

- Deploy chaincode with `make deploy-cross-border` (or `FABRIC_SIGNATURE_POLICY`) before serving cross-border migrations.
- Increment `FABRIC_CC_SEQUENCE` on every chaincode upgrade; run integration tests after deploy.
- Org2 gateway env vars must be set on API pods that submit cross-border migration apply/fail transactions.
- Backup CouchDB peer state and private data collections per your jurisdiction's retention policy.

### Hosted API without Fabric

The API can run on platforms like Render for **health/metrics demos** only. Fabric gateway requires access to peer endpoints and MSP material on the same network as peers; run the API adjacent to Fabric (same VPC/K8s cluster), not on ephemeral serverless hosts without peer connectivity.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

Apache 2.0
