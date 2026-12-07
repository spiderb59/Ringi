# `TestMain` Container Setup and Template DB Optimization

## `TestMain` Pattern

1. Check `os.Getenv("TESTCONTAINERS_SKIP")` or `flag.Parse(); testing.Short()` before booting Docker.
2. Start `postgres.Run(ctx, "postgres:17-alpine", postgres.WithDatabase("postgres"), postgres.BasicWaitStrategies())`.
3. Terminate the container after `m.Run()` returns and exit with its code.

## Fast Template Cloning

For suites with 30+ migrations, run `goose` Up once on a `template_test` database in `TestMain`, then create per-test DBs with `CREATE DATABASE test_xxx TEMPLATE template_test` (sub-10ms per test).

## Sources

- `testcontainers-go` PostgreSQL Module (`golang.testcontainers.org`)
- `docs/decisions.md` (D7)
