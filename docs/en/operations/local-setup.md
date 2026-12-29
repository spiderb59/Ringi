# Local Setup & Operations Runbook — Ringi

This specification covers how to configure, run, switch environments, generate test data, and execute the three-layer test suite for Ringi locally.

---

## 1. Prerequisites

| Tool | Version | Purpose |
|------|---------|---------|
| **Docker Engine / Docker Desktop** | 26+ (BuildKit enabled) | Runs containerised Dev (`compose.yaml`) and isolated QA (`compose.qa.yaml`) stacks |
| **Go** | `1.26+` | Local unit/endpoint tests (`testcontainers-go`), `sqlc`, and CLI tooling |
| **Node.js & npm** | `22+` | Vue 3 Vite HMR dev server, Vitest, token linter, OpenAPI codegen, and Playwright E2E |
| **OpenSSL** | System default | Generates 256-bit `SESSION_SECRET` values via `make env-init` |

---

## 2. Environment Configuration

Only template files (`.env.example` and `.env.qa.example`) are committed to Git. All active local environment files (`.env`, `.env.local`, `.env.qa`, `web/.env.local`) are gitignored so secrets and local overrides are never committed.

### Bootstrap Local `.env` Files

```bash
make env-init
```

`make env-init` (also run automatically by `make up` and `make qa-up`):
1. Copies `.env.example` → `.env.local` (if missing) for the **Dev** stack.
2. Copies `.env.qa.example` → `.env.qa` (if missing) for the **QA** stack.
3. Replaces placeholder `SESSION_SECRET` values in both files with fresh 256-bit cryptographic secrets (`openssl rand -hex 32`).

> **Production guardrail**: In `APP_ENV=production`, startup fails fast (`config.Validate`) if `SESSION_SECRET` is shorter than 32 characters, contains `"placeholder"`, `TESTDATA_ENABLED=on`, or `DEV_CORS_ORIGIN` is non-empty.

### Why Frontend (`web/`) Has No Build-Time `.env`
- In Docker and production, the Go binary embeds `web/dist` (`//go:embed`) and serves both the Vue 3 SPA and `/api/v1/*` on the **same origin** (`:8080` on Dev, `:8090` on QA).
- The SPA always calls relative `/api/v1/...` paths and reads the live backend environment from `GET /api/v1/meta` (`environment: "development" | "qa" | "production"`).
- When connected to a QA backend, the UI automatically renders the persistent WCAG AA deep-vermillion (`#9E2D0D`) **`QA ENVIRONMENT`** banner and appends **`(QA)`** to `document.title`.

---

## 3. Environment & Port Topology

Dev and QA are completely isolated stacks (separate compose projects, processes, mailboxes, and PostgreSQL volumes `ringi_pg_data` vs `ringi_qa`) and can run **simultaneously** on one machine.

| Service | Dev (`compose.yaml`) | QA (`compose.qa.yaml` / `ringi-qa`) | Notes |
|---------|----------------------|-------------------------------------|-------|
| **App (Go API + Embedded Vue SPA)** | `http://localhost:8080` | `http://localhost:8090` | QA enables async journey worker (`TESTDATA_ENABLED=on`) |
| **PostgreSQL 17** | `localhost:5434` (`ringi`) | `localhost:5435` (`ringi_qa`) | Isolated Docker volumes (`ringi_pg_data` vs `ringi_qa`) |
| **Mailpit Web UI** | `http://localhost:8025` | `http://localhost:8026` | Inspects local 2FA Email OTP messages |
| **Mailpit SMTP** | `localhost:1025` | `localhost:1026` | Internal container SMTP `:1025` mapped per stack |
| **Swagger UI (Shared)** | `http://localhost:8081` | *(shared via `:8081`)* | Each app also serves its spec at `/api/openapi.yaml` |
| **Internal Prometheus `/metrics` (Optional)** | `127.0.0.1:9090` (when `METRICS_ADDR` set) | `127.0.0.1:9091` (when `METRICS_ADDR` set) | Public `:8080` / `:8090` `/metrics` always returns `404` |
| **Vite Dev Server (Optional HMR)** | `http://localhost:5173` | `http://localhost:5173` | Switch proxy target via `make fe-dev` / `make fe-qa` |

