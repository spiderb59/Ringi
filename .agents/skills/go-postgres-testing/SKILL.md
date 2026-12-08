---
name: go-postgres-testing
description: Enforces real PostgreSQL integration testing for sqlc/pgx stores: testcontainers-go + goose-up + sqlc as one workflow, DB-per-test parallel safety, and testing.Short() skip strategy over build tags. Use when writing Postgres store or migration tests. Not for unit test structure or mocks (see go-testing) or sqlc query authoring (see go-sqlc-workflow).
---

# Go Postgres Testing

Baseline: **Go 1.25+**, **`testcontainers-go`**, **`goose/v3`**, and **`pgx/v5`**.

## Rules

### 1. Gate integration tests with `testing.Short()` instead of build tags
Check `if testing.Short() { t.Skip("skipping postgres integration test") }` at the start of DB test helpers instead of hiding files behind `//go:build integration`.
*Why:* Build-tagged tests silently rot when forgotten; `go test ./...` runs everything in CI while `go test -short ./...` keeps local feedback fast.

```go
func openTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping postgres integration test in -short mode")
	}
	return createIsolatedDB(t)
}
```

### 2. Boot one Postgres container per package in `TestMain` and create a DB per test
Start a single `postgres:17-alpine` container via `testcontainers-go` in `TestMain`, then give each `Test*` (with `t.Parallel()`) its own isolated database (`CREATE DATABASE ...`) migrated with `goose` up.
*Why:* One container per package avoids slow container-per-test startup while DB-per-test guarantees zero cross-test row interference under `t.Parallel()`.

```go
func createIsolatedDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := t.Context()
	dbName := fmt.Sprintf("test_%d", time.Now().UnixNano())
	if _, err := adminPool.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{dbName}.Sanitize()); err != nil {
		t.Fatalf("create db: %v", err)
	}
	t.Cleanup(func() {
		_, _ = adminPool.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{dbName}.Sanitize()+" WITH (FORCE)")
	})
	pool := connectAndMigrateUp(t, dbName) // Runs embedded goose Up (go-migrations-goose).
	t.Cleanup(pool.Close)
	return pool
}
```

### 3. Test real `sqlc` queries and `PgError` / `ErrNoRows` mappings end-to-end
Exercise `OrderStore` methods (including constraint violations like `23505` -> `ErrConflict` and missing rows -> `ErrNotFound`) against the migrated Postgres instance rather than mocking `pgx` or `sqlc` interfaces.
*Why:* SQL syntax, `ON CONFLICT`, indexes, and Postgres error codes can only be verified against a real Postgres engine.

## Checklist

- [ ] Integration tests use `testing.Short()` skip, not `//go:build` tags.
- [ ] `TestMain` starts one `testcontainers-go` Postgres instance per package.
- [ ] Each test gets an isolated DB with `goose` migrations applied and `t.Cleanup` teardown.
- [ ] Store tests verify `ErrNotFound` and `PgError` translations against real Postgres.

## References

- [TestMain Container Setup and Template DB Optimization](references/postgres-testing-setup.md)
