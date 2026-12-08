# High-Level Architecture Sketch & Entity Model Draft — Ringi

> **Note**: Final column types and indexes are refined as each unit (`U1`–`U7`) lands its sequential `goose` migration, with `migrations/` serving as the sole schema source for `sqlc` (`go-migrations-goose` + `go-sqlc-workflow`).

---

## 1. High-Level Architecture Sketch

```mermaid
flowchart LR
    Browser["Browser (JA/EN)\nVue 3 + vue-i18n SPA\n+ Navbar Notification Bar\n+ WebAuthn Passkeys"] -->|"Same-origin HTTP/HTTPS\nhttpOnly Cookie + CSRF"| Echo["Go Binary (Echo v5 :8080)\n/api/v1 + //go:embed SPA"]
    Swagger["Swagger UI (:8081 in Docker)\nMounts api/openapi.yaml"] -->|"Interactive REST Try-It-Out\n(GET / POST / PUT / DELETE)"| Echo
    Echo -->|"/healthz, /readyz"| Probes["Health & Readiness Probes"]
    Echo -->|"c.Request().Context()"| Auth["Auth, 2FA & RBAC Service\n(argon2id + Passkey/Email OTP + RBAC)"]
    Echo -->|"c.Request().Context()"| Workflow["Workflow Lifecycle & IDOR Service\n(Single State-Transition Owner)"]
    Echo -->|"c.Request().Context()"| OpsDash["System Manager Operational Dashboard\n(Triage, Health Checks, Security Ops)"]
    Auth -->|"SMTP 2FA OTP"| Mailpit["Mailpit (:1025 SMTP / :8025 Web UI)\nLocal 2FA Email OTP Sink"]
    Scheduler["Stale-Step Reminder Worker\n(Ticker + SIGTERM ctx shutdown)"] -->|"Flags steps > 72h"| Workflow
    Auth --> Store["Store Layer (sqlc + pgx/v5)\nTx Boundaries + Error Translation"]
    Workflow --> Store
    OpsDash --> Store
    Store -->|"pgxpool.Pool (:5434 host)"| PG[("PostgreSQL 17\n+ Append-Only audit_events Trigger")]
    EmbedMigrations["//go:embed migrations/*.sql\n(goose Provider)"] --> PG
    EmbedDocs["//go:embed docs/en + docs/jp\n(Arch, DB Schema, User/Admin Screens)"] --> OpsDash
```

### Core Architectural Invariants (Governed by `go-agent-skills`)

1. **One Binary Serves UI + API (`go-vue-spa-integration`, `go-docker-delivery`)**:
   - In local dev, Vite (`web/`) proxies `/api`, `/healthz`, and `/readyz` to the Go server (`:8080`); `compose.yaml` binds PostgreSQL on host `:5434` (Gate 0 `Q4=B`), Mailpit on `:8025` (Web UI) / `:1025` (SMTP for 2FA Email OTP), and **Swagger UI (`swaggerapi/swagger-ui`) on `:8081`** mounting `api/openapi.yaml` live (full per-unit REST catalog in [api-design.md](api-design.md)).
   - In production, `web/dist`, `migrations/*.sql`, and bilingual design docs (`docs/en/**`, `docs/jp/**`) are embedded via `//go:embed` (`unknown /api/* -> JSON 404`; non-API -> `index.html`; `/admin/docs` renders the embedded living Architecture, Database Schema, and User/Admin Screen Design Docs).
2. **Two-Stage 2FA Session Issuance + Managed RBAC (`go-security`)**:
   - Step 1 (`POST /api/v1/auth/login`) verifies `argon2id` password and issues only a `2fa_pending` challenge (`auth_challenges`), offering **WebAuthn Passkey** assertion if enrolled or **Email OTP** (delivered via SMTP/Mailpit).
   - Step 2 (`POST /api/v1/auth/2fa/email` or `/api/v1/auth/2fa/passkey/verify`) upgrades to a full `httpOnly`, `SameSite=Lax` session + CSRF token.
   - Route + service guards evaluate the union of permissions granted through `user_roles -> role_permissions -> permissions`.