---

## 4. Running the Stacks

### Dev Stack (`:8080`)

```bash
# Build and start Dev (app :8080, postgres :5434, mailpit :8025, swagger-ui :8081)
make up

# Idempotently seed the multi-department US-23 demo personas and P1-P10 scenarios (strictly blocked in APP_ENV=production)
make demo-seed

# Stop Dev containers
make down
```

### Isolated QA Stack (`:8090`)

```bash
# Build, start QA (ringi-qa), and wait until http://localhost:8090/readyz is healthy
make qa-up

# Seed QA accounts + multi-department US-23 demo dataset idempotently via unified journey engine (--preset=demo)
make qa-seed

# Drop & recreate ringi_qa database, re-run embedded goose migrations, and re-seed
make qa-reset

# Stop QA containers
make qa-down
```

### Optional: Local Frontend HMR (`:5173`)

When actively editing Vue components with Vite Hot Module Replacement:

```bash
# Point Vite /api proxy at Dev (:8080)
make fe-dev

# OR point Vite /api proxy at QA (:8090 — displays vermillion QA ENVIRONMENT banner)
make fe-qa

# Start Vite dev server on http://localhost:5173
cd web && npm run dev
```

---

## 5. Testing & Quality Gates

Ringi uses a three-layer test pyramid plus mechanical skill gates:

```bash
# Layer 1 — Fast Go (-short -race) + Vue (Vitest) unit tests
make test-unit

# Layer 2 — Real PostgreSQL integration & OpenAPI contract tests (via testcontainers-go)
make test-endpoint

# Layer 3 — Parallel Playwright Chromium E2E suite against live QA (:8090 + Mailpit :8026, retries=0, fails immediately on flakes)
# (Ensure `make qa-up && make qa-seed` has been run first)
make test-e2e

# Run all three layers sequentially (required CI merge gate)
make test-all

# Full pre-push & post-commit lint gate (gofmt -> go vet -> golangci-lint v2 -> go test -short -race -> docs parity -> tokens -> vue-tsc -> Vitest)
make lint

# Run Go stdlib + module vulnerability scan (govulncheck — required CI merge gate)
make vulncheck
```

### Mandatory Lint Gate & Versioned Pre-Push Hook

Install the versioned Git pre-push hook once per clone:

```bash
make hooks
```

- `make hooks` marks `scripts/hooks/pre-push` executable and configures `git config core.hooksPath scripts/hooks`.
- Every `git push` automatically runs `make lint` and blocks the push on any failure.
- During installment development, `make lint` is also executed after **every** commit; any lint failure stops the sequence and is fixed in its own `fix(lint): ...` commit (never bundled into the next chunk and never silenced by weakening a linter rule).

### Code Generation Helpers

```bash
# Regenerate TypeScript API types (web/src/api/schema.d.ts) from api/openapi.yaml
make gen-api

# Vet SQL queries against migrations/ and regenerate internal/store/dbgen
make sqlc
```

---

## 6. Troubleshooting

### `npm error code ECONNRESET` during `docker compose` build over VPN
- **Cause**: VPN tunnels typically clamp usable MTU to `1360`–`1420` bytes, while Docker's default virtual bridge uses `1500` bytes. Small packets (`ping`, HTTP headers) pass, while full 1500-byte TLS frames streaming npm tarballs are dropped and reset after ~20 seconds.
- **Fix**: In **Docker Desktop → Settings → Docker Engine**, add `"mtu": 1280` to the JSON configuration and click **Apply & Restart**:
  ```json
  {
    "mtu": 1280
  }
  ```
  `1280` is the RFC 8200 minimum guaranteed MTU across all tunnels and does not affect application behaviour in this or other repositories.

### Port Already in Use
- Override any host port (`HTTP_PORT`, `POSTGRES_PORT`, `MAILPIT_UI_PORT`, `SWAGGER_PORT`) in your gitignored `.env.local` or `.env.qa` without modifying committed files.
