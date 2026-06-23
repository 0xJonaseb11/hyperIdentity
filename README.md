# HyperIdentity

Cross-border digital identity and credential verification platform built on Hyperledger Fabric.

## Overview

HyperIdentity enables governments, professional bodies, banks, employers, and immigration authorities to issue, verify, and exchange identity credentials across jurisdictions with selective disclosure and private data collections for PII.

## Architecture

- **Chaincode** (`cmd/chaincode`): Fabric smart contracts for identity, credential, and migration lifecycle
- **Client** (`cmd/client`): Fabric Gateway client for off-chain services
- **API** (`cmd/api`): HTTP REST gateway with health endpoints (scaffold)

## Quick start

### Prerequisites

- Go 1.23+
- Docker and Docker Compose
- `golangci-lint` (optional, for lint target)

### Build

```bash
make build
```

### Test

```bash
make test
```

### Run API locally

```bash
PORT=8080 go run cmd/api/main.go
curl http://localhost:8080/health
```

### Docker (API + Redis)

```bash
make docker-up
```

## Project layout

```
cmd/           Application entrypoints
internal/      Private application code
pkg/           Shared libraries (fabric, redis, logger)
configs/       Configuration files
deployments/   Docker and Kubernetes manifests
scripts/       Setup, deploy, and test helpers
test/          Integration and benchmark tests
```

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | API listen port |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `FABRIC_MSP_ID` | `Org1MSP` | Fabric MSP ID |
| `FABRIC_CHANNEL_NAME` | `hyperidentity-channel` | Fabric channel |

## License

Apache 2.0
