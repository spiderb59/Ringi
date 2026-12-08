---
name: go-pgx-deep
description: Enforces pgx/v5 PostgreSQL driver patterns (D2): single pgxpool.Pool in main, DB-capacity pool sizing, pgtype mapping, pgx.Batch and CopyFrom, PgError code translation at the store boundary, LISTEN/NOTIFY on dedicated connections, and per-query timeouts. Use when configuring pgxpool, handling Postgres errors, or writing bulk/pubsub queries. Not for sqlc codegen workflow (see go-sqlc-workflow) or schema migrations (see go-migrations-goose).
---

# Go pgx Deep (v5)

Baseline: **Go 1.25+** and **`github.com/jackc/pgx/v5`**. Part of the data trilogy (`go-pgx-deep` + `go-sqlc-workflow` + `go-migrations-goose`).

## Rules

### 1. Build one `pgxpool.Pool` in `main` and size `MaxConns` for the database, not the app host
Create a single `*pgxpool.Pool` via `pgxpool.NewWithConfig` in `main`, inject it into stores, and `defer pool.Close()`; size `MaxConns` from `(DB max_connections - admin reserve) / app replicas`.
*Why:* Multiple pools exhaust Postgres `max_connections`; oversizing per-pod pools causes connection storms under autoscaling.

```go
cfg, err := pgxpool.ParseConfig(dsn)
if err != nil {
	return nil, fmt.Errorf("parse pgx config: %w", err)
}
cfg.MaxConns = 16
cfg.MaxConnLifetime = 30 * time.Minute
pool, err := pgxpool.NewWithConfig(ctx, cfg)
```

### 2. Translate `pgconn.PgError` codes to domain sentinels at the store boundary
Inspect `*pgconn.PgError` with `errors.As` inside the store package and map codes (`23505` unique violation -> `ErrConflict`, `23503` FK violation -> `ErrInvalidReference`) before returning.
*Why:* Callers and HTTP handlers must never depend on Postgres SQLSTATE strings.

```go
var pgErr *pgconn.PgError
if errors.As(err, &pgErr) && pgErr.Code == "23505" {
	return ErrConflict
}
```

### 3. Use `pgtype` explicitly for nullable/UUID/numeric columns and `pgx.Batch` / `CopyFrom` for bulk I/O
Map nullable or Postgres-native columns with `pgtype.UUID`, `pgtype.Timestamptz`, and `pgtype.Numeric` (configured in `sqlc.yaml`, see `go-sqlc-workflow`); use `pgx.Batch` for multi-statement round-trips and `pool.CopyFrom` for bulk inserts.
*Why:* Batching and `COPY` cut network round-trips by orders of magnitude compared to per-row `INSERT` loops.

```go
batch := &pgx.Batch{}
for _, id := range ids {
	batch.Queue("UPDATE orders SET status = 'archived' WHERE id = $1", id)
}
br := pool.SendBatch(ctx, batch)
defer br.Close()
```

### 4. Enforce per-query `ctx` timeouts and acquire a dedicated connection for `LISTEN/NOTIFY`
Wrap individual queries with a short `context.WithTimeout` when the caller deadline is absent or long; for `LISTEN`, call `conn, err := pool.Acquire(ctx)` and keep that connection exclusively for `WaitForNotification`.
*Why:* Returning a `LISTEN` connection to the pool leaks subscriptions across unrelated queries.

## Checklist

- [ ] One `pgxpool.Pool` created in `main` and closed on shutdown.
- [ ] `MaxConns` budgeted against Postgres capacity across all replicas.
- [ ] `*pgconn.PgError` codes (`23505`, `23503`) mapped to domain sentinels in the store.
- [ ] Bulk inserts/updates use `CopyFrom` or `pgx.Batch`.
- [ ] `LISTEN/NOTIFY` uses a dedicated `pool.Acquire` connection.

## References

- [pgxpool Tuning, PgError Codes, and LISTEN/NOTIFY](references/pgx-patterns.md)
