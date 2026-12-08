# Architectural Decisions (Inception) — Ringi

These decisions combine the fixed product stack (Prompt Section 2–4), the author's Gate 0 question answers ([inception-questions.md](inception-questions.md): `Q1=B`, `Q2=B`, `Q3=A`, `Q4=B`), the author's live inception refinements (multi-department classification & department-chain IDOR, mandatory 2FA with Mailpit Email OTP + Passkeys, managed RBAC, proper rejection comments, persistent navbar notification bar, and actionable System Manager Operational Dashboard), and [`spiderb59/go-agent-skills`](https://github.com/spiderb59/go-agent-skills) (`D1`–`D10`).

---

## ADR-001: Echo v5 + Single-Binary Embedded Vue 3 SPA (`:8080` / Postgres `:5434` / Mailpit `:8025` / Swagger UI `:8081`)
- **Status**: Accepted (`Q4=B`)
- **Decision**: Serve `/api/v1/*` and the compiled Vue 3 + Vite SPA from one static Go binary using `github.com/labstack/echo/v5` (`*echo.Context`, `StartConfig` + explicit 4 `http.Server` timeouts) and `//go:embed`. Unknown `/api/*` paths return JSON `404`; non-API paths fall back to `index.html`. Local `compose.yaml` binds App `:8080`, PostgreSQL `:5434`, Mailpit `:8025` (UI) / `:1025` (SMTP), and Swagger UI `:8081`.
- **Rationale**: Same-origin deployment avoids cross-origin cookie headaches (`go-vue-spa-integration`), and host port `:5434` avoids clashing with other local Postgres stacks.

## ADR-002: `pgx/v5` + `sqlc` + Embedded `goose` Migrations (Zero ORM)
- **Status**: Accepted (`D2`, `D3`)
- **Decision**: Author sequential SQL migrations in `migrations/` (`00001_*.sql`) with `-- +goose Up/Down`, embed via `//go:embed`, point `sqlc.yaml` v2 directly at `migrations/` (`sql_package: "pgx/v5"`), and run a CI `sqlc` drift check.
- **Rationale**: Eliminates ORM N+1 pitfalls and schema-to-code drift.

## ADR-003: Mandatory Two-Factor Login (Email OTP via Mailpit + WebAuthn Passkeys) & `httpOnly` Cookie Sessions
- **Status**: Accepted
- **Decision**: Primary `argon2id` password verification produces only a short-lived `2fa_pending` challenge (`auth_challenges`) with zero protected API access. Full `httpOnly`, `SameSite=Lax` sessions + CSRF tokens are issued only after verifying either an **Email OTP** (sent via SMTP to **Mailpit** in local dev; workflow notifications remain strictly in-app) or a **Passkey (WebAuthn / FIDO2)** registered by the user/admin from their own Account Security page.
- **Rationale**: Protects high-authority approval and admin accounts against password phishing while keeping local testing 100% self-contained via Mailpit and hardware/platform Passkeys.

## ADR-004: Multi-Department User Classification, Managed RBAC & Department-Chain IDOR Isolation
- **Status**: Accepted
- **Decision**:
  1. Classify every user by `department_id` (supporting multiple departments such as `Product`, `Sales`, `Customer Service`, `Finance & Admin`, `Internal Audit`) and `department_tier` (`employee` < `manager` < `department_head`, supporting multiple managers and **multiple Department Heads** both across and within departments, with optional same-department `reports_to_id`).
  2. Manage functional permissions via database-backed **RBAC** (`roles`, `permissions`, `role_permissions`, `user_roles`).
  3. Enforce **Department-Chain + Workflow-Chain + Watcher IDOR** rules on every by-ID query and mutation: unsubmitted `draft`s belong exclusively to `applicant_id`; submitted requests are readable only by `applicant_id`, upward managers/department heads strictly higher in `request.department_id`, instantiated `step_instance` assignees/actors, explicit **Watchers / CC (`request_watchers`)** (read-only), active window delegates for the active step, or RBAC `requests:read_all_submitted` (`auditor`). All denied by-ID probes return `404 Not Found`.
- **Rationale**: Prevents horizontal peer snooping, downward subordinate-to-superior snooping, and cross-department `department_head` / `manager` snooping across Product, Sales, and Customer Service.

## ADR-005: Data-Driven Amount Rule (`min_amount_yen`), Built-In Org Roles (`Q3=A`) & Strict Self-Approval Ban (`Q2=B`)
- **Status**: Accepted (`Q2=B`, `Q3=A`)
- **Decision**: Store conditional thresholds in `workflow_steps.min_amount_yen` (`NULL` = always; e.g., `100000` = included iff `amount_yen >= 100000`) with step targets `user` or `role IN ('applicant_section_chief', 'applicant_department_head', 'finance_approver')`. If any resolved step evaluates to `request.applicant_id`, fail validation (`422`) rather than silently skipping steps.
- **Rationale**: Keeps authority thresholds pure data (`zero hardcoded 100000 in handlers`) and guarantees explicit upper-manager accountability when managers submit their own requests.

## ADR-006: Substantive Rejection/Return Comments & Direct-Step Resubmission (`Q1=B`)
- **Status**: Accepted (`Q1=B`)
- **Decision**:
  1. Both **Reject （却下）** (`terminal`) and **Return （差し戻し）** (`editable`) enforce a proper substantive comment (`char_length(btrim(comment)) >= 10` in UI, domain service, and PostgreSQL `CHECK` constraint).
  2. When a `returned` request is edited and resubmitted, increment `current_cycle` (preserving Cycle 1 history in the timeline) and **resume directly at the step that returned it** (`returned_from_position`), marking unchanged upstream steps `carried_forward` — unless an edited `amount_yen` changed the resolved chain structure (e.g., inserting a `>= ¥100,000` threshold step), in which case routing starts from the first newly inserted/unapproved step.
- **Rationale**: Eliminates meaningless one-word rejections (`"NG"`) and avoids forcing earlier approvers to re-click unchanged low-level steps when a downstream reviewer requested a targeted fix.

## ADR-007: Dynamic Delegation Lookup & Emergency Admin Coverage
- **Status**: Accepted
- **Decision**: Evaluate active delegations (`revoked_at IS NULL AND starts_at <= now() < ends_at`) dynamically at Pending Dashboard query time and step-action authorisation time, stamping `acted_by_id`, `on_behalf_of_id`, and `delegation_id` on action. Allow both self-service approver delegation (`delegations:manage_own`) and audited emergency delegation from the System Manager Operational Dashboard (`delegations:manage_any`).
- **Rationale**: Handles sudden sick leave cleanly without mutating historical `assignee_id` ownership, and automatically revokes proxy read access to untouched requests once the window ends.

## ADR-008: Persistent Navbar Notification Bar (Every Update) & Actionable System Manager Operational Dashboard
- **Status**: Accepted
- **Decision**:
  1. Emit transactional `notifications` rows for **every** workflow update (`step_assigned`, `request_resubmitted`, `step_progressed`, `request_approved`, `request_returned`, `request_rejected`, `comment_added`, `delegation_updated`, `stale_reminder`), surfaced in a persistent top-navbar Notification Bar with live unread count.
  2. Build `/admin` as an **operational command dashboard** (stalled/blocked triage with inline emergency delegation & reminder triggers, org/chain readiness health checks with 1-click fixes, departmental flow matrix, 2FA/Passkey/session controls, and live governance event stream) rather than passive KPI charts.
- **Rationale**: Keeps applicants and approvers informed of every intermediate and final update while giving the System Manager real operational levers to unblock the company.

## ADR-009: Dual-Enforced Append-Only `audit_events` & Token-Driven JA/EN Design System
- **Status**: Accepted
- **Decision**: Enforce `audit_events` immutability via transactional writes + zero `sqlc` update/delete queries + PostgreSQL `BEFORE UPDATE OR DELETE` exception trigger; implement Section 2's visual language (`paper`, `ink`, `pine`, `moss`, `vermillion`, `sand`; `Fraunces`, `Plus Jakarta Sans`, `IBM Plex Mono`) as a 3-tier CSS token system (`ja` default, `en` secondary, status never conveyed by colour alone).
- **Rationale**: Guarantees provable post-hoc compliance and authentic Japanese corporate UX craftsmanship.

## ADR-010: Watchers / CC （参考共有）, Decided 稟議書 Print View & Audit CSV Export
- **Status**: Accepted
- **Decision**:
  1. **Watchers / CC (`request_watchers`)**: Allow applicants and authorised chain managers/approvers on a request to copy colleagues in read-only mode. Watchers gain visibility and `watcher_added` / outcome notifications only once `status <> 'draft'`, hold zero step-decision privileges, appear in a **"Shared with Me （参考共有）"** tab, and are audited on add/remove.
  2. **Print View of Decided Requests (`/requests/:id/print`)**: Provide a dedicated Vue view + `@media print` A4 stylesheet for `approved` and `rejected` requests (formal 稟議書 header, 決裁欄 approval stamp grid with proxy attribution, structured fields, and full decision/rejection comments, zero UI chrome).
  3. **Audit CSV Export (`GET /api/v1/admin/audit-events/export.csv`)**: Stream RFC 4180 CSV honoring all Audit Explorer filters, emit UTF-8 BOM for Japanese Excel compatibility, neutralise leading formula characters (`=`, `+`, `-`, `@`, `\t`, `\r`) per `go-security`, guard via RBAC `audit:read`, and self-audit every export (`audit.exported_csv`).
- **Rationale**: Completes daily Japanese corporate collaboration (参考共有), paper/PDF binder filing of decided 稟議書 sheets, and auditor workpaper handoff with minimal, cohesive surface area.

## ADR-011: Contract-First Per-Unit REST API Design (`api/openapi.yaml`) & Docker-Hosted Swagger UI
- **Status**: Accepted
- **Decision**: Design every resource and workflow capability with its own dedicated RESTful endpoint across `GET`, `POST`, `PUT`, and `DELETE` ([api-design.md](api-design.md) — with `audit_events` strictly `GET`-only), expand `api/openapi.yaml` (OpenAPI 3.1) unit by unit (`U1`–`U7`), host **`swaggerapi/swagger-ui` in Docker (`:8081`)** mounting `api/openapi.yaml` live with cookie/CSRF auth enabled, and enforce `openapi-typescript` client schema drift checks in CI.
- **Rationale**: Makes every unit's API independently reviewable, interactively testable in Swagger UI during review, and compile-time synchronized between Echo v5 handlers and Vue 3 TypeScript views.

## ADR-012: Bilingual Living Design & Diagram Docs (`docs/en/`, `docs/jp/`) Embedded in Admin Panel
- **Status**: Accepted
- **Decision**: Maintain three mandatory bilingual design & diagram sets in lockstep under `docs/en/` and `docs/jp/` across every unit: **(1) Architectural Diagrams** (`local` Docker topology + `production` deployment topology, diagrams, and end-to-end flows), **(2) Database Schema** (`erDiagram` + table/trigger specs updated on **every** `goose` migration), and **(3) Screen Design Documents** for **both User side and Admin side**. Embed `docs/en/` and `docs/jp/` into the Go binary via `//go:embed`, expose them read-only under `/admin/docs` (`GET /api/v1/admin/docs/...`, guarded by `admin:docs`), and enforce `docs/en` ↔ `docs/jp` file parity in CI.
- **Rationale**: Keeps architectural, schema, and UX documentation synchronized with the running binary rather than rotting in external wikis, and lets the System Admin inspect live EN/JP system diagrams directly inside the Admin Panel.

## ADR-013: Strict Test-Driven Development (`Red → Green → Refactor`) & Edge-Case Unit Testing
- **Status**: Accepted (`D7`, `go-testing`, `go-interfaces-and-design`)
- **Decision**: Enforce **TDD** across every construction unit (`U1`–`U9`): write failing tests first (`Red`), implement the minimal code to pass (`Green`), and refactor (`Refactor`). Decouple domain packages (`internal/auth`, `internal/org`, `internal/catalog`, `internal/workflow`, `internal/notify`, `internal/opsdash`, `internal/audit`) via small consumer-side interfaces (`1`–`2` methods) so pure table-driven `t.Run` unit tests (`google/go-cmp`) exercise **all boundary conditions and adversarial edge cases** (`¥99,999` vs `¥100,000`, `< 10` rune rejection comments, `Q1=B` amount-changed resubmissions, `Q2=B` self-resolution, cross-department/peer/subordinate IDOR, OTP expiry/lockout, delegation window boundaries, CSV formula injection, `testing/synctest` scheduler shutdown) in milliseconds before wiring HTTP handlers or `testcontainers-go` PostgreSQL tests, paired with **Vitest** unit tests in `web/src/`.
- **Rationale**: Catches subtle authorization, currency-threshold, and state-machine regressions by design rather than treating tests as an after-the-fact coverage chore.

## ADR-014: Applicant Withdrawal （取り下げ） as a Terminal Lifecycle Exit
- **Status**: Accepted
- **Decision**: Support **applicant withdrawal (`withdrawn`)** as a terminal exit reachable only from `in_review` (submitted) and only by `request.applicant_id`, requiring a substantive written reason (`>= 10` trimmed characters). On withdrawal, the active `step_instance` is marked `withdrawn`, queued steps are `cancelled`, `requests.status` becomes `withdrawn` (no edit or resubmit), `request_withdrawn` is sent to the active approver and watchers, and `request.withdrawn` is audited.
- **Rejected Alternative**: *"Let approvers reject to cancel"* — rejected because forcing an approver to record `rejected` for an applicant-initiated cancellation (e.g., wrong item, cancelled trip, post-submission typo) falsifies the audit record.
- **Rationale**: Keeps `returned` (差し戻し — resumes), `rejected` (却下 — approver merits judgement, terminal), and `withdrawn` (取り下げ — applicant cancellation, terminal) cleanly separated in both UX and audit history.

---

## Finalized QA Foundation Decisions (`2026-12-08`)

### ADR-015 (QA Q1-A): Dedicated Test-Data Ledger & FK-Free `audit_events` Snapshots
- **Status**: Accepted (Final)
- **Decision**: Batch tracking lives in a dedicated ledger (`testdata_batches` + `testdata_records (batch_id, pattern, entity_type, entity_id)`). Domain tables carry **zero** test columns. `audit_events` uses FK-free UUID snapshot columns for actor/entity/request/department references so batch cleanup deletes exact domain rows via the ledger without tripping the append-only trigger; generated data's audit rows remain permanently as history.
- **Rejected Alternative**: Nullable `testdata_batch_id` and `testdata_pattern` columns on business tables (rejected: pollutes production domain tables with row flags).

### ADR-016 (QA Q2-A): Same-Origin Vite Proxy Switching (`fe-qa` / `fe-dev`) & Backend-Truth QA Banner
- **Status**: Accepted (Final)
- **Decision**: The SPA always calls relative same-origin `/api/v1/...` paths (`no cross-origin fetch credentials`). `make fe-qa` / `make fe-dev` switches only the Vite dev proxy target (`:8090` vs `:8080`). `GET /api/v1/meta` returns `environment` (`"qa" | "development" | "production"`) from server config, driving the persistent vermillion **`QA ENVIRONMENT`** banner and `"(QA)"` document title suffix whenever connected to a QA backend.
- **Rejected Alternative**: Cross-origin `VITE_API_BASE_URL` fetches with CORS credentials (rejected: fights same-origin `httpOnly` `SameSite=Lax` cookie architecture in `go-vue-spa-integration`).

### ADR-017 (QA Q3-A): Gated Async Generation Worker, Injected `Clock` & CLI Wait-by-Default
- **Status**: Accepted (Final)
- **Decision**: The `testdata.generate` background worker boots **only** when `TESTDATA_ENABLED=on`. Time comes from an injected `Clock` (`func() time.Time`) inside domain services — zero timestamp-spoofing HTTP headers anywhere in the API. `POST /api/v1/admin/dev-tools/testdata/generate` returns `202 Accepted` + `job_id` immediately; CLI `ringi app:generate-test-data` enqueues the same DB job and **waits** for completion by default (`--async` opts out), and interrupting the CLI stops watching without cancelling the background job.
- **Rejected Alternative**: CLI exiting immediately after printing `job_id` without waiting by default (rejected: creates race conditions in `make qa-seed && make test-e2e`).

### ADR-018 (QA Q4-A): Versioned `/api/v1/admin/dev-tools/testdata/*` & Lean `ringi-qa` Stack (Shared Dev Swagger UI)
- **Status**: Accepted (Final)
- **Decision**: Mount dev-tools routes under `/api/v1/admin/dev-tools/testdata/*` (answering `404` whenever `TESTDATA_ENABLED` is off). Run QA as compose project `ringi-qa` (`compose.qa.yaml` + `.env.qa`): `app :8090`, `postgres :5435` (volume `ringi_qa`), and `mailpit` UI `:8026` + SMTP `:1026`, with **no Swagger container in the QA stack** — one Swagger UI (dev `:8081`) serves both environments, and each app serves its embedded spec at `GET /api/openapi.yaml`.
- **Rejected Alternative**: Unversioned `/api/admin/...` routes and a duplicate Swagger UI container on `:8082` in the QA stack (rejected: breaks `/api/v1` consistency and duplicates a stateless spec viewer).

### ADR-019 (QA Q5-A): Audit CSV Export (`US-22`) Retained in v1 API, Excluded Only from Playwright Downloads
- **Status**: Accepted (Final)
- **Decision**: Keep the streaming Audit CSV Export endpoint (`GET /api/v1/admin/audit-events/export.csv`, `US-22`) in v1 and verify it in Go endpoint tests (`make test-endpoint`), while Playwright E2E does not assert browser file downloads.
- **Rejected Alternative**: Deferring Audit CSV Export to v2 across the entire product (rejected: loses a core compliance endpoint that requires no browser file-handling machinery to test in Go).

### ADR-020 (QA Q6-A): Single Journey Engine (`app:generate-test-data`) Shared by QA & Dev Demo Preset
- **Status**: Accepted (Final)
- **Decision**: Maintain **one** journey-based generation engine (`ringi app:generate-test-data`). The local demo seed (`US-23`, `make seed-demo`) is a thin preset over the exact same journey engine; no separate static SQL or row-factory seeder may be written.
- **Rejected Alternative**: Writing a separate static `seed-demo` implementation alongside `app:generate-test-data` (rejected: duplicates maintenance and bypasses real validation/audit paths).

