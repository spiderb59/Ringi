# System Architecture — Ringi

## 1. Side-by-Side Local Dev & Isolated QA Topology

Dev (`compose.yaml`) and QA (`compose.qa.yaml`, project `ringi-qa`, `.env.qa`) run simultaneously on one machine with completely isolated containers, processes, mailboxes, and PostgreSQL volumes (`ringi_pg_data` vs `ringi_qa`). A single Dev Swagger UI (`:8081`) serves both environments, and each app binary serves its embedded OpenAPI 3.1 contract at `GET /api/openapi.yaml`.

```mermaid
flowchart TB
    subgraph Dev["Dev Stack (compose.yaml)"]
        Vite["Vite Dev Server (:5173)\nmake fe-dev (:8080) | make fe-qa (:8090)"] --> AppDev["Go Echo v5 (:8080)\nAPP_ENV=development\nTESTDATA_ENABLED=off"]
        Swagger["Shared Swagger UI (:8081)"] --> AppDev
        AppDev --> PGDev[("PostgreSQL 17 (:5434)\nvol: ringi_pg_data")]
        AppDev --> MailDev["Mailpit (:8025 UI / :1025 SMTP)"]
    end

    subgraph QA["Isolated QA Stack (compose.qa.yaml / ringi-qa)"]
        PW["Playwright Parallel Workers\nworker{n}@qa.local"] --> AppQA["Go Echo v5 (:8090)\nAPP_ENV=qa\nTESTDATA_ENABLED=on\n+ Async Journey Worker"]
        Swagger --> AppQA
        PW -->|"OTP Lookup & Snapshot"| MailQA["Mailpit QA (:8026 UI / :1026 SMTP)"]
        AppQA --> PGQA[("PostgreSQL 17 (:5435)\nvol: ringi_qa")]
        AppQA --> MailQA
    end
```

## 2. Frontend Application Shell & Layering (`U2.1`)

- **Shell separation**:
  - `CenteredAuthShell.vue`: centered no-sidebar card layout for `/login` and `/login/2fa`.
  - `AuthenticatedShell.vue` + `AppSidebar.vue`: persistent left side navigation with `Account` and permission-gated `Administration` sections, compact footer status line, skip-to-content link, route-change `h1` focus, and mobile drawer collapse below `56.25em` (`nav-toggle`).
  - Full-width vermillion `QA ENVIRONMENT` banner renders above every shell when `GET /api/v1/meta` returns `environment === "qa"`.
- **Feedback primitives**:
  - Queued top-right `ToastRegion.vue` + `useToast.ts` (max 3 visible, 5s auto-dismiss, `aria-live` polite/assertive).
  - Reusable `ConfirmDialog.vue` modal (focus trap, Esc/backdrop dismiss, focus restoration to trigger).
  - Shared `PaginationBar.vue` paired with URL query state (`limit`, `offset`, `search`, `sort`).
- **Component boundaries**: Route views (`views/`) compose presentational child components (`components/`) and call composables (`composables/use*.ts`), which own all API calls and state transitions. See [api.md](api.md) for the server-side list standard.

## 3. QA Banner & Test-Data Worker Flow

```mermaid
sequenceDiagram
    participant SPA as Vue 3 SPA / Playwright
    participant API as Echo v5 (/api/v1)
    participant DB as PostgreSQL (jobs, ledger, audit_events)
    participant W as Async Testdata Worker (TESTDATA_ENABLED=on)

    SPA->>API: GET /api/v1/meta
    API-->>SPA: { product_name, version, default_locale, environment: "qa" }
    Note over SPA: Renders vermillion "QA ENVIRONMENT" banner + "(QA)" title
    SPA->>API: POST /api/v1/admin/dev-tools/testdata/generate
    API->>DB: Insert jobs + testdata_batches + audit_events (triggered)
    API-->>SPA: 202 Accepted { job_id, batch_id }
    W->>DB: Claim queued job (FOR UPDATE SKIP LOCKED)
    W->>DB: Run real service journeys (Clock + Cast) + stamp testdata_records + audit_events
```

## 4. Production Topology

- Single static `CGO_ENABLED=0` Go binary (`gcr.io/distroless/static-debian12:nonroot`) embedding `web/dist`, `migrations/*.sql`, `api/openapi.yaml`, and `docs/{en,jp}` behind TLS ingress.
- `APP_ENV=production`, `TESTDATA_ENABLED=off` (zero testdata worker goroutine; all `/api/v1/admin/dev-tools/testdata/*` routes answer `404`; zero CORS).
- Managed PostgreSQL 17 with embedded `goose` migrations applied on startup.

