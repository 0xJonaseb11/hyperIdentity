# Contributing to HyperIdentity

Thank you for contributing to HyperIdentity.

## Branch workflow

All changes land through pull requests. Do not push directly to `main`.

1. Sync `main`:

```bash
git checkout main
git pull origin main
```

2. Create a branch from `main` (short, one word after the prefix):

```bash
git checkout -b feat/sanctions
```

3. Commit with prefixed messages (see below) and push the branch:

```bash
git push -u origin HEAD
```

4. Open a pull request:

```bash
gh pr create --title "your title" --body "summary and test plan"
```

5. Merge via GitHub after review. Delete the branch when done.

### One commit per pull request

Each branch must contain exactly **one commit** before you push and open a PR.

- One branch = one logical change = one commit = one PR
- Do not stack multiple commits on the same branch
- If work naturally splits into several changes, use separate branches (for example `feat/sanc`, then `feat/metrics`, then `update/readme`)
- While developing, you may commit locally more than once; squash to a single commit before pushing:

```bash
git rebase -i main   # squash fixups into one commit (interactive — do locally)
# or, if the branch has only your commits and is not pushed yet:
git reset --soft main && git commit -m "[feat]: your single commit message"
```

Push only when the branch has one commit:

```bash
git push -u origin HEAD
```

### Branch naming

Use `prefix/word`: one lowercase word after the prefix. Keep names short.

| Type | Prefix | Good | Avoid |
|------|--------|------|-------|
| Feature | `feat/` | `feat/sanctions` | `feat/sanctions-oracle-integration` |
| Bug fix | `fix/` | `fix/did` | `fix/did-validation-edge-case` |
| Update | `update/` | `update/timeouts` | `update/api-timeout-config` |
| Refactor | `refactor/` | `refactor/bootstrap` | `refactor/client-bootstrap-wiring` |
| Chore | `chore/` | `chore/contrib` | `chore/contributing-branch-policy` |
| CI | `ci/` | `ci/lint` | `ci/golangci-github-workflow` |
| Docs | `docs/` | `docs/deploy` | `docs/deployment-guide-update` |

If the natural name is more than one word, pick the most important word or abbreviate:

- `sanctions oracle` → `feat/sanc`
- `golangci workflow` → `ci/lint`
- `contributing docs` → `chore/contrib`

One branch, one commit, one pull request.

## Development setup

1. Clone the repository
2. Install Go 1.25 or later
3. Install Docker Desktop (required for Fabric test-network and `make docker-up`)
4. Configure the repo remote for SSH (repo-level only):

```bash
git remote set-url origin git@github.com-0xjonaseb11:0xJonaseb11/hyperIdentity.git
```

This uses the `github.com-0xjonaseb11` SSH host alias so pushes authenticate as `0xJonaseb11` (see `~/.ssh/config`). HTTPS may fail if your credential helper is logged into a different GitHub account.

5. Copy `.env.example` to `.env` and adjust paths if needed
6. Run `make build` to verify the toolchain
7. Run `make test` before opening a pull request

### Local Fabric stack (optional)

```bash
make setup      # start test-network and create channel
make deploy     # deploy chaincode
make docker-up  # start Redis
```

Ensure `docker` and `docker compose` are on your `PATH` before running these targets.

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
[chore]: contributing branch workflow
[ci]: add lint workflow
```

## Pull request checklist

- [ ] Branch has exactly one commit (squash before push if needed)
- [ ] Branch is up to date with `main` (rebase or merge as needed)
- [ ] `make fmt` passes
- [ ] `make test` passes
- [ ] `make lint` passes (if golangci-lint installed)
- [ ] New code includes table-driven tests where applicable
- [ ] No secrets or crypto material committed
- [ ] CHANGELOG.md updated for user-visible changes
- [ ] README.md updated if commands, setup, or features changed

## Security

Report security issues privately to the maintainers. Do not open public issues for vulnerabilities.
