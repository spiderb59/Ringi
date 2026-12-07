---
name: go-migrations-goose
description: Enforces goose PostgreSQL migration workflow (D3): sequential file naming, -- +goose Up/Down annotations, //go:embed with goose provider API, append-only discipline (never edit a merged migration), expand/contract zero-downtime pattern, and sqlc schema coupling. Use when creating, reviewing, or running database migrations. Not for sqlc query codegen (see go-sqlc-workflow) or pgx pool/error handling (see go-pgx-deep).
---

# Go Migrations (goose)

Baseline: **Go 1.25+** and **`github.com/pressly/goose/v3`** (house decision **D3**). Part of the data trilogy (`go-pgx-deep` + `go-sqlc-workflow` + `go-migrations-goose`).

## Rules

### 1. Name migration files sequentially and include both `-- +goose Up` and `-- +goose Down`
Use zero-padded sequence numbers (`00001_create_orders.sql`, `00002_add_order_status.sql`) or `goose create <name> sql`; include `-- +goose StatementBegin` / `StatementEnd` around PL/pgSQL blocks.
*Why:* Sequential ordering and explicit `Down` blocks keep local rollbacks and `sqlc` schema parsing deterministic.

```sql
-- +goose Up
CREATE TABLE orders (
    id UUID PRIMARY KEY,
    status TEXT NOT NULL,
    total_cents BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE orders;
```

### 2. Embed migrations with `//go:embed` and run via `goose.NewProvider`
Embed `migrations/*.sql` into the Go binary using `embed.FS` and pass it to `goose.NewProvider(goose.DialectPostgres, db, embedFS)` (using `stdlib.OpenDBFromPool(pool)` with `pgx/v5`) so binaries are self-contained.
*Why:* Embedding eliminates missing-file deployment failures when running containers from `distroless` or `scratch`.

```go
//go:embed migrations/*.sql
var embedMigrations embed.FS

func MigrateUp(ctx context.Context, pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	fsys, err := fs.Sub(embedMigrations, "migrations")
	if err != nil {
		return fmt.Errorf("sub migrations fs: %w", err)
	}
	p, err := goose.NewProvider(goose.DialectPostgres, db, fsys)
	if err != nil {
		return fmt.Errorf("init goose provider: %w", err)
	}
	_, err = p.Up(ctx)
	return err
}
```

### 3. Treat merged migrations as strictly append-only — never edit an applied migration
Once a migration file has been merged to `main` or applied to any shared environment, never modify it; always create a new sequential migration file for schema fixes.
*Why:* `goose` tracks applied version numbers, so editing an old migration silently diverges staging/production schemas from `main`.

### 4. Use the expand/contract pattern for zero-downtime breaking schema changes
Split renames, column drops, and `NOT NULL` additions across two releases: first expand (add nullable column/dual-write), deploy code, backfill, then contract (enforce constraint/drop old column).
*Why:* Rolling deployments run old and new application pods concurrently against the same database schema.

### 5. Keep `migrations/` as the single schema source for `sqlc`
Never maintain a parallel `schema.sql` alongside `migrations/`; after adding a migration, re-run `sqlc generate` (see `go-sqlc-workflow`) in the same PR.
*Why:* Coupling `goose` and `sqlc` on one directory guarantees generated Go types match the migrated database.

## Checklist

- [ ] Sequential `00001_...sql` naming with `-- +goose Up` and `-- +goose Down`.
- [ ] Migrations embedded via `//go:embed` and executed with `goose.NewProvider`.
- [ ] Zero edits to already-merged/applied migration files.
- [ ] Breaking changes follow expand/contract across deployments.
- [ ] `sqlc generate` re-run after migration changes (see `go-sqlc-workflow`).

## References

- [Zero-Downtime Expand/Contract Pattern](references/expand-contract.md)
