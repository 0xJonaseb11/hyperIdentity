# Contributing to HyperIdentity

Thank you for contributing to HyperIdentity.

## Development setup

1. Clone the repository
2. Install Go 1.23 or later
3. Run `make build` to verify the toolchain
4. Run `make test` before opening a pull request

## Code standards

- Follow the Go style guide and project conventions in local agent docs
- Use dependency injection; avoid global state
- Propagate `context.Context` through all I/O paths
- Wrap errors with `fmt.Errorf` and `%w`
- Keep chaincode transactions under 100KB
- Store PII in Fabric Private Data Collections only

## Commit messages

Use short, prefixed messages:

```
[feat]: chaincode + stubbing
[update]: chaincode update + orchestration
[fix]: validation edge case for DID format
```

## Pull request checklist

- [ ] `make fmt` passes
- [ ] `make test` passes
- [ ] `make lint` passes (if golangci-lint installed)
- [ ] New code includes table-driven tests where applicable
- [ ] No secrets or crypto material committed
- [ ] CHANGELOG.md updated for user-visible changes

## Security

Report security issues privately to the maintainers. Do not open public issues for vulnerabilities.
