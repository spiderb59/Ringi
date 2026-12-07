# `sqlc` Dynamic Queries Exception and Type Overrides

## When Dropping to Bare `pgx` Is Permitted (D2)

If a search endpoint has genuinely optional filters (e.g., 5+ independent query parameters where `sqlc.narg` + `COALESCE` hurts index plans), write that single query inside the same `store` package using bare `pgx` with positional `$1, $2` placeholders — never `fmt.Sprintf` user values (see `go-security`).

## Useful `sqlc.yaml` Type Overrides

Map Postgres `uuid` to `github.com/google/uuid.UUID` and `timestamptz` to `time.Time` under `gen.go.overrides` so domain conversion helpers stay concise.

## Sources

- `docs/decisions.md` (D2, D3)
- `sqlc` Documentation (`docs.sqlc.dev`)
