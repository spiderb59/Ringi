# Units of Work & Delivery Plan — Ringi

## Process Discipline (Hard Rules)

1. **Never commit to `main`**: Bootstrap (`LICENSE`, `.gitignore`, planning `README.md` / `README.ja.md`) was the sole direct-to-`main` work.
2. **Pull `main` before branching**: At the start of every unit, fetch and pull the author-merged `main` (`git checkout main && git pull origin main && git checkout -b unit/<N>-<slug>`).
3. **One branch and one Pull Request per unit (`U0`–`U10`)**: Never merge any PR — the author reviews and merges every PR himself.
4. **Hard Stop after `U0`**: No scaffolding or application code begins until the author reviews, edits (if needed), approves, and merges the `U0` Inception PR.
5. **Skills installed before code**:
   - At the start of **U1** (before writing any Go or Vue code): clone and install [`spiderb59/go-agent-skills`](https://github.com/spiderb59/go-agent-skills) (all 20 Go skills) and the 5 applicable frontend skills (`design-system`, `ui-ux-pro-max`, `design`, `brand`, `ui-styling` — excluding `banner-design` and `slides`) from `spiderb59/kafal-kids` (`develop`, `.agents/skills/`) into `.agents/skills/`.
6. **Contract-First API & Docker Swagger UI Per Unit ([api-design.md](api-design.md))**:
   - `compose.yaml` hosts **`swagger-ui` (`:8081`)** mounting `api/openapi.yaml` live alongside `app` (`:8080`), `postgres` (`:5434`), and `mailpit` (`:8025`).
   - Every capability has its own dedicated REST endpoint (`GET`, `POST`, `PUT`, `DELETE` — no overloaded catch-all endpoints; `audit_events` and `docs` strictly `GET`-only).
   - Every unit (`U1`–`U7`) updates `api/openapi.yaml` first, verifies its endpoints in Docker Swagger UI, regenerates `web/src/api/schema.d.ts` (`openapi-typescript`), and passes a CI OpenAPI/TypeScript drift check.
7. **Always Create or Update Bilingual Living Design & Diagram Docs (`docs/en/` & `docs/jp/`)**:
   - Across **every unit (`U1`–`U10`)**, maintain three living design & diagram sets in **both English (`docs/en/`) and Japanese (`docs/jp/`)** in strict parity (enforced as part of every unit's Definition of Done):
     1. **Architectural Diagram & System Flow (`docs/{en,jp}/architecture/`)**: Overall architecture for **local development** (Docker Compose stack, Vite proxy, Mailpit, Swagger UI) **and how production topology looks** (single embedded `distroless:nonroot` Go binary behind TLS ingress, managed Postgres, SMTP, cookie/CSRF trust boundaries), component diagrams, and end-to-end request/auth/approval/audit sequence flows.
     2. **Database Schema Diagram & Catalog (`docs/{en,jp}/database/`)**: Updated **on every `goose` migration** — full `erDiagram`, table/column/index/FK definitions, and append-only trigger specs matching `migrations/` and `sqlc`.
     3. **Screen Design Documents — Both User Side & Admin Side (`docs/{en,jp}/screens/user/` & `docs/{en,jp}/screens/admin/`)**: Layout structure, states (empty/loading/error), component hierarchy, interaction flows, and RBAC/IDOR visibility rules for every User screen and every Admin screen.
   - `docs/en/` and `docs/jp/` are embedded into the Go binary via `//go:embed` and served read-only inside the **Admin Panel Design Docs Viewer (`/admin/docs`)** when the System Admin opens it (with live `JP` / `EN` toggle and Mermaid diagram rendering).
8. **Strict Test-Driven Development (TDD: `Red → Green → Refactor`) & Edge-Case Unit Tests (`go-testing`)**:
   - Every Construction unit (`U1`–`U9`) follows **TDD**: write the **failing test cases first (`Red`)** — ideally as the initial `test(unit-N): ...` commit on the unit branch — implement the minimal production code to pass (`Green`), and clean up (`Refactor`).
   - Every domain package (`internal/config`, `internal/auth`, `internal/org`, `internal/catalog`, `internal/workflow`, `internal/notify`, `internal/opsdash`, `internal/audit`) and frontend logic module (`web/src/**/__tests__/` via **Vitest**) must include table-driven subtests (`t.Run` + `google/go-cmp`) explicitly covering **boundary values, negative authorisation/IDOR probes, invalid state transitions, concurrency races, and malformed inputs** before HTTP handlers or UI views are wired.

---

## Dependency Graph

```mermaid
flowchart TD
    U0["U0: Inception Pack + REST API Design (HARD STOP)"] --> U1["U1: Scaffold, Walking Skeleton & Docker Swagger UI (:8081)"]
    U1 --> U1QA["U1-QA: QA Foundation (ringi-qa Stack, Ledger, Worker, Playwright Harness)"]
    U1QA --> U2["U2: Mandatory 2FA (Mailpit OTP + Passkeys), Multi-Dept Users & Managed RBAC (+ First Real E2E)"]
    U2 --> U3["U3: Request Types & Data-Driven Chains (Amount Rule + Q2/Q3)"]
    U3 --> U4["U4: Lifecycle Core (Direct-Resume Q1, Proper Reject Comments, Dept-Chain IDOR)"]
    U4 --> U5["U5: Pending Dashboard, My/Dept Requests & Detail Timeline"]
    U4 --> U6["U6: Delegation, Persistent Navbar Notification Bar & Stale Reminder Job"]
    U5 --> U7["U7: Append-Only Audit Coverage, Auditor Explorer & Actionable System Manager Dashboard"]
    U6 --> U7
    U7 --> U8["U8: Design System Token Audit & JA/EN i18n Polish"]
    U8 --> U9["U9: Security/IDOR/RBAC/2FA Hardening, testcontainers & Multi-Dept Demo Seed"]
    U9 --> U10["U10: Product README (EN/JA), Screenshots, CHANGELOG & Close-out"]
```

---

## Unit Breakdown (`U0`–`U10`)

### U0 — Inception Pack *(Current Unit — HARD STOP)*
- **Branch**: `unit/0-inception`
- **Deliverables**: `aidlc-docs/inception/` (`personas.md` with 10 multi-department personas, `stories.md` with `US-01`–`US-24`, `requirements.md`, `api-design.md` full per-unit REST catalog, `components.md`, `decisions.md`, `unit-of-work.md`, `inception-questions.md` answered `Q1=B, Q2=B, Q3=A, Q4=B`), `aidlc-docs/aidlc-state.md`, `aidlc-docs/audit.md`, and README status update.
- **Gate**: Open PR #1 and stop. Wait for author review and merge.

### U1 — Scaffold & Walking Skeleton
- **Branch**: `unit/1-scaffold`
- **Governing skills**: `go-project-layout`, `go-quality-gates`, `go-config`, `go-logging`, `go-http-production`, `go-echo`, `go-pgx-deep`, `go-migrations-goose`, `go-sqlc-workflow`, `go-vue-spa-integration`, `go-docker-delivery`, `design-system`.
- **Deliverables**:
  - Install Go + frontend skills into `.agents/skills/`.
  - Progressive Go layout (`cmd/ringi/main.go`, `internal/config`, `internal/store`, `internal/httpapi`), `migrations/00001_init_system_meta.sql` (walking skeleton table end-to-end via `sqlc`), `sqlc.yaml` v2 (`pgx/v5`), embedded `goose.NewProvider`.
  - Embedded Vue 3 + Vite + TypeScript + `vue-i18n` (`ja` default, `en` secondary) SPA skeleton with 3-tier CSS token system (`paper`, `ink`, `pine`, `moss`, `vermillion`, `sand`) and `api/openapi.yaml` -> `openapi-typescript` wiring.
  - Multi-stage `Dockerfile`, `.dockerignore`, `compose.yaml` (`app :8080`, `postgres:17-alpine :5434` per `Q4=B`, `mailpit :8025 / :1025`, and **`swagger-ui :8081`** mounting `./api/openapi.yaml` with `withCredentials: true`), `.golangci.yml`, `Makefile`, and GitHub Actions CI (`go vet` → `golangci-lint` → `go test -race`, `sqlc` drift check, OpenAPI -> TypeScript drift check, `docs/en` ↔ `docs/jp` bilingual parity check, `vue-tsc` + `vite build`).
  - Seed initial `docs/en/` and `docs/jp/` foundation (`architecture/system-architecture.md` covering local vs. production topology & flows, `database/schema.md` for `00001`, and `screens/` index).
  - **Unit 1 API Endpoints (`api/openapi.yaml` + Swagger UI)**: `GET /healthz`, `GET /readyz`, `GET /api/v1/meta`.
  - **TDD & Edge-Case Unit Tests (`Red → Green → Refactor`)**:
    - `Config.Validate()` fail-fast table tests (missing `DATABASE_URL`, zero/negative timeouts, out-of-range ports, `Secret.LogValue()` credential redaction in `slog`).
    - HTTP routing boundary tests: `/healthz` `200`, `/readyz` `503` when DB pool ping fails, unknown `/api/v1/unknown` returning JSON `404` (never `index.html`), non-API `/requests/123` serving embedded `index.html`.
    - Vitest setup + initial token/i18n smoke test.

### U1-QA — QA Foundation (Isolated `ringi-qa` Environment, Async Journey Engine, Ledger & Playwright Harness)
- **Governing skills**: `go-concurrency`, `go-postgres-testing`, `go-migrations-goose`, `go-sqlc-workflow`, `go-vue-spa-integration`, `go-docker-delivery`, `go-security`, `design-system`, `ui-ux-pro-max`.
- **Deliverables**:
  - Record finalized QA decisions `ADR-015`–`ADR-020` (`Q1`–`Q6`) and [test-data-matrix.md](../qa/test-data-matrix.md) (`P1`–`P10`).
  - **Isolated QA Compose Stack (`compose.qa.yaml`, project `ringi-qa`, `.env.qa`)**: `app :8090` (`APP_ENV=qa`, `TESTDATA_ENABLED=on`), `postgres :5435` (volume `ringi_qa`), `mailpit :8026` UI / `:1026` SMTP (no QA Swagger container — shared dev `:8081` Swagger UI + each app serving `GET /api/openapi.yaml`). Make targets: `qa-up`, `qa-down`, `qa-reset`, `qa-seed`, `fe-qa`, `fe-dev`, `test-unit`, `test-endpoint`, `test-e2e`, `test-all`.
  - **Backend-Truth QA Banner (`Q2`)**: `GET /api/v1/meta` exposes `environment`; SPA renders persistent vermillion **`QA ENVIRONMENT`** banner + `"(QA)"` document title suffix whenever `environment === "qa"`, plus unauthenticated login shell placeholder ready for `U2`.
  - **Schema & Ledger (`Q1`)**: `00002_qa_foundation.sql` adding FK-free append-only `audit_events` (with `BEFORE UPDATE OR DELETE` trigger), `jobs`, `testdata_batches`, and `testdata_records` + `sqlc` queries.
  - **Gated Worker, Journey Engine & CLI (`Q3`, `Q4`, `Q6`)**: Background `testdata.generate` worker (booting only when `TESTDATA_ENABLED=on`, drained on `SIGTERM`), `Clock`-injected journey engine + pattern registry (0 journeys registered until `U4`; completes truthfully reporting `0` patterns), CLI `ringi app:generate-test-data {pattern|--all}` (enqueues & waits by default; `--async` opts out), and admin-gated endpoints `POST /api/v1/admin/dev-tools/testdata/generate`, `GET .../jobs/{jobId}`, `GET .../batches`, `DELETE .../batches/{batchId}` (answering `404` when `TESTDATA_ENABLED` is off).
  - **Playwright E2E Harness**: Configured strictly against QA (`:8090` + Mailpit `:8026`), per-worker mailbox identities (`worker{n}@qa.local`), `0` local / `2` CI retries with flaky-quarantine reporter, and initial QA boot + login shell + QA banner smoke spec wired into CI.
- **TDD & Edge-Case Tests**:
  - `GET /api/v1/meta` reflects `development` vs `qa` vs `production`; Vitest verifies QA banner & `(QA)` title appear **only** on `"qa"`.
  - `testcontainers-go` endpoint suite (`make test-endpoint`) validating OpenAPI operations: `TESTDATA_ENABLED=off -> 404` on all 4 dev-tools routes; `on -> 401/403/202`; 0-pattern job truthful completion; batch `DELETE` removing exact ledger rows while preserving other batches and `audit_events` (plus trigger rejecting `UPDATE`/`DELETE` on `audit_events`).

### U2 — Mandatory 2FA (Email OTP + Passkeys), Multi-Department Users & Managed RBAC
- **Branch**: `unit/2-auth-2fa-users-rbac`
- **Governing skills**: `go-security`, `go-echo`, `go-vue-spa-integration`, `go-sqlc-workflow`, `go-testing`, `ui-styling`.
- **Deliverables**:
  - Migrations + `sqlc` for `departments` (`Product`, `Sales`, `Customer Service`, `Finance & Admin`, `Internal Audit` + custom), `users` (department-wise classification: `department_id`, `department_tier` supporting multiple managers and **multiple Department Heads**, `reports_to_id`), managed RBAC (`roles`, `permissions`, `role_permissions`, `user_roles`), `webauthn_credentials` (Passkeys), `auth_challenges`, and `sessions`.
  - Two-stage login (`argon2id` password → mandatory 2FA via **Email OTP** over SMTP/Mailpit OR **WebAuthn Passkey**), self-service Account Security Passkey registration/removal (including from the Admin's own account), audited Admin Passkey reset, `httpOnly` + `SameSite=Lax` cookies + CSRF middleware.
  - Admin Departments, Users, and RBAC Roles/Permissions management UI + API.
  - Update `docs/{en,jp}/architecture/`, `docs/{en,jp}/database/schema.md` (auth/2FA/org/RBAC tables), and `docs/{en,jp}/screens/{user,admin}/` (Login/2FA, Account Security Passkeys, Admin Users/Departments/RBAC).
  - **Unit 2 API Endpoints (`api/openapi.yaml` + Swagger UI)**:
    - Auth & 2FA: `POST /api/v1/auth/login`, `POST /api/v1/auth/2fa/email/verify`, `POST /api/v1/auth/2fa/email/resend`, `POST /api/v1/auth/2fa/passkey/begin`, `POST /api/v1/auth/2fa/passkey/finish`, `DELETE /api/v1/auth/session`, `GET /api/v1/auth/me`, `PUT /api/v1/auth/me/preferences`, `PUT /api/v1/auth/me/password`.
    - Passkeys: `GET /api/v1/auth/me/passkeys`, `POST /api/v1/auth/me/passkeys/begin`, `POST /api/v1/auth/me/passkeys/finish`, `PUT /api/v1/auth/me/passkeys/{passkeyId}`, `DELETE /api/v1/auth/me/passkeys/{passkeyId}`.
    - Departments: `GET /api/v1/departments`, `GET`/`POST` `/api/v1/admin/departments`, `GET`/`PUT`/`DELETE` `/api/v1/admin/departments/{departmentId}`.
    - Users & Security: `GET /api/v1/users/directory`, `GET`/`POST` `/api/v1/admin/users`, `GET`/`PUT`/`DELETE` `/api/v1/admin/users/{userId}`, `PUT /api/v1/admin/users/{userId}/roles`, `DELETE /api/v1/admin/users/{userId}/sessions`, `DELETE /api/v1/admin/users/{userId}/passkeys`.
    - Managed RBAC: `GET /api/v1/admin/rbac/permissions`, `GET`/`POST` `/api/v1/admin/rbac/roles`, `GET`/`PUT`/`DELETE` `/api/v1/admin/rbac/roles/{roleId}`.
  - **TDD & Edge-Case Unit Tests (`Red → Green → Refactor`)**:
    - 2FA state isolation: `2fa_pending` pre-auth cookie rejected (`401`) on every protected `/api/v1/*` route; Email OTP exact 5-minute TTL boundary, wrong-code attempt increment, lockout at `max_attempts`, replay of consumed OTP, and resend rate-limit.
    - WebAuthn Passkey edge cases: wrong RP origin, non-monotonic/cloned `sign_count` alert, cross-user `PUT`/`DELETE /auth/me/passkeys/{otherUserPasskeyId}` returning `404` (IDOR).
    - Org & RBAC invariants: `reports_to_id` pointing across departments or to an equal/lower `department_tier` (`422`), removing `rbac:manage` or deactivating the last active `admin` (`409`), user deactivation immediately invalidating existing sessions, missing CSRF header on `POST`/`PUT`/`DELETE` (`403`).
  - **Playwright E2E Growth (`U2`)**: First real end-to-end authentication flow against `ringi-qa` (`:8090`) — full login + Email OTP retrieval via QA Mailpit API (`:8026`) in parallel workers with unique `worker{n}@qa.local` mailboxes and zero session backdoors.

### U3 — Request Types & Chain Configuration (Amount Rule as Data)
- **Branch**: `unit/3-request-types-and-chains`
- **Governing skills**: `go-interfaces-and-design`, `go-sqlc-workflow`, `go-echo`, `go-testing`, `ui-styling`.
- **Deliverables**:
  - `request_types` (経費 Expense, 休暇 Leave, 購買 Purchase, 汎用 Generic + manager chains) and `workflow_steps` (ordered `position`, `user` or `role IN ('applicant_section_chief', 'applicant_department_head', 'finance_approver')` per `Q3=A`, nullable `min_amount_yen` threshold) migrations + `sqlc` queries.
  - Pure chain-resolution engine + table-driven unit tests verifying `min_amount_yen` insertion, multi-department / multi-head resolution, and strict self-resolution rejection (`Q2=B`).
  - Admin Request Types & Chain Builder form UI + API.
  - Update `docs/{en,jp}/database/schema.md` (`request_types`, `workflow_steps`) and `docs/{en,jp}/screens/admin/` (Request Types & Chain Builder).
  - **Unit 3 API Endpoints (`api/openapi.yaml` + Swagger UI)**:
    - Catalog & Live Chain Preview: `GET /api/v1/request-types`, `GET /api/v1/request-types/{typeId}`, `POST /api/v1/request-types/{typeId}/preview-chain`.
    - Admin Catalog & Chains: `GET`/`POST` `/api/v1/admin/request-types`, `GET`/`PUT`/`DELETE` `/api/v1/admin/request-types/{typeId}`, `GET`/`PUT` `/api/v1/admin/request-types/{typeId}/steps`.
  - **TDD & Edge-Case Unit Tests (`Red → Green → Refactor`)**:
    - Amount-threshold boundary table tests: `amount_yen = 99_999` (omits `min_amount_yen = 100_000` step), `amount_yen = 100_000` (includes step — exact inclusive boundary), `amount_yen = 100_001` (includes step), `amount_yen = 0`, negative Yen (`422`), missing amount on `required` policy vs present amount on `none` policy (`422`).
    - Multi-Department-Head resolution: deterministic resolution via `applicant.reports_to_id` vs `department.primary_department_head_id` when a department (e.g., Product) has 2+ Department Heads; explicit error when a target role has zero active holders.
    - Self-approval ban (`Q2=B`): submitting a chain where any step resolves to `applicant_id` fails with `422` (never silently skipped).

### U4 — Lifecycle Core Service, Direct-Resume Return (`Q1=B`), Proper Rejection Comments & Department-Chain IDOR
- **Branch**: `unit/4-lifecycle-core`
- **Governing skills**: `go-error-handling`, `go-context`, `go-interfaces-and-design`, `go-sqlc-workflow`, `go-echo`, `go-security`, `go-testing`.
- **Deliverables**:
  - `requests`, `step_instances` (with `char_length(btrim(comment)) >= 10` proper comment constraint on `returned`/`rejected`), `request_watchers` （Watchers / CC 参考共有）, `comments`, and foundational `audit_events` migrations + `sqlc` queries.
  - Single `internal/workflow` service implementing `CreateDraft`, `UpdateDraft`, `Submit`, `ApproveStep`, `ReturnStep` （差し戻し with proper comment）, `Resubmit` (resuming directly at the returning step unless amount edit changed chain structure per `Q1=B`), `RejectStep` （却下 with proper comment）, `Withdraw` （取り下げ — terminal applicant cancellation with reason）, `AddWatcher`, `RemoveWatcher`, `AddComment`, and **Department-Chain + Workflow-Chain + Watcher IDOR enforcement** (`404 Not Found` on cross-department / peer / subordinate / draft probes) — thoroughly unit-tested as pure domain logic before HTTP handlers wrap it.
  - Update `docs/{en,jp}/architecture/` (lifecycle & IDOR sequence flows) and `docs/{en,jp}/database/schema.md` (`requests`, `step_instances`, `request_watchers`, `comments`, `audit_events`).
  - Echo v5 handlers + `api/openapi.yaml` + Swagger UI endpoints:
    - Queues & Scoped Lists: `GET /api/v1/dashboard/pending`, `GET /api/v1/requests`, `GET /api/v1/requests/watched`, `GET /api/v1/requests/department`.
    - Request CRUD, Lifecycle & Print Payload: `POST /api/v1/requests`, `GET`/`PUT`/`DELETE` `/api/v1/requests/{requestId}`, `POST /api/v1/requests/{requestId}/submit`, `POST /api/v1/requests/{requestId}/resubmit`, `POST /api/v1/requests/{requestId}/withdraw`, `GET /api/v1/requests/{requestId}/print`.
    - Step Decisions: `POST /api/v1/requests/{requestId}/steps/{stepId}/approve`, `POST .../return`, `POST .../reject`.
    - Watchers / CC & Comments: `GET`/`POST` `/api/v1/requests/{requestId}/watchers`, `DELETE /api/v1/requests/{requestId}/watchers/{userId}`, `GET`/`POST` `/api/v1/requests/{requestId}/comments`.
  - **TDD & Edge-Case Unit Tests (`Red → Green → Refactor`)**:
    - Substantive rejection/return comment edge cases: `""`, `"   "`, `"\n\t"`, `"NG"`, `"不可"`, 9-rune string (`422`) vs exact 10-rune Japanese/English rationale (`200`), plus multi-byte UTF-8 rune-count verification.
    - Direct-resume return (`Q1=B`) & withdrawal （取り下げ） edge cases: Step 2 returns → text-only edit → Cycle 2 resumes directly at Step 2 (`Step 1 = carried_forward`); Step 2 returns → amount edited from `¥85,000` to `¥120,000` (crossing threshold & changing chain structure) → newly inserted Department Head step cannot be bypassed; `Withdraw` succeeds for `applicant_id` on `in_review` with `>= 10`-rune reason (marks active step `withdrawn`, cancels queued steps, notifies active approver + watchers, emits `request.withdrawn`), and fails on another user's request (`404`), on `draft`/`approved`/`rejected`/`withdrawn` (`409`), or with blank/short reason (`422`); illegal edits/actions on `in_review`, `approved`, `rejected`, or `withdrawn` requests (`409`); concurrent double-approve race (`:execrows == 0 -> 409`).
    - Department-Chain, Workflow-Chain & Watcher IDOR matrix: same-dept peer `employee` (`404`), subordinate probing own `manager` (`404`), `manager` probing own `department_head` (`404`), `Product` `department_head` probing `Sales` request (`404`), `Finance` probing unshared `Sales` Leave (`404`), Watcher probing `draft` (`404`), Watcher attempting `approve`/`return`/`reject` (`403`), removed Watcher probing post-removal (`404`).
  - **Journey Engine Landings (`U4`)**: Register real service journeys **`P1`–`P7` and `P10`** (`Submitted`, `First approval done`, `Fully approved`, `Rejected`, `Returned`, `Returned & resubmitted`, `Withdrawn`, `Amount rule`) in `internal/testdata` using real `workflow.Service` + `testdata_records` ledger stamping.

### U5 — Main Screens: Pending-Approvals Dashboard, My/Department Requests & Timeline
- **Branch**: `unit/5-core-screens`
- **Governing skills**: `design-system`, `ui-ux-pro-max`, `ui-styling`, `design`, `go-vue-spa-integration`.
- **Deliverables**:
  - **Pending-Approvals Dashboard** (`/`): *"Waiting for you"*, oldest-waiting first, live elapsed wait times, department badges, inline/detail approve, return, and proper-comment reject flows.
  - **My Requests**, **Shared with Me / CC （参考共有）**, upward manager/head **Department Requests**, and **Request Compose/Edit/Resubmit** form (with live resolved-chain preview and Watchers/CC selector).
  - **Request Detail & Multi-Cycle Step Timeline** + Watchers panel + scoped discussion comments.
  - **Print View of Decided Requests (`/requests/:id/print`)**: formal Japanese 稟議書 sheet (`approved` / `rejected`) with `@media print` A4 layout, 決裁欄 approval stamp grid (including proxy attribution), structured fields, and full decision/rejection comments.
  - Create/update `docs/{en,jp}/screens/user/` for Pending Dashboard, My/Watched/Department Requests, Request Form, Request Detail Timeline, and Decided Print View.
  - **TDD & Edge-Case Unit Tests (`Red → Green → Refactor`)**:
    - Vitest component & composable unit tests: Pending Dashboard `activated_at ASC` ordering & elapsed waiting-time formatter edge cases (`< 1m`, `59m`, `23h`, `72h` stale threshold crossover in JA/EN), live chain-preview updates on Yen input edits, rejection modal disabling submit until trimmed rune count `>= 10`, and Decided Print View (`/requests/:id/print`) guarding against undecided statuses (`409`).
  - **Playwright E2E Growth (`U5`)**: Core persona browser E2E flows against `ringi-qa` consuming per-worker generated batches (`P1`–`P7`, `P10`): Pending-Approvals Dashboard oldest-first queue, approve / return & resubmit / proper-comment reject / applicant withdraw, My/Watched/Department Requests, and Decided Print View.

### U6 — Delegation （代理承認）, Persistent Navbar Notification Bar & Stale-Step Reminder Job
- **Branch**: `unit/6-delegation-notifications-reminders`
- **Governing skills**: `go-concurrency`, `go-context`, `go-http-production`, `go-testing`, `ui-styling`.
- **Deliverables**:
  - `delegations` and `notifications` migrations + `sqlc` queries.
  - Active delegation routing, proxy authorisation, `on_behalf_of` attribution, and Delegation settings UI.
  - **Persistent Top-Navbar Notification Bar / Drawer** with live unread count and entries for **each and every workflow update** (`step_assigned`, `request_resubmitted`, `step_progressed`, `request_approved`, `request_returned`, `request_rejected`, `comment_added`, `watcher_added`, `delegation_updated`, `stale_reminder`).
  - Scheduled stale-step reminder worker (`default 72h`, clean `ctx.Done()` shutdown, deterministic tests).
  - Update `docs/{en,jp}/architecture/` (reminder scheduler & delegation flow), `docs/{en,jp}/database/schema.md` (`delegations`, `notifications`), and `docs/{en,jp}/screens/user/` (Delegations & Navbar Notification Bar).
  - **Unit 6 API Endpoints (`api/openapi.yaml` + Swagger UI)**:
    - Delegations: `GET`/`POST` `/api/v1/delegations`, `PUT`/`DELETE` `/api/v1/delegations/{delegationId}`.
    - Navbar Notification Bar: `GET /api/v1/notifications`, `GET /api/v1/notifications/unread-count`, `PUT /api/v1/notifications/{notificationId}/read`, `PUT /api/v1/notifications/read-all`.
  - **TDD & Edge-Case Unit Tests (`Red → Green → Refactor`)**:
    - Delegation window boundaries: `now == starts_at` (inclusive active), `now == ends_at` (exclusive expired), `ends_at <= starts_at` (`422`), `delegate_id == principal_id` (`422`), delegate attempting to proxy-approve a request where *the delegate themselves* is `applicant_id` (`403`), expired/revoked delegate immediately losing read visibility (`404`) on untouched principal requests.
    - Stale-step reminder worker: `71h59m59s` (untouched) vs `72h00m00s` (flagged), idempotency on repeated ticks (`reminded_at != nil` skipped), clean goroutine shutdown on `ctx` cancellation verified deterministically with `testing/synctest` (zero `time.Sleep`).
    - Navbar Notification Bar: every lifecycle/comment/watcher/delegation/reminder transition increments unread count accurately; cross-user `PUT /notifications/{otherUserNotifId}/read` returns `404`.
  - **Journey Engine & Playwright E2E Growth (`U6`)**: Register journeys **`P8` (`Delegated step`)** and **`P9` (`Stale step` via backdated `Clock`)**; add parallel Playwright specs for proxy approval (`on_behalf_of`), stale reminder alerts, and live Navbar Notification Bar updates.

### U7 — Append-Only Audit Coverage, Auditor Explorer & Actionable System Manager Operational Dashboard
- **Branch**: `unit/7-audit-and-ops-dashboard`
- **Governing skills**: `go-migrations-goose`, `go-sqlc-workflow`, `go-security`, `ui-ux-pro-max`, `ui-styling`.
- **Deliverables**:
  - Full audit-coverage review across all auth/2FA, workflow, comment, delegation, reminder, and RBAC/admin events + PostgreSQL append-only trigger verification.
  - Filterable **Audit Explorer** (`department`, `request`, `actor`, `period`, event type) + **Audit CSV Export (`GET /api/v1/admin/audit/export.csv`)** (UTF-8 BOM, CSV formula-injection sanitised, self-audited `audit.exported_csv`) for `auditor` (read-only) and `admin`.
  - **Actionable System Manager Operational Dashboard (`/admin`)**: live Stalled & Blocked Workflows triage across departments (with inline Emergency Delegation & manual Reminder Sweep triggers), Organisation & Chain Readiness diagnostics (missing department heads/managers, broken chains, roleless users with 1-click fixes), Departmental Flow matrix (`Product`, `Sales`, `Customer Service`, `Finance`), 2FA/Passkey & session controls, and live governance activity stream.
  - **Embedded Admin Design Docs Viewer (`/admin/docs`)**: embeds `docs/en/` and `docs/jp/` via `//go:embed` so the System Admin can browse the live Architectural Diagrams (local + production), Database Schema Diagrams, and User + Admin Screen Design Documents directly inside the Admin Panel in Japanese or English.
  - Update `docs/{en,jp}/database/schema.md` (append-only trigger & indexes) and `docs/{en,jp}/screens/admin/` (Operational Dashboard, Audit Explorer, and Design Docs Viewer).
  - **Unit 7 API Endpoints (`api/openapi.yaml` + Swagger UI)**:
    - Append-Only Audit (`GET`-only by design): `GET /api/v1/admin/audit-events`, `GET /api/v1/admin/audit-events/{eventId}`, `GET /api/v1/admin/audit-events/export.csv`.
    - System Manager Operational Commands: `GET /api/v1/admin/dashboard`, `POST /api/v1/admin/delegations`, `DELETE /api/v1/admin/delegations/{delegationId}`, `POST /api/v1/admin/jobs/stale-reminders/run`.
    - Embedded Bilingual Design Docs (`GET`-only): `GET /api/v1/admin/docs`, `GET /api/v1/admin/docs/{lang}/{category}/{slug}`.
  - **TDD & Edge-Case Unit Tests (`Red → Green → Refactor`)**:
    - Append-only audit & CSV export edge cases: DB trigger rejecting `UPDATE`/`DELETE` on `audit_events`; CSV formula-injection neutralisation on leading `=`, `+`, `-`, `@`, `\t`, `\r` (`FuzzSanitizeCSVCell`), embedded quotes/commas/CRLF escaping, UTF-8 BOM header verification, and `auditor` read-only enforcement (`403` on any write endpoint).
    - System Manager Operational Dashboard diagnostics: detecting departments with 0 active heads/managers, chains referencing deactivated users, and roleless users; `/admin/docs` rejecting path traversal (`..`, `%2e%2e`, unsupported `lang`) with `400`/`404`.
  - **Admin Dev-Tools UI & Playwright E2E Growth (`U7`)**: Add the `TESTDATA_ENABLED`-gated System Dev Tools panel inside `/admin` (hidden when flag off; triggers async batch generation & cleanup when on), plus Playwright E2E specs for Operational Dashboard triage, Audit Explorer, and `/admin/docs` (note: Audit CSV Export `US-22` is verified in `make test-endpoint`, not Playwright file downloads, per `ADR-019`).

### U8 — Design System & JA/EN i18n Polish Pass
- **Branch**: `unit/8-design-and-i18n-polish`
- **Governing skills**: `design-system`, `ui-ux-pro-max`, `design`, `brand`, `ui-styling`.
- **Deliverables**:
  - Full CSS token audit, non-colour-only status audit, WCAG AA contrast & keyboard navigation review, responsive layout verification.
  - Complete Japanese (`ja`) and English (`en`) translation coverage, empty / loading / error states on every view, and idiomatic waiting-time displays.
  - **TDD & Edge-Case Unit Tests**: Automated `ja.json` ↔ `en.json` key-set & interpolation-placeholder parity test (zero missing or orphan keys) + Vitest accessibility/non-colour-only status badge assertions.

### U9 — Hardening, `testcontainers` Integration Tests & Multi-Department Demo Seed E2E
- **Branch**: `unit/9-hardening-and-demo-seed`
- **Governing skills**: `go-security`, `go-postgres-testing`, `go-observability`, `go-quality-gates`.
- **Deliverables**:
  - Exhaustive security pass: 2FA pre-auth isolation, CSRF, RBAC permission matrix, **cross-department / peer / subordinate IDOR matrix (`Product` vs `Sales` vs `Customer Service`)**, body caps, `govulncheck`.
  - `testcontainers-go` PostgreSQL integration suite covering migrations, append-only audit trigger, amount rule, direct-resume return (`Q1=B`), proper rejection comments, delegation, and reminders.
  - Explicit `seed-demo` preset over `ringi app:generate-test-data` (`ADR-020` — single journey engine, zero separate static seeder, guarded out of production startup) loading Product (2 Department Heads), Sales, Customer Service, Finance & Admin, and Internal Audit + full completion of the `P1`–`P10` pattern matrix across request types and full parallel Playwright E2E CI gate (`make test-all`).
  - **TDD & Edge-Case Integration/Fuzz Suite**: `testcontainers-go` DB-per-test parallel integration tests (`go test -race`), concurrent step-action race tests (`SELECT ... FOR UPDATE`), `seed-demo` refusal test when `APP_ENV=production`, and Go fuzz targets (`FuzzSanitizeCSVCell`, `FuzzValidateSubstantiveComment`).

### U10 — Product Documentation & Close-Out
- **Branch**: `unit/10-docs-and-closeout`
- **Governing skills**: `brand`, `design`, `go-quality-gates`.
- **Deliverables**:
  - Evolve planning README into product `README.md` + `README.ja.md` (overview, problem, screenshots, architecture, explicit attribution of which `go-agent-skills` shaped each part, local quickstart, author section).
  - `CHANGELOG.md`, full `docs/en/` ↔ `docs/jp/` accuracy audit against final migrations/routes/screens, and final `aidlc-docs/` close-out audit.
