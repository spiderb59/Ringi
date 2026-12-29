# Configuration Reference

All runtime environment variables are read exclusively inside `internal/config` and validated fail-fast before opening pools or listeners. Drift between code, compose files, env examples, and this reference is enforced by `scripts/check_config_docs.py` (run in `make lint` and CI).

Secrets are marked with 🔒. Never commit real values for secret variables.

## Core

| Variable | Type | Default | Required (dev / qa / prod) | Used By | Description |
|---|---|---|---|---|---|
| `APP_ENV` | string | none | **Yes** / **Yes** / **Yes** | `internal/config`, `cmd/ringi` | Runtime environment: `development`, `qa`, or `production`. Must be set explicitly (no default). |
| `PRODUCT_NAME` | string | `Ringi` | No / No / No | `internal/config`, `internal/mail`, `GET /api/v1/meta` | Display name used for email chrome, default `WEBAUTHN_RP_DISPLAY_NAME`, and default `MAIL_FROM_NAME`. |
| `APP_VERSION` | string | Build version or `dev` | No / No / No | `internal/config`, `GET /api/v1/meta` | Overrides the build-stamped binary version string. |
| `SESSION_SECRET` 🔒 | string | none | **Yes** (≥32 chars) / **Yes** (≥32 chars, ≥12 distinct, no placeholders) / **Yes** (≥32 chars, ≥12 distinct, no placeholders) | `internal/config`, `internal/auth` | HMAC key for CSRF derivation. Must be set explicitly (no default). `development` checks length only; `qa`/`production` also require ≥12 distinct characters and reject placeholder markers. |

## Database

| Variable | Type | Default | Required (dev / qa / prod) | Used By | Description |
|---|---|---|---|---|---|
| `DATABASE_URL` 🔒 | string | Localhost dev DSN (`development` only) | No / **Yes** / **Yes** | `internal/config`, `cmd/ringi/pool.go` | PostgreSQL connection URL. No fallback in `qa` or `production`. |
| `DB_MAX_CONNS` | int32 | `16` | No / No / No | `internal/config`, `cmd/ringi/pool.go` | Maximum connections in `pgxpool.Pool` (`> 0`). |
| `DB_MAX_CONN_LIFETIME` | duration | `30m` | No / No / No | `internal/config`, `cmd/ringi/pool.go` | Maximum lifetime of a pooled database connection (`> 0`). |
| `DB_MAX_CONN_IDLE_TIME` | duration | `5m` | No / No / No | `internal/config`, `cmd/ringi/pool.go` | Maximum idle time before closing a pooled connection (`> 0`). |

## HTTP Server & Security

