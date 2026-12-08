# Curated Linter Rationale and CI Workflow

## Why Each Linter Is Enabled

| Linter | Catches |
| :--- | :--- |
| `bodyclose` | Unclosed `http.Response.Body` leaking sockets |
| `contextcheck` | Calling `context.Background()` inside a `ctx`-taking function |
| `errcheck` | Ignored `error` return values |
| `errorlint` | `==` or type assertions on wrapped errors instead of `errors.Is`/`As` |
| `govet` | Format string mismatches, lock copies, shadowed variables |
| `ineffassign` | Dead variable assignments |
| `nilerr` | Returning `nil` when `err != nil` |
| `revive` | Exported doc comments, receiver naming, stutter |
| `sqlclosecheck` | Unclosed `sql.Rows` / `sql.Stmt` |
| `staticcheck` | Correctness, deprecation, and performance bugs |
| `unused` | Dead code |

## Sources

- `docs/decisions.md` (D7)
- `golangci-lint` v2 Documentation (`golangci-lint.run`)