3. **One Lifecycle Service Owns State Transitions & Department-Chain IDOR — Built via TDD (`go-testing`, `go-interfaces-and-design`)**:
   - Domain rules live in `internal/workflow` (plus `internal/auth`, `internal/catalog`, `internal/opsdash`) behind small consumer-side interfaces so **TDD (`Red → Green → Refactor`) failing test cases and exhaustive boundary edge-case unit tests** run as pure in-memory Go tests (`t.Run` + `go-cmp`, `testing/synctest`, `testing.F`) before Echo handlers wrap them, complemented by **Vitest** unit tests in `web/` and `testcontainers-go` DB integration tests:
     - **Amount-threshold step evaluation** (`workflow_steps.min_amount_yen` as data).
     - **Strict self-resolution ban (`Q2=B`)**: any step resolving to `request.applicant_id` fails validation (`422`), requiring an explicit upper-manager assignment or manager request type.
     - **Return & Direct-Resume rule (`Q1=B`)**: returning (`差し戻し`) and rejecting (`却下`) both enforce a **proper substantive comment (`>= 10` trimmed characters)**; resubmitting a returned request resumes directly at the step that returned it unless an amount edit altered the chain structure.
     - **Department-Chain, Workflow-Chain & Watcher IDOR predicate**:
       - `draft`: strictly `caller.id == request.applicant_id` (`404` to everyone else, including watchers).
       - Submitted (`status <> 'draft'`): allowed iff `caller.id == request.applicant_id`, OR (`caller.department_id == request.department_id` AND caller holds `requests:read_department_subordinates` AND `tierRank(caller) > tierRank(applicant)`), OR caller is an instantiated `step_instance` assignee/actor on `request`, OR caller is an explicit **Watcher / CC (`request_watchers`)** on `request` (read-only), OR caller is an active unrevoked delegate for the `active` step's assignee, OR caller holds RBAC `requests:read_all_submitted`. All denied by-ID probes return **`404 Not Found`**.
4. **Navbar Notification Bar, Decided Print View, Audit CSV Export & Actionable System Manager Dashboard**:
   - Every workflow mutation atomically writes fine-grained `notifications` rows (`step_assigned`, `request_resubmitted`, `step_progressed`, `request_approved`, `request_returned`, `request_rejected`, `comment_added`, `watcher_added`, `delegation_updated`, `stale_reminder`) powering the persistent top-navbar Notification Bar + unread counter, alongside an `audit_events` row in the same `pgx` transaction.
   - Decided (`approved` / `rejected`) requests expose a dedicated A4 `@media print` 稟議書 view (`/requests/:id/print`) with formal 決裁欄 stamp grid and proxy attribution.
   - Audit Explorer (`audit:read`) includes streaming **Audit CSV Export** (`GET /api/v1/admin/audit-events/export.csv`) with UTF-8 BOM, CSV formula-injection sanitisation (`go-security`), and self-audited `audit.exported_csv` logging.
   - `/admin` (`internal/opsdash` + `AdminOperationalDashboard.vue`) aggregates live stalled/blocked steps, department & chain readiness warnings, departmental flow breakdown, 2FA/session controls, and direct operational actions (emergency delegation, immediate stale-reminder sweep, passkey reset, session revocation).

---

## 2. Planned Repository Layout (`go-project-layout`)

Progressive Go layout — **no `pkg/`**, domain-capability packages under `internal/`, manual constructor wiring in `cmd/ringi/main.go`:

```text
ringi/
├── api/
│   └── openapi.yaml              # OpenAPI 3.1 contract -> web/src/api/schema.d.ts
├── aidlc-docs/                   # Living AIDLC state, audit trail, inception & unit docs
├── docs/                         # Bilingual living design docs (//go:embed -> /admin/docs)
│   ├── en/
│   │   ├── architecture/         # Local + production topology diagrams & overall system flows
│   │   ├── database/             # ER diagram + schema catalog (updated on every goose migration)
│   │   └── screens/              # Screen design docs for user/ and admin/ sides
│   └── jp/
│       ├── architecture/
│       ├── database/
│       └── screens/
├── cmd/
│   └── ringi/
│       └── main.go               # Thin entrypoint: serve | migrate | seed-demo (explicit CLI)
├── internal/
│   ├── config/                   # Env Config struct + fail-fast Validate() + Secret redaction + APP_ENV / TESTDATA_ENABLED
│   ├── testgen/                  # Journey engine + P1-P10 pattern registry + Clock + gated async job worker (named testgen so Go ./... never ignores it as fixture testdata/)
│   ├── auth/                     # argon2id, Email OTP (SMTP/Mailpit), WebAuthn Passkeys, sessions, CSRF, RBAC
│   ├── org/                      # Multi-department hierarchy, multi-head classification & reporting lines
│   ├── catalog/                  # RequestTypes, WorkflowSteps & data-driven min_amount_yen rules
│   ├── workflow/                 # Pure step engine, lifecycle service, department-chain IDOR, delegation, reminders
│   ├── notify/                   # Granular navbar notification builders, unread counter & feed operations
│   ├── opsdash/                  # Actionable System Manager Dashboard diagnostics & operational commands
│   ├── audit/                    # Typed append-only audit event builders & explorer filters
│   ├── store/                    # pgxpool wrapper, Tx helper, error translation, sqlc queries/dbgen
│   │   ├── queries/
│   │   └── dbgen/
│   └── httpapi/                  # Echo v5 server, middleware stack, central error handler, SPA mount
├── migrations/                   # Sequential 00001_*.sql goose migrations (sole sqlc schema source)
├── web/                          # Vue 3 + TypeScript + Vite + vue-i18n (ja default, en secondary)
│   └── src/
│       ├── styles/tokens/        # Design system tokens: primitive -> semantic -> component CSS vars
│       ├── i18n/                 # ja.json (default), en.json
│       ├── api/                  # Generated OpenAPI TS types + fetch client (CSRF + credentials)
│       ├── components/           # NavbarNotificationBar, StatusBadge, WaitDuration, StepTimeline, ProperCommentModal...
│       └── views/                # Login2FA, AccountSecurityPasskeys, PendingDashboard, MyRequests, WatchedRequests,
│                                 # DepartmentRequests, RequestDetail, RequestPrintView, RequestForm, Delegations,
│                                 # Admin/OperationalDashboard, Admin/UsersRBAC, Admin/Departments,
│                                 # Admin/RequestTypes, Admin/AuditExplorer (+ CSV export), Admin/DesignDocsViewer
├── Dockerfile                    # Multi-stage Node -> Go (CGO_ENABLED=0) -> distroless:nonroot
├── compose.yaml                  # Dev stack: app (:8080) + postgres (:5434) + mailpit (:8025/:1025) + swagger-ui (:8081)
├── compose.qa.yaml               # QA stack (ringi-qa): app (:8090) + postgres (:5435, vol ringi_qa) + mailpit (:8026/:1026)
├── .env.qa                       # Committed local-only QA env placeholders (APP_ENV=qa, TESTDATA_ENABLED=on)
├── sqlc.yaml                     # sqlc v2 pointing schema at migrations/
└── .golangci.yml                 # golangci-lint v2 quality gates
```

---

## 3. Entity Model Draft