| Variable | Type | Default | Required (dev / qa / prod) | Used By | Description |
|---|---|---|---|---|---|
| `HTTP_ADDR` | string | `:8080` | No / No / No | `internal/config`, `cmd/ringi/serve.go` | TCP listen address for the HTTP server. |
| `METRICS_ADDR` | `host:port` | empty (disabled) | No / No / Recommended (`127.0.0.1:9090` or internal port) | `internal/config`, `cmd/ringi/serve.go` | Dedicated internal listener serving `GET /metrics` Prometheus RED metrics (must differ from `HTTP_ADDR`; never exposed on the public listener). |
| `HTTP_READ_HEADER_TIMEOUT` | duration | `5s` | No / No / No | `internal/config`, `cmd/ringi/serve.go` | `http.Server.ReadHeaderTimeout` (`> 0`). |
| `HTTP_READ_TIMEOUT` | duration | `15s` | No / No / No | `internal/config`, `cmd/ringi/serve.go` | `http.Server.ReadTimeout` (`> 0`). |
| `HTTP_WRITE_TIMEOUT` | duration | `30s` | No / No / No | `internal/config`, `cmd/ringi/serve.go` | `http.Server.WriteTimeout` (`> 0`). |
| `HTTP_IDLE_TIMEOUT` | duration | `60s` | No / No / No | `internal/config`, `cmd/ringi/serve.go` | `http.Server.IdleTimeout` (`> 0`). |
| `SHUTDOWN_TIMEOUT` | duration | `10s` | No / No / No | `internal/config`, `cmd/ringi/serve.go` | Graceful shutdown drain timeout on SIGTERM/SIGINT (`> 0`). |
| `REQUEST_TIMEOUT` | duration | `15s` | No / No / No | `internal/config`, `internal/httpapi` | Per-request context timeout middleware (`> 0`). |
| `TRUSTED_PROXIES` | CSV IPs/CIDRs | empty | No / No / Recommended behind proxy | `internal/config`, `internal/httpapi/ratelimit.go` | Reverse proxies trusted to supply `X-Forwarded-For`. |
| `RATE_LIMIT_ENABLED` | bool | `true` | No / No / Must be `true` | `internal/config`, `internal/httpapi/ratelimit.go` | Enables tiered per-client token-bucket rate limiting. |
| `RATE_LIMIT_AUTH_PER_MINUTE` | int | `10` | No / No / No | `internal/config`, `internal/httpapi/ratelimit.go` | Sustained auth-tier requests per minute (`> 0`; QA compose uses `600`). |
| `RATE_LIMIT_AUTH_BURST` | int | `20` | No / No / No | `internal/config`, `internal/httpapi/ratelimit.go` | Auth-tier burst allowance (`> 0`; QA compose uses `600`). |
| `ARGON2_MAX_CONCURRENT` | int | `max(1, NumCPU)` | No / No / No | `internal/config`, `internal/auth` | Maximum concurrent Argon2id password verifications (`> 0`). |
| `AUTH_THROTTLE_MAX_FAILURES` | int | `10` | No / No / No | `internal/config`, `internal/auth` | Failed login/password-change attempts before locking (`> 0`). |
| `AUTH_THROTTLE_WINDOW` | duration | `15m` | No / No / No | `internal/config`, `internal/auth` | Sliding failure-count window (`> 0`). |
| `AUTH_THROTTLE_LOCK_DURATION` | duration | `15m` | No / No / No | `internal/config`, `internal/auth` | Lockout duration after reaching failure limit (`> 0`). |

## WebAuthn (Passkeys)

| Variable | Type | Default | Required (dev / qa / prod) | Used By | Description |
|---|---|---|---|---|---|
| `WEBAUTHN_RP_ID` | string | `localhost` (`dev`/`qa` only) | No / No / **Yes** | `internal/config`, `cmd/ringi/serve.go` | Relying Party ID (domain) for WebAuthn passkeys. |
| `WEBAUTHN_RP_DISPLAY_NAME` | string | `PRODUCT_NAME` | No / No / No | `internal/config`, `cmd/ringi/serve.go` | Human-readable Relying Party name shown by authenticators. |
| `WEBAUTHN_RP_ORIGINS` | CSV URLs | `localhost:8080,8090,5173` (`dev`/`qa` only) | No / No / **Yes** (`https://`) | `internal/config`, `cmd/ringi/serve.go` | Allowed WebAuthn origins. Production requires `https://` scheme. |

## Mail / SMTP

| Variable | Type | Default | Required (dev / qa / prod) | Used By | Description |
|---|---|---|---|---|---|
| `SMTP_ADDR` | `host:port` | `localhost:1025` (`dev`/`qa` only) | No / No / **Yes** | `internal/config`, `internal/mail` | SMTP server address (`port 1..65535`). Compose stacks set `mailpit:1025`. |
| `SMTP_TLS_MODE` | `none` / `starttls` / `implicit` | `none` (`dev`/`qa`), `starttls` (`prod`) | No / No / **Yes** (`starttls` or `implicit`) | `internal/config`, `internal/mail` | Transport encryption mode (TLS 1.2+). Production rejects `none`. |
| `SMTP_USERNAME` | string | empty | No / No / **Yes** | `internal/config`, `internal/mail` | SMTP `AUTH PLAIN` username (transmitted only over TLS). |
| `SMTP_PASSWORD` 🔒 | string | empty | No / No / **Yes** | `internal/config`, `internal/mail` | SMTP `AUTH PLAIN` password (redacted in logs, transmitted only over TLS). |
| `MAIL_FROM` | email address | `noreply@ringi.local` (`dev`/`qa` only) | No / No / **Yes** | `internal/config`, `internal/mail` | Envelope sender address (RFC 5322, no CR/LF). |
| `MAIL_FROM_NAME` | string | `PRODUCT_NAME` | No / No / No | `internal/config`, `internal/mail` | Display name used in the `From` header (no CR/LF). |