## 5. Workflow Lifecycle & IDOR Enforcement (`U4`)

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> in_review: submit (snapshot chain)
    in_review --> in_review: approve (next step)
    in_review --> approved: approve (final step)
    in_review --> returned: return (>= 10 UTF-8 runes)
    in_review --> rejected: reject (>= 10 UTF-8 runes)
    in_review --> withdrawn: withdraw (>= 10 UTF-8 runes)
    returned --> in_review: resubmit (Q1=B direct-resume or restart)
    returned --> withdrawn: withdraw (>= 10 UTF-8 runes)
```

- **Visibility (`404` IDOR masking)**: Drafts are applicant-only. Submitted requests are visible only to the applicant, assigned step approvers (even cross-department), active watchers/CC, higher-tier leaders inside the applicant's department, and read-all auditors. All other probes return `404 Not Found`.
- **Concurrency safety**: Step transitions run inside PostgreSQL transactions using `SELECT ... FOR UPDATE` and `:execrows` guards; concurrent double-approvals return `409 Conflict` with exactly one winner.
- **Audit atomicity**: Every transition records an `audit_events` row inside the same transaction.

## 6. Delegation & Stale-Step Reminder Worker (`U6`)

- **Delegation window semantics**: Active strictly during `[starts_at, ends_at)` when `revoked_at IS NULL`. Proxy self-approval (`delegate == applicant`) is forbidden (`403`), and expired/revoked grants mask as `404`.
- **Reminder worker**: `notify.ReminderWorker` runs inside `cmd/ringi/serve.go`, sweeps active steps waiting `>= 72h` with `reminded_at IS NULL` idempotently inside PostgreSQL transactions, creates bilingual `notifications` + `audit_events` rows, and drains cleanly on `ctx.Done()`. Verified deterministically with `testing/synctest`.

## 7. Security Hardening, Request-ID Correlation & Gated RED Observability (`U9`)

- **HTTP security headers & bounded request bodies (`go-security`)**:
  - Every response sets a strict `Content-Security-Policy` (`script-src 'self'`, `frame-ancestors 'none'`, `object-src 'none'`, zero `'unsafe-inline'`, zero `'unsafe-eval'`), `Permissions-Policy`, `Cross-Origin-Opener-Policy: same-origin`, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, and `Referrer-Policy: strict-origin-when-cross-origin` (plus `Strict-Transport-Security` when `APP_ENV=production` or behind TLS / `X-Forwarded-Proto: https`).
  - `/api/v1*` responses carry `Cache-Control: no-store`, and `http.MaxBytesReader` (`1 MiB`) paired with `bindJSON` rejects both `Content-Length` and chunked oversized JSON streams with `413 Payload Too Large`.
  - Automated route-table probes verify all 80 authenticated `/api/v1` endpoints for unauthenticated `401`, `2fa_pending` ceremony-cookie isolation `401`, and missing/forged CSRF `403`.
- **End-to-end `X-Request-Id` correlation & PII-free `pgx` query tracing**:
  - `X-Request-Id` (validated UUIDv4 or server-generated) propagates through `reqid.NewSlogHandler` into every context-aware `slog` JSON record and `pgx.QueryTracer` (`store.NewQueryTracer`) under top-level `"request_id"`.
  - HTTP access logs redact sensitive query-string keys (`token`, `code`, `secret`, `password`, `email`, `csrf`, `session`, etc.), while `pgx.QueryTracer` records only `sqlc` query identifiers or leading SQL verbs (`db_op`), slow queries (`>= 200ms` at `WARN`), and 5-character SQLSTATE codes (`pg_code`)—never logging bind arguments (`data.Args`), inline SQL literals, or `PgError.Detail` (which can echo unique-key PII such as user emails).
- **Isolated internal Prometheus RED metrics (`go-observability`)**:
  - `http_requests_in_flight`, `http_requests_total`, and `http_request_duration_seconds` partition strictly by closed `(method, route, status_class)` Echo route-template labels, collapsing wildcards and raw UUID paths to prevent high-cardinality explosions.
  - `/metrics` on the public `HTTP_ADDR` listener always returns `404 Not Found`; `GET /metrics` is served exclusively on a dedicated internal `http.Server` when `METRICS_ADDR` (distinct from `HTTP_ADDR`, e.g. `127.0.0.1:9090`) is configured.