```mermaid
erDiagram
    DEPARTMENTS ||--o{ USERS : "classifies (employee / manager / dept_head)"
    USERS ||--o{ USERS : "reports_to (same department)"
    USERS ||--o{ USER_ROLES : "assigned"
    ROLES ||--o{ USER_ROLES : "grants"
    ROLES ||--o{ ROLE_PERMISSIONS : "bundles"
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : "authorizes"
    USERS ||--o{ WEBAUTHN_CREDENTIALS : "enrolls passkeys"
    USERS ||--o{ AUTH_CHALLENGES : "verifies 2FA"
    USERS ||--o{ SESSIONS : "authenticates"
    USERS ||--o{ DELEGATIONS : "delegates (principal / delegate)"
    REQUEST_TYPES ||--|{ WORKFLOW_STEPS : "defines chain + min_amount_yen"
    DEPARTMENTS ||--o{ REQUESTS : "scopes department chain"
    REQUEST_TYPES ||--o{ REQUESTS : "categorizes"
    USERS ||--o{ REQUESTS : "submits (applicant)"
    REQUESTS ||--o{ STEP_INSTANCES : "instantiates per cycle"
    USERS ||--o{ STEP_INSTANCES : "assigned / acts"
    DELEGATIONS ||--o{ STEP_INSTANCES : "authorizes proxy action"
    REQUESTS ||--o{ REQUEST_WATCHERS : "shares read-only CC"
    USERS ||--o{ REQUEST_WATCHERS : "watches (参考共有)"
    REQUESTS ||--o{ COMMENTS : "records discussion"
    USERS ||--o{ NOTIFICATIONS : "receives in navbar bar"
    REQUESTS ||--o{ NOTIFICATIONS : "emits every update"
    REQUESTS ||--o{ AUDIT_EVENTS : "traced in"
    USERS ||--o{ AUDIT_EVENTS : "acts / on_behalf_of"
```

### Draft Table Specifications

#### 3.1 Multi-Department Hierarchy, Users, Mandatory 2FA & Managed RBAC (`U2`)
- **`departments`**
  - `id UUID PK`, `code TEXT UNIQUE NOT NULL` (`product`, `sales`, `customer_service`, `finance_admin`, `internal_audit`, plus admin-added codes)
  - `name_ja TEXT NOT NULL`, `name_en TEXT NOT NULL`, `is_active BOOLEAN NOT NULL DEFAULT true`
  - `primary_section_chief_id UUID NULL REFERENCES users(id)` (default section chief / manager fallback when `reports_to_id` is not set)
  - `primary_department_head_id UUID NULL REFERENCES users(id)` (default department head fallback when a department has multiple `department_head` users)
  - `created_at TIMESTAMPTZ NOT NULL`, `updated_at TIMESTAMPTZ NOT NULL`