## Dev Tools & QA

| Variable | Type | Default | Required (dev / qa / prod) | Used By | Description |
|---|---|---|---|---|---|
| `DEV_CORS_ORIGIN` | origin URL | empty | No / No / Must be empty | `internal/config`, `internal/httpapi` | Allowed CORS origin for Swagger UI (`:8081`). Wildcard `*` is forbidden. |
| `TESTDATA_ENABLED` | `on` / `off` | `off` | No / No / Must be `off` | `internal/config`, `cmd/ringi/serve.go` | Enables QA journey test-data generation endpoints and worker (`on` in QA). |

## CLI Inputs (Allowlisted Outside `internal/config`)

These are one-shot command inputs and a deliberate safety guard, not server deployment configuration:

| Variable | Type | Default | Required | Used By | Description |
|---|---|---|---|---|---|
| `DEV_ADMIN_EMAIL` | email string | none | For `app:seed-dev-admin` | `cmd/ringi/dev_admin.go` | Initial admin email for dev-only seeding (`APP_ENV=development` only). |
| `DEV_ADMIN_PASSWORD` 🔒 | string | none | For `app:seed-dev-admin` | `cmd/ringi/dev_admin.go` | Initial admin password (12+ chars) for dev-only seeding. |
| `RECOVER_ADMIN_CONFIRM` | literal `yes` | none | For `admin:recover` | `cmd/ringi/admin_recover.go` | Explicit confirmation guard required to run `ringi admin:recover`. |

## Compose-Only Host Variables

Used only by `compose.yaml` and `compose.qa.yaml` to parameterize local Docker stacks (not read by Go):

| Variable | Type | Default (dev / qa) | Description |
|---|---|---|---|
| `POSTGRES_USER` | string | `ringi` / `ringi_qa` | PostgreSQL container superuser name. |
| `POSTGRES_PASSWORD` 🔒 | string | `ringi` / `ringi_qa` | PostgreSQL container password. |
| `POSTGRES_DB` | string | `ringi` / `ringi_qa` | PostgreSQL container database name. |
| `POSTGRES_PORT` | port | `5434` / `5435` | Host port mapped to container `:5432`. |
| `HTTP_PORT` | port | `8080` / `8090` | Host port mapped to app `:8080`. |
| `MAILPIT_UI_PORT` | port | `8025` / `8026` | Host port mapped to Mailpit web UI `:8025`. |
| `MAILPIT_SMTP_PORT` | port | `1025` / `1026` | Host port mapped to Mailpit SMTP `:1025`. |
| `SWAGGER_PORT` | port | `8081` / — | Host port mapped to shared Swagger UI `:8080`. |
| `SWAGGER_JSON` | path | `/openapi/openapi.yaml` / — | Path inside the `swagger-ui` container pointing to the mounted OpenAPI spec. |
| `WITH_CREDENTIALS` | bool string | `"true"` / — | Enables cookie/credential forwarding in the `swagger-ui` container. |

## Test Fixtures (Test Files Only)

| Variable | Used By | Description |
|---|---|---|
| `TESTCONTAINERS_SKIP` | `*_postgres_test.go` | Skips Docker-backed Postgres tests when non-empty. |
| `PATH` | `cmd/ringi/smoke_postgres_test.go` | Passed through to the compiled `ringi` smoke-test subprocess. |
