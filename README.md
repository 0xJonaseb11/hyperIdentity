# HyperIdentity

Cross-border digital identity and credential verification on [Hyperledger Fabric](https://hyperledger-fabric.readthedocs.io/).

**Version:** [0.9.5](CHANGELOG.md) · **API docs:** [`/api/docs`](http://localhost:8080/api/docs) (when running) · **License:** Apache 2.0

HyperIdentity lets organizations issue verifiable identities and credentials, verify them across jurisdictions, and coordinate cross-border policy changes on a permissioned blockchain. Personal data stays in Fabric private data collections; the public ledger holds only what is needed for verification and audit.

---

## Who it is for

| Audience | What you get |
|----------|--------------|
| **Integrators / developers** | REST API v1, OpenAPI spec, Swagger UI, Docker and Kubernetes manifests |
| **Identity issuers** | Issue and manage foundational identities with PII off the public ledger |
| **Credential issuers** | Issue credentials, batch issuance with Merkle proofs, optional IPFS document storage |
| **Verifiers (banks, employers, border agencies)** | Verify identity status, run sanctions checks, validate across jurisdictions |
| **Platform operators** | Redis-backed API, Prometheus metrics, health/readiness probes, production compose stack |

---

## Capabilities

- **Identities** — issue, read, suspend, and GDPR erasure with PII in a private data collection
- **Credentials** — single or batch issuance, selective disclosure proofs, cross-border endorsement when holder and issuer countries differ
- **Verifications** — identity lookup with optional sanctions oracle screening (24h cache)
- **Cross-border migrations** — register, apply, and fail schema/policy migrations with multi-org endorsement when countries differ
- **Jurisdictions** — pluggable country validators and a validate-across-countries API
- **Security** — API key auth, per-IP rate limiting, Ed25519 signatures, optional PKCS#11 HSM gateway signing

---

## Architecture

```
                    ┌──────────────┐
                    │  IPFS node   │  optional (document storage)
                    └──────▲───────┘
                           │
┌─────────────┐     ┌──────┴───────┐     ┌──────────────────────────┐
│  REST API   │────▶│ Client layer │────▶│ Hyperledger Fabric       │
│  :8080      │     │ + Redis cache│     │ chaincode + private data │
└─────────────┘     └──────────────┘     └──────────────────────────┘
       │
       └── Prometheus metrics :9090 (when enabled)
```

The API is stateless. It connects to Fabric via the Gateway SDK using your organization's MSP credentials. Redis caches hot identity reads (default 5 minutes).

---

## Quick start

### Prerequisites

- Go 1.25+
- Docker and Docker Compose (Docker Desktop on macOS)
- ~8 GB RAM for the local Fabric test network

```bash
git clone git@github.com:0xJonaseb11/hyperIdentity.git
cd hyperIdentity
cp .env.example .env
```

### Local development (≈15 min)

```bash
make build              # bin/chaincode, bin/client, bin/api
make docker-up          # Redis
make setup              # Fabric test-network + channel
make deploy-cross-border # chaincode with Org1+Org2 policy
make wait-fabric

CONFIG_PATH=configs/config.yaml go run cmd/api/main.go
```

Open [http://localhost:8080/api/docs](http://localhost:8080/api/docs) for interactive API documentation.

### Production-like stack (Docker)

```bash
make prod-setup   # Fabric + deploy + export MSP crypto
make prod-up      # Redis + API on fabric_test network
make prod-smoke   # health, ready, swagger, Fabric identity round-trip
make prod-down
make teardown     # stop Fabric when finished
```

---

## API overview

Base URL: `http://localhost:8080` (default). All `/api/v1/*` routes require authentication when `api_key` is configured.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness |
| GET | `/ready` | Readiness (Redis + Fabric) |
| GET | `/api/docs` | Swagger UI |
| GET | `/api/openapi.yaml` | OpenAPI 3.0 spec |
| GET | `/api/v1/identities/{id}` | Get public identity |
| POST | `/api/v1/identities` | Issue identity |
| POST | `/api/v1/identities/{id}/erase` | GDPR erasure |
| GET | `/api/v1/credentials/{id}` | Get credential |
| POST | `/api/v1/credentials` | Issue credential |
| GET | `/api/v1/credentials/disclosure-proof` | Merkle disclosure proof |
| POST | `/api/v1/verifications` | Verify identity |
| GET | `/api/v1/migrations` | List migrations (`?status=PENDING`) |
| POST | `/api/v1/migrations` | Register migration |
| POST | `/api/v1/migrations/{id}/apply` | Apply migration |
| POST | `/api/v1/migrations/{id}/fail` | Fail migration |
| GET | `/api/v1/migrations/{id}/endorsement` | Required endorsing MSPs |
| GET | `/api/v1/jurisdictions` | Supported countries |
| POST | `/api/v1/jurisdictions/validate` | Validate identity across countries |
| POST | `/api/v1/documents` | Store document on IPFS (when enabled) |

### Authentication

Set `api_key` in config or `API_KEY` in the environment. Send on protected routes:

```bash
export API_KEY=your-secret-key
curl -H "X-API-Key: $API_KEY" http://localhost:8080/api/v1/jurisdictions
# or
curl -H "Authorization: Bearer $API_KEY" ...
```

Public routes (no key): `/health`, `/ready`, `/api/docs`, `/api/openapi.yaml`.

### Example: issue and verify an identity

DIDs must match `did:hyperidentity:<64 hex chars>`.

```bash
export API_KEY=your-secret-key
DID="did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

curl -X POST http://localhost:8080/api/v1/identities \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d "{
    \"id\": \"$DID\",
    \"givenNames\": [\"Jane\"],
    \"familyName\": \"Doe\",
    \"birthDate\": 631152000,
    \"nationality\": \"US\",
    \"issuingCountry\": \"US\"
  }"

curl -H "X-API-Key: $API_KEY" "http://localhost:8080/api/v1/identities/$DID"

curl -X POST http://localhost:8080/api/v1/verifications \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d "{\"identityId\": \"$DID\"}"
```

More examples (credentials, migrations, IPFS) are in the Swagger UI and in `configs/api/openapi.yaml`.

---

## Configuration

Primary config file: `configs/config.yaml` (override with `CONFIG_PATH`).

| Variable | Description |
|----------|-------------|
| `CONFIG_PATH` | Path to YAML config |
| `API_KEY` | API authentication secret |
| `REDIS_ADDR` | Redis address (default `localhost:6379`) |
| `FABRIC_MSP_ID`, `FABRIC_CHANNEL_NAME`, `FABRIC_CONTRACT_NAME` | Fabric connection |
| `FABRIC_CERT_PATH`, `FABRIC_KEY_PATH`, `FABRIC_TLS_CERT_PATH` | Org1 MSP material |
| `FABRIC_PEER_ENDPOINT`, `FABRIC_GATEWAY_PEER` | Peer gRPC and TLS hostname |
| `FABRIC_ORG2_*` | Optional second org for cross-border submits |
| `SANCTIONS_ENABLED`, `SANCTIONS_API_URL`, `SANCTIONS_API_KEY` | Sanctions oracle |
| `IPFS_ENABLED`, `IPFS_API_URL` | Off-chain document storage |
| `METRICS_ENABLED`, `METRICS_PORT` | Prometheus scrape endpoint |
| `FABRIC_HSM_*` | PKCS#11 HSM signing (`-tags=hsm` build) |

See `.env.example` for a full local template and `configs/config.production.yaml` for the production compose profile.

---

## Deployment

### Docker Compose

| Profile | Command | Contents |
|---------|---------|----------|
| Dev | `make docker-dev` | Redis + API |
| API only | `make docker-up-api` | Requires Fabric on host |
| Production | `make prod-up` | Redis (AOF) + API on `fabric_test` network |

Crypto for container mounts: `make prod-export-crypto` → `deployments/fabric/crypto/` (gitignored).

### Kubernetes

```bash
make docker-build
make prod-export-crypto
make k8s-apply-prod
```

Mount Fabric MSP material via Secrets — see `deployments/kubernetes/secret-fabric.example.yaml`. Replace `hyperidentity/api:latest` with your registry image before production use.

### HSM signing

```bash
make setup-softhsm
make build-hsm-api          # -tags=hsm
make docker-prod-build-hsm
```

Configure `FABRIC_HSM_*` in `.env.example`. Use SoftHSM for development; use a production HSM in live environments.

### Operational notes

- Run the API in the same network/VPC as Fabric peers (gateway needs gRPC + TLS to peers).
- Set a strong `api_key`; rotate via your secret manager.
- Enable `sanctions_enabled` only with a live oracle endpoint.
- Cross-border migrations require chaincode deployed with Org1+Org2 endorsement (`make deploy-cross-border`).

---

## Development

### Common commands

```bash
make help              # all targets
make test              # unit tests + coverage
make integration-test  # Fabric integration (requires test-network)
make lint              # golangci-lint
make fmt               # gofmt + go mod tidy
make bench             # Go benchmarks
```

### Project layout

```
cmd/           Entrypoints: chaincode, client, api
internal/      Chaincode contracts, client services, HTTP API
pkg/           Shared libraries (config, fabric, redis)
configs/       YAML, OpenAPI, CouchDB indexes, PDC policies
deployments/   Docker Compose and Kubernetes
scripts/       Fabric setup, deploy, smoke tests
test/          Integration and load tests
```

### Integration tests

```bash
make setup && make deploy-cross-border && make integration-test
```

CI runs unit tests, lint, benchmarks, Fabric integration, and a production stack e2e smoke on every push to `main`.

### Troubleshooting

| Problem | Fix |
|---------|-----|
| Docker not found | Start Docker Desktop; run `make check-docker` |
| `peer: command not found` | Run `make setup` (installs Fabric binaries) |
| Chaincode deploy fails (already defined) | Increment `FABRIC_CC_SEQUENCE` and redeploy |
| API cannot reach Fabric from container | Ensure `fabric_test` network exists (`make prod-setup`); check crypto mount permissions |
| 401 on API routes | Set `X-API-Key` or `Authorization: Bearer` header |

---

## Contributing

Contributions are welcome. Please read [CONTRIBUTING.md](CONTRIBUTING.md) for branch workflow, commit message format, and review expectations.

Release history: [CHANGELOG.md](CHANGELOG.md).

---

## License

Apache License 2.0. See [LICENSE](LICENSE) if present in the repository.
