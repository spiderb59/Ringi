---
name: go-quality-gates
description: Enforces Go quality gates (D7): curated golangci-lint v2 linter set, go vet, staticcheck, gofmt check, pre-push gate order, CI workflow, and Go-version sync across go.mod, Dockerfile, and CI. Use when configuring linters, CI pipelines, or pre-push checks. Not for test design (see go-testing) or vulnerability scanning policy (see go-security).
---

# Go Quality Gates

Baseline: **Go 1.25+**. House decision **D7**: `go vet` -> `golangci-lint` -> `go test -race`.

## Rules

### 1. Run pre-push gates in strict order: `gofmt` -> `go vet` -> `golangci-lint` -> `go test -race`
Never push or merge with a failing vet, lint, or race check; run the fast checks before the race-enabled test suite.
*Why:* Ordered gates fail fast on syntax/formatting before spending CI minutes on race-detector builds.

```bash
test -z "$(gofmt -l .)"
go vet ./...
golangci-lint run ./...
go test -race ./...
```

### 2. Pin a curated `golangci-lint` v2 configuration instead of `enable-all`
Enable high-signal linters (`errcheck`, `errorlint`, `exhaustive`, `gocritic`, `govet`, `ineffassign`, `nilerr`, `revive`, `staticcheck`, `unused`, `bodyclose`, `sqlclosecheck`, `contextcheck`) and avoid `enable-all` which breaks on upgrades.
*Why:* Curated linters catch real bugs (unwrapped errors, leaked HTTP bodies, nil-error returns) without noisy style churn.

```yaml
version: "2"
linters:
  default: none
  enable:
    - bodyclose
    - contextcheck
    - errcheck
    - errorlint
    - govet
    - ineffassign
    - nilerr
    - revive
    - sqlclosecheck
    - staticcheck
    - unused
```

### 3. Mirror all local gates in GitHub Actions CI
Run `golangci-lint-action` and `go test -race ./...` on every push and pull request; add `sqlc` drift check if using `sqlc` (see `go-sqlc-workflow`).
*Why:* Local hooks can be skipped with `--no-verify`; CI is the non-bypassable merge gate.

```yaml
- uses: actions/setup-go@v5
  with:
    go-version-file: go.mod
- run: go vet ./... && go test -race ./...
```

### 4. Keep the Go version synchronized across `go.mod`, `Dockerfile`, and CI
Point CI `actions/setup-go` at `go-version-file: go.mod`, and match the `golang:<version>` base image tag in `Dockerfile` (verified by `scripts/check_go_version.py`).
*Why:* Version drift causes "works locally, fails in Docker/CI" toolchain mismatches.

## Checklist

- [ ] `gofmt -l .` output is empty.
- [ ] `go vet ./...` and `golangci-lint run ./...` pass with zero issues.
- [ ] `go test -race ./...` passes cleanly.
- [ ] `go.mod`, `Dockerfile`, and `.github/workflows/*.yml` agree on the Go minor version.

## References

- [Curated Linter Rationale and CI Workflow](references/linters-and-ci.md)
- [Go Version Sync Checker](scripts/check_go_version.py)
