# `pgxpool` Tuning, `PgError` Codes, and `LISTEN/NOTIFY`

## Common `PgError` SQLSTATE Codes

| Code | Meaning | Typical Domain Mapping |
| :--- | :--- | :--- |
| `23505` | `unique_violation` | `ErrConflict` (`409`) |
| `23503` | `foreign_key_violation` | `ErrInvalidReference` (`422`) |
| `23514` | `check_violation` | `ErrInvalidInput` (`422`) |
| `40001` | `serialization_failure` | Retryable transaction |

## Sources

- `docs/decisions.md` (D2)
- `github.com/jackc/pgx/v5` documentation (`pkg.go.dev/github.com/jackc/pgx/v5`)
