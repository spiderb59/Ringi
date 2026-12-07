---
name: go-security
description: Enforces Go security hygiene: boundary input validation, parameterized SQL (no string concatenation), secrets from env never source code, safe TLS 1.2+/1.3 defaults, govulncheck dependency auditing, and safe http.Server limits. Use when handling untrusted input, SQL, TLS, secrets, or dependencies. Not for http.Server timeout/shutdown lifecycle (see go-http-production) or env config loading (see go-config).
---

# Go Security

Baseline: **Go 1.25+**. Defence-in-depth defaults for Go services handling untrusted input.

## Rules

### 1. Validate and bound all untrusted input at the system boundary
Decode JSON with `http.MaxBytesReader` (and `DisallowUnknownFields()` where strict), validate field lengths/ranges before passing values to domain logic, and reject path traversal with `os.Root` (Go 1.24+) or `filepath.Clean` prefix checks.
*Why:* Unbounded request bodies enable memory exhaustion (DoS), and unvalidated paths enable directory traversal.

```go
r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB cap.
dec := json.NewDecoder(r.Body)
dec.DisallowUnknownFields()
```

### 2. Never concatenate variables into SQL — use `sqlc` or `pgx` positional parameters
Pass every user-supplied value as `$1`, `$2` parameters (generated automatically by `sqlc`); never use `fmt.Sprintf` to build SQL `WHERE`, `ORDER BY` values, or `IN` clauses (whitelist `ORDER BY` column names via a Go `switch`).
*Why:* Parameterized queries make SQL injection impossible by construction.

```go
// Whitelist dynamic sort columns instead of interpolating user input.
var orderCol string
switch sortParam {
case "created_at":
	orderCol = "created_at DESC"
default:
	orderCol = "id ASC"
}
```

### 3. Keep secrets out of source code and enforce TLS 1.2+ with `crypto/tls`
Load credentials from environment/secret mounts (see `go-config`), compare tokens with `subtle.ConstantTimeCompare`, generate random tokens with `crypto/rand.Text()` (Go 1.24+), and set `MinVersion: tls.VersionTLS12` on custom `tls.Config`.
*Why:* Hardcoded secrets leak in git history; weak TLS versions expose traffic to downgrade attacks.

```go
cfg := &tls.Config{
	MinVersion: tls.VersionTLS12,
}
```

### 4. Run `govulncheck ./...` in CI and keep `go.sum` committed
Audit module and stdlib dependencies with `golang.org/x/vuln/cmd/govulncheck` on every release/CI schedule and fail on reachable vulnerabilities.
*Why:* `govulncheck` analyzes call-graph reachability so teams fix real exposures without alert fatigue.

```bash
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

## Checklist

- [ ] Request bodies are capped with `http.MaxBytesReader`.
- [ ] Zero `fmt.Sprintf` or string-concatenated SQL queries.
- [ ] Zero hardcoded secrets, API keys, or private keys in repo history.
- [ ] Custom `tls.Config` sets `MinVersion: tls.VersionTLS12` (or `TLS13`).
- [ ] `govulncheck ./...` reports zero reachable vulnerabilities.

## References

- [Go Security Defaults and os.Root](references/security-checklist.md)