- **`users`** *(Department-Wise Classification)*
  - `id UUID PK`, `email TEXT UNIQUE NOT NULL`, `password_hash TEXT NOT NULL` (`argon2id`)
  - `name_ja TEXT NOT NULL`, `name_en TEXT NOT NULL`
  - `department_id UUID NOT NULL REFERENCES departments(id)`
  - `department_tier TEXT NOT NULL CHECK (department_tier IN ('employee', 'manager', 'department_head'))` — allows `1..N` employees, `1..N` managers (`section_chief`), and **`1..N` department heads** per department and across multiple departments.
  - `reports_to_id UUID NULL REFERENCES users(id)` (optional direct upward supervisor in the same department, e.g. routing a specific Product team to one of Product's two Department Heads)
  - `is_finance_approver BOOLEAN NOT NULL DEFAULT false`
  - `locale TEXT NOT NULL DEFAULT 'ja' CHECK (locale IN ('ja', 'en'))`
  - `is_active BOOLEAN NOT NULL DEFAULT true`, `created_at TIMESTAMPTZ NOT NULL`, `updated_at TIMESTAMPTZ NOT NULL`
- **`roles`**, **`permissions`**, **`role_permissions`**, **`user_roles`** *(Managed RBAC)*
  - `roles`: `id UUID PK`, `code TEXT UNIQUE NOT NULL` (`applicant`, `approver`, `workflow_admin`, `auditor`, `admin`, or custom), `name_ja`, `name_en`, `is_system BOOLEAN NOT NULL DEFAULT false`, `created_at`, `updated_at`.
  - `permissions`: `code TEXT PRIMARY KEY` (`requests:create`, `requests:read_own`, `requests:read_department_subordinates`, `requests:read_all_submitted`, `steps:act_assigned`, `delegations:manage_own`, `delegations:manage_any`, `catalog:manage`, `departments:manage`, `users:manage`, `users:manage_2fa`, `rbac:manage`, `admin:dashboard`, `jobs:trigger`, `audit:read`), `description_ja`, `description_en`.
  - `role_permissions`: `(role_id UUID REFERENCES roles(id), permission_code TEXT REFERENCES permissions(code))` PK.
  - `user_roles`: `(user_id UUID REFERENCES users(id), role_id UUID REFERENCES roles(id))` PK.
- **`webauthn_credentials`** *(Passkeys — Self-Service & Admin Account Setup)*
  - `id UUID PK`, `user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE`
  - `credential_id BYTEA UNIQUE NOT NULL`, `public_key BYTEA NOT NULL`, `sign_count BIGINT NOT NULL DEFAULT 0`, `aaguid BYTEA NULL`, `transports TEXT[] NOT NULL DEFAULT '{}'`
  - `label TEXT NOT NULL` (e.g., `"MacBook Pro Touch ID"`), `last_used_at TIMESTAMPTZ NULL`, `created_at TIMESTAMPTZ NOT NULL`.
- **`auth_challenges`** *(2FA Pre-Auth State: Email OTP & WebAuthn Ceremonies)*
  - `id UUID PK`, `user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE`
  - `kind TEXT NOT NULL CHECK (kind IN ('login_email_otp', 'login_webauthn', 'register_webauthn'))`
  - `secret_hash BYTEA NOT NULL` (SHA-256 of pre-auth cookie token / OTP / WebAuthn session payload), `otp_hash BYTEA NULL`, `challenge_json JSONB NULL`
  - `attempts INT NOT NULL DEFAULT 0`, `max_attempts INT NOT NULL DEFAULT 5`
  - `expires_at TIMESTAMPTZ NOT NULL`, `consumed_at TIMESTAMPTZ NULL`, `created_at TIMESTAMPTZ NOT NULL`.
- **`sessions`**
  - `token_hash BYTEA PRIMARY KEY`, `csrf_token TEXT NOT NULL`, `user_id UUID NOT NULL REFERENCES users(id)`, `auth_method TEXT NOT NULL CHECK (auth_method IN ('email_otp', 'passkey'))`, `expires_at TIMESTAMPTZ NOT NULL`, `created_at TIMESTAMPTZ NOT NULL`.

#### 3.2 Request Types & Data-Driven Approval Chains (`U3`)
- **`request_types`**
  - `id UUID PK`, `code TEXT UNIQUE NOT NULL` (`expense`, `leave`, `purchase`, `generic`, plus admin-configured types such as manager-level chains per `Q2=B`)
  - `name_ja TEXT NOT NULL`, `name_en TEXT NOT NULL`, `description_ja TEXT NOT NULL`, `description_en TEXT NOT NULL`
  - `amount_policy TEXT NOT NULL CHECK (amount_policy IN ('required', 'optional', 'none'))`
  - `field_defs JSONB NOT NULL DEFAULT '[]'`
  - `is_active BOOLEAN NOT NULL DEFAULT true`, `created_at TIMESTAMPTZ NOT NULL`, `updated_at TIMESTAMPTZ NOT NULL`
- **`workflow_steps`** *(The Amount Rule as Data — Gate 0 `Q3=A`)*
  - `id UUID PK`, `request_type_id UUID NOT NULL REFERENCES request_types(id) ON DELETE CASCADE`
  - `position INT NOT NULL` (`UNIQUE (request_type_id, position)`)
  - `label_ja TEXT NOT NULL`, `label_en TEXT NOT NULL`
  - `approver_kind TEXT NOT NULL CHECK (approver_kind IN ('user', 'role'))`
  - `approver_user_id UUID NULL REFERENCES users(id)`
  - `approver_role TEXT NULL CHECK (approver_role IN ('applicant_section_chief', 'applicant_department_head', 'finance_approver'))`
  - `min_amount_yen BIGINT NULL CHECK (min_amount_yen IS NULL OR min_amount_yen >= 0)` — **`NULL` = unconditional; `100000` = inserted iff `request.amount_yen >= 100000`**.

#### 3.3 Requests, Step Instances (with Proper Comment Constraints) & Comments (`U4`–`U5`)
- **`requests`**
  - `id UUID PK`, `request_number TEXT UNIQUE NOT NULL` (`RNG-2026-0001`)
  - `request_type_id UUID NOT NULL REFERENCES request_types(id)`
  - `applicant_id UUID NOT NULL REFERENCES users(id)`
  - `department_id UUID NOT NULL REFERENCES departments(id)` (snapshotted from applicant's department for deterministic department-chain IDOR & audit filtering)
  - `title TEXT NOT NULL`, `amount_yen BIGINT NULL CHECK (amount_yen IS NULL OR amount_yen >= 0)`, `reason TEXT NOT NULL`
  - `details JSONB NOT NULL DEFAULT '{}'`
  - `status TEXT NOT NULL CHECK (status IN ('draft', 'in_review', 'returned', 'approved', 'rejected', 'withdrawn'))`
  - `current_cycle INT NOT NULL DEFAULT 1`, `current_step_position INT NULL`, `returned_from_position INT NULL` (supports Gate 0 `Q1=B` direct resume at the step that returned the request!)
  - `submitted_at TIMESTAMPTZ NULL`, `completed_at TIMESTAMPTZ NULL`, `created_at TIMESTAMPTZ NOT NULL`, `updated_at TIMESTAMPTZ NOT NULL`
- **`step_instances`**
  - `id UUID PK`, `request_id UUID NOT NULL REFERENCES requests(id)`
  - `cycle INT NOT NULL`, `position INT NOT NULL` (`UNIQUE (request_id, cycle, position)`)
  - `label_ja TEXT NOT NULL`, `label_en TEXT NOT NULL`
  - `assignee_id UUID NOT NULL REFERENCES users(id)` (`CHECK` / service rule: `assignee_id <> request.applicant_id` per `Q2=B`)
  - `acted_by_id UUID NULL REFERENCES users(id)`
  - `delegation_id UUID NULL REFERENCES delegations(id)`, `on_behalf_of_id UUID NULL REFERENCES users(id)`
  - `status TEXT NOT NULL CHECK (status IN ('queued', 'active', 'approved', 'returned', 'rejected', 'withdrawn', 'cancelled', 'carried_forward'))` (`carried_forward` cleanly marks upstream steps preserved when resuming directly at `returned_from_position` per `Q1=B`!)
  - `activated_at TIMESTAMPTZ NULL`, `acted_at TIMESTAMPTZ NULL`, `reminded_at TIMESTAMPTZ NULL`
  - `comment TEXT NULL` — **DB & Domain Check**: `status NOT IN ('returned', 'rejected', 'withdrawn') OR char_length(btrim(comment)) >= 10` (guarantees a proper substantive comment on every rejection, return, and withdrawal!).
- **`request_watchers`** *(Watchers / CC — 参考共有)*
  - `(request_id UUID REFERENCES requests(id) ON DELETE CASCADE, user_id UUID REFERENCES users(id))` composite PK
  - `added_by_id UUID NOT NULL REFERENCES users(id)`, `created_at TIMESTAMPTZ NOT NULL`
  - Grants **read-only** visibility once `requests.status <> 'draft'` (zero approval/edit authority; auditable via `watcher.added` / `watcher.removed`).
- **`comments`**
  - `id UUID PK`, `request_id UUID NOT NULL REFERENCES requests(id)`, `author_id UUID NOT NULL REFERENCES users(id)`, `body TEXT NOT NULL CHECK (char_length(btrim(body)) >= 1)`, `created_at TIMESTAMPTZ NOT NULL`.

#### 3.4 Delegations, Granular Navbar Notifications & Append-Only Audit Trail (`U6`–`U7`)
- **`delegations`**
  - `id UUID PK`, `principal_id UUID NOT NULL REFERENCES users(id)`, `delegate_id UUID NOT NULL REFERENCES users(id)` (`CHECK (principal_id <> delegate_id)`)
  - `created_by_id UUID NOT NULL REFERENCES users(id)` (supports both self-service delegation and System Manager emergency delegation from `/admin`!)
  - `starts_at TIMESTAMPTZ NOT NULL`, `ends_at TIMESTAMPTZ NOT NULL` (`CHECK (ends_at > starts_at)`)
  - `reason TEXT NOT NULL DEFAULT ''`, `revoked_at TIMESTAMPTZ NULL`, `created_at TIMESTAMPTZ NOT NULL`
- **`notifications`** *(Feeds Persistent Navbar Notification Bar & Live Unread Count)*
  - `id UUID PK`, `recipient_id UUID NOT NULL REFERENCES users(id)`
  - `kind TEXT NOT NULL CHECK (kind IN ('step_assigned', 'request_resubmitted', 'step_progressed', 'request_approved', 'request_returned', 'request_rejected', 'request_withdrawn', 'comment_added', 'watcher_added', 'delegation_updated', 'stale_reminder'))`
  - `request_id UUID NULL REFERENCES requests(id)`, `delegation_id UUID NULL REFERENCES delegations(id)`, `actor_id UUID NULL REFERENCES users(id)`
  - `payload JSONB NOT NULL DEFAULT '{}'` (request number, localized step label, actor name, department, comment excerpt)
  - `read_at TIMESTAMPTZ NULL`, `created_at TIMESTAMPTZ NOT NULL` (indexed on `(recipient_id, read_at, created_at DESC)` for `< 10 ms` navbar unread count + drawer load).
- **`audit_events`** *(Strictly Append-Only, FK-Free Snapshot Columns per `ADR-015` / QA `Q1`)*
  - `id BIGSERIAL PRIMARY KEY`, `public_id UUID UNIQUE NOT NULL`
  - `occurred_at TIMESTAMPTZ NOT NULL DEFAULT now()`
  - `actor_kind TEXT NOT NULL CHECK (actor_kind IN ('user', 'system'))`
  - `actor_id UUID NULL`, `on_behalf_of_id UUID NULL`, `department_id UUID NULL`, `request_id UUID NULL` *(all indexed UUID snapshot columns with **zero** `REFERENCES` constraints to mutable/deletable tables so batch cleanup never conflicts with the append-only trigger)*
  - `event_type TEXT NOT NULL` (includes `request.withdrawn`, `testdata.generate_triggered`, `testdata.generate_completed`, `testdata.batch_cleaned`), `entity_type TEXT NOT NULL`, `entity_id UUID NOT NULL`
  - `metadata JSONB NOT NULL DEFAULT '{}'`
  - **Database Trigger**: `BEFORE UPDATE OR DELETE ON audit_events FOR EACH ROW EXECUTE FUNCTION forbid_audit_events_mutation()`.

#### 3.5 Async Jobs & QA Test-Data Ledger (`QA Foundation` — `ADR-015`, `ADR-017`)
- **`jobs`**
  - `id UUID PRIMARY KEY`, `type TEXT NOT NULL` (`testdata.generate`)
  - `payload JSONB NOT NULL DEFAULT '{}'`, `status TEXT NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'failed'))`
  - `progress JSONB NOT NULL DEFAULT '{}'`, `error TEXT NULL`, `created_by UUID NULL`
  - `started_at TIMESTAMPTZ NULL`, `completed_at TIMESTAMPTZ NULL`, `created_at TIMESTAMPTZ NOT NULL`, `updated_at TIMESTAMPTZ NOT NULL`
- **`testdata_batches`** *(Domain tables carry ZERO test columns)*
  - `id UUID PRIMARY KEY`, `job_id UUID NULL REFERENCES jobs(id) ON DELETE SET NULL`
  - `pattern TEXT NOT NULL`, `seed BIGINT NOT NULL`, `requested_count INT NOT NULL`, `counts JSONB NOT NULL DEFAULT '{}'`
  - `status TEXT NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'failed'))`
  - `created_by UUID NULL`, `created_at TIMESTAMPTZ NOT NULL`, `completed_at TIMESTAMPTZ NULL`
- **`testdata_records`**
  - `batch_id UUID NOT NULL REFERENCES testdata_batches(id) ON DELETE CASCADE`
  - `pattern TEXT NOT NULL`, `entity_type TEXT NOT NULL`, `entity_id UUID NOT NULL`, `created_at TIMESTAMPTZ NOT NULL`
  - `PRIMARY KEY (entity_type, entity_id)` + index on `(batch_id)`.
