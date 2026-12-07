---
name: go-sqlc-workflow
description: Enforces the end-to-end sqlc v2 + pgx/v5 workflow (D2, D3): reading schema from the goose migrations directory, sqlc.yaml v2 config, query annotations (:one/:many/:exec/:execrows), CI drift check, Queries.WithTx transaction boundaries, and pgx.ErrNoRows translation at the store boundary. Use when writing SQL queries, store layers, or sqlc configs. Not for pgxpool/PgError tuning (see go-pgx-deep) or goose migration authoring (see go-migrations-goose).
---

# Go sqlc Workflow

Baseline: **Go 1.25+**, **`sqlc` v2**, and **`pgx/v5`** (house decisions **D2**, **D3**). Part of the data trilogy (`go-pgx-deep` + `go-sqlc-workflow` + `go-migrations-goose`).

## Rules

### 1. Point `sqlc.yaml` v2 directly at the `goose` migrations directory with `sql_package: "pgx/v5"`
Set `schema: "migrations"` so `sqlc` parses the exact `goose` SQL files (see `go-migrations-goose`), and configure `sql_package: "pgx/v5"` rather than `database/sql`.
*Why:* Sharing the `goose` directory as schema source makes schema-to-code drift impossible; `pgx/v5` avoids `database/sql` wrapper overhead.

```yaml
version: "2"
sql:
  - engine: "postgresql"
    queries: "internal/store/queries"
    schema: "migrations"
    gen:
      go:
        package: "dbgen"
        out: "internal/store/dbgen"
        sql_package: "pgx/v5"
        emit_json_tags: false
```

### 2. Annotate every query explicitly with `:one`, `:many`, `:exec`, or `:execrows`
Choose `:execrows` when the caller must distinguish "0 rows updated" from success; name parameters cleanly with `sqlc.arg(name)` when a query has multiple parameters.
*Why:* Explicit annotations generate minimal, type-safe signatures and catch mismatched cardinality at `sqlc generate` time.

```sql
-- name: GetOrderByID :one
SELECT id, customer_id, status, total_cents, created_at
FROM orders
WHERE id = $1;

-- name: MarkOrderPaid :execrows
UPDATE orders SET status = 'paid' WHERE id = $1 AND status = 'pending';
```

### 3. Enforce `sqlc generate` + `sqlc vet` + generated-code drift check in CI
Commit generated Go files, run `sqlc vet` and `sqlc generate` in CI, and fail the build with `git diff --exit-code` if committed output differs from regenerated output.
*Why:* Guarantees handwritten SQL edits never ship with stale generated Go code.

```bash
sqlc vet
sqlc generate
git diff --exit-code internal/store/dbgen
```

### 4. Wrap transactions with `pgx.BeginTxFunc` and `Queries.WithTx(tx)` in the store layer
Begin transactions in the store, pass `q := s.q.WithTx(tx)`, and translate `pgx.ErrNoRows` -> domain `ErrNotFound` (and `PgError` per `go-pgx-deep`) inside the store; drop to bare `pgx` only for genuinely dynamic queries (D2).
*Why:* Keeping `WithTx` and error translation in the store hides SQL/driver details from domain services.

```go
func (s *OrderStore) FindByID(ctx context.Context, id uuid.UUID) (Order, error) {
	row, err := s.q.GetOrderByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, fmt.Errorf("get order %s: %w", id, err)
	}
	return toDomainOrder(row), nil
}
```

## Checklist

- [ ] `sqlc.yaml` v2 uses `sql_package: "pgx/v5"` and `schema` points to `goose` migrations.
- [ ] Every SQL query has an explicit `:one`/`:many`/`:exec`/`:execrows` annotation.
- [ ] CI runs `sqlc vet`, `sqlc generate`, and `git diff --exit-code` drift check.
- [ ] `pgx.ErrNoRows` and `PgError` are translated to domain errors in the store.
- [ ] Multi-step mutations use `Queries.WithTx(tx)` inside a transaction boundary.

## References

- [sqlc Dynamic Queries Exception and Type Overrides](references/sqlc-patterns.md)
