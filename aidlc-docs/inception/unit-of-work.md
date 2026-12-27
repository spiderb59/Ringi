# Units of Work & Installment Feeding Plan — Ringi

## Process Discipline (Hard Rules)

1. **Never commit to `main`**: Bootstrap (`LICENSE`, `.gitignore`, planning `README.md` / `README.ja.md`) was the sole direct-to-`main` work.
2. **Pull `main` before branching**: At the start of every unit, fetch and pull the author-merged `main` (`git checkout main && git pull origin main && git checkout -b unit/<N>-<slug>`).
3. **One branch and one Pull Request per unit (`U0`–`U10`, plus post-`U4` docs pack `U4B`)**: Never merge any PR — the author reviews and merges every PR himself.
4. **Hard Stop after `U0`**: No scaffolding or application code begins until the author reviews, edits (if needed), approves, and merges the `U0` Inception PR.
5. **Fixed Installment Commit Order & Lint Gate Inside Every Unit**:
   - **Step 0 — Governing Skills Installment (`chore(skills)`)**: Before writing any code in a unit, audit `.agents/skills/` against that unit's governing skills list. Vendor **only** missing governing skills unchanged from [`spiderb59/go-agent-skills`](https://github.com/spiderb59/go-agent-skills) or `spiderb59/kafal-kids` (`develop`, `.agents/skills/` — never `banner-design` or `slides`) in a dedicated `chore(skills): vendor governing skills for unit <N>` commit (+ `aidlc-docs/audit.md`). If every governing skill for that unit is already present, make **no** manufactured commit and record that fact in the unit's audit entry.
   - **Step 1..K — Single-Concern Chunks (`U<N>-C1`, `U<N>-C2`, ...)**: Work chunks strictly in order, **one concern and one commit per chunk**. Never bundle `schema + backend + frontend + tests` into one commit.
   - **Mandatory Post-Commit Lint Gate**: Run `make lint` immediately after **every** installment commit and record the pass before starting the next chunk. Any lint failure stops the sequence and is fixed in its own `fix(lint): ...` commit — never bundled into the next chunk, never skipped, and never silenced by weakening a linter rule.
6. **Contract-First API & Docker Swagger UI Per Unit ([api-design.md](api-design.md))**:
   - `compose.yaml` hosts **`swagger-ui` (`:8081`)** mounting `api/openapi.yaml` live alongside `app` (`:8080`), `postgres` (`:5434`), and `mailpit` (`:8025`); `ringi-qa` runs isolated on `:8090` / `:5435` / `:8026` sharing `:8081` Swagger UI while each binary serves `/api/openapi.yaml`.
   - Every capability has its own dedicated REST endpoint (`GET`, `POST`, `PUT`, `DELETE` — no overloaded catch-all endpoints; `audit_events` and `docs` strictly `GET`-only).
   - Every API unit updates `api/openapi.yaml` in its own contract chunk, regenerates `web/src/api/schema.d.ts` (`openapi-typescript`), and passes the CI OpenAPI/TypeScript drift check.
7. **Always Create or Update Bilingual Living Design & Diagram Docs (`docs/en/` & `docs/jp/`)**:
   - Across **every unit (`U1`–`U10`)**, maintain Architectural Diagrams (local + production), Database Schema Diagrams (on every `goose` migration), Operations Runbooks, and User + Admin Screen Design Docs in **both English (`docs/en/`) and Japanese (`docs/jp/`)** in strict file parity.
   - Immediately after `U4` merges to `main`, open a dedicated **Bilingual Docs Folder Consolidation PR (`U4B`, `unit/4b-bilingual-docs-pack`)** reviewing and freezing the complete `docs/en/` & `docs/jp/` architecture, ER schema, and screen design pack before `U5` screen construction starts.
   - `docs/en/` and `docs/jp/` are embedded into the Go binary via `//go:embed` in `U7` and served read-only inside `/admin/docs`.
8. **Strict Test-Driven Development (TDD: `Red → Green → Refactor`) & Edge-Case Unit Tests (`go-testing`)**:
   - Write failing test cases first (`Red`), pass with minimal production logic (`Green`), and clean up (`Refactor`).
   - Every domain package and frontend logic module includes table-driven subtests (`t.Run` + `google/go-cmp`, `testing/synctest`, `testing.F`, Vitest) covering currency boundaries, negative authorisation/IDOR probes, invalid state transitions, concurrency races, and malformed inputs.
9. **Mandatory Server-Side Pagination, Search & Whitelisted Sorting (All Growing List Endpoints & Pages)**:
   - Every list endpoint whose rows can grow (users, departments, roles, and every future list — requests, audit, delegations, jobs, etc.) MUST paginate server-side from day one: `limit` / `offset` query params (default `limit` `20`, max `100`, default `offset` `0`), response carries required `total`, `limit`, `offset`, deterministic ordering with tiebreaker, and SQL `LIMIT`/`OFFSET` + `COUNT(*)` (never fetch-all-then-slice, never client-side pagination of an unbounded response).
   - Search (`search`, trimmed, max `100` chars, case-insensitive substring `ILIKE`, `%`/`_` escaped as literals) and filters compose with pagination and reset to page 1; sort columns are whitelisted server-side (invalid value → `422` with field name).
   - Only fixed-size catalogs are exempt (e.g., permission catalog, tier labels) and the exemption MUST be stated in the endpoint summary. A new list endpoint without pagination fails review.

---

## Dependency Graph & Phased QA Landings

```mermaid
flowchart TD
    U0["U0: Inception Pack (MERGED PR #1)"] --> U1["U1 + U1-QA: Walking Skeleton & QA Foundation (OPEN PR #2)"]
    U1 --> U2["U2: Auth, Mandatory 2FA, Multi-Dept Users & RBAC (+ Login & Mailpit OTP E2E)"]
    U2 --> U3["U3: Request Types & Data-Driven Chains (Amount Rule + Q2/Q3)"]
    U3 --> U4["U4: Lifecycle Core, Withdraw & Dept-Chain IDOR (+ Journeys P1-P7 & P10)"]
    U4 --> U4B["U4B: Bilingual Docs Folder Pack PR (docs/en & docs/jp Milestone)"]
    U4B --> U5["U5: Pending Dashboard, My/Dept Requests, Timeline & Print (+ Core Persona E2E)"]
    U4B --> U6["U6: Delegation, Navbar Notification Bar & Reminders (+ Journeys P8-P9 + U6 E2E)"]
    U5 --> U7["U7: Append-Only Audit, CSV Export, Ops Dashboard & /admin/docs (+ U7 E2E)"]
    U6 --> U7
    U7 --> U8["U8: Design System Token Audit & JA/EN i18n Polish"]
    U8 --> U9["U9: Security/IDOR Hardening, Demo Seed Preset & Full E2E CI Gate"]
    U9 --> U10["U10: Product README (EN/JA), Screenshots, CHANGELOG & Close-Out"]
```

---

## Completed & Active Baseline (`U0`–`U1-QA`)

### U0 — Inception Pack *(Merged — PR #1)*
- **Branch**: `unit/0-inception` → merged to `main` (`6cec531`).
- **Delivered**: `personas.md`, `stories.md` (`US-01`–`US-25` + `US-13B` withdrawal 取り下げ), `requirements.md`, `api-design.md`, `components.md`, `decisions.md` (`ADR-001`–`ADR-014`), `inception-questions.md` (`Q1=B, Q2=B, Q3=A, Q4=B`), `unit-of-work.md`, `aidlc-state.md`, `audit.md`.

### U1 + U1-QA — Scaffold, Walking Skeleton & QA Foundation *(Open — PR #2)*
- **Branch**: `unit/1-scaffold` (single PR #2, awaiting author review).
- **Delivered**: Vendored all 20 Go skills + 5 frontend skills; Go 1.26 + Echo v5 + `pgx/v5` + `sqlc` + `goose` (`00001_init_system_meta.sql`, `00002_qa_foundation.sql` with FK-free append-only `audit_events`, `jobs`, `testdata_batches`, `testdata_records`); `Clock`-injected `internal/testgen` engine + gated worker + CLI `app:generate-test-data`; Vue 3 + `vue-i18n` + 3-layer CSS tokens + backend-driven vermillion `QA ENVIRONMENT` banner; isolated `ringi-qa` stack (`compose.qa.yaml`, `.env.example`, `.env.qa.example`, `make env-init`); `testcontainers-go` endpoint suite + Playwright QA smoke harness; bilingual `docs/{en,jp}/` foundation + operations runbooks; installment feeding plan + `make lint` pre-push gate.

---

## Installment Chunk Breakdown (`U2`–`U10`)

Every unit below executes **Step 0 (`chore(skills)`)** first if any listed governing skill is missing from `.agents/skills/`, followed by its numbered chunks in strict order with `make lint` verified after every commit.

---

### U2 — Mandatory 2FA (Mailpit OTP + Passkeys), Multi-Department Users & Managed RBAC
- **Branch & PR**: `unit/2-auth-2fa-users-rbac` → single PR into `main` (never merged by agent).
- **Governing skills**: `go-migrations-goose`, `go-sqlc-workflow`, `go-pgx-deep`, `go-security`, `go-error-handling`, `go-context`, `go-interfaces-and-design`, `go-echo`, `go-testing`, `go-postgres-testing`, `go-vue-spa-integration`, `design-system`, `ui-styling`, `ui-ux-pro-max`.

#### `U2-C1` — Org, User, RBAC & Auth Schema + `sqlc` Codegen
- **Concern**: Append-only migration and typed `sqlc` queries for `departments`, `users` (tiers + `reports_to_id`), `roles`, `permissions`, `role_permissions`, `user_roles`, `webauthn_credentials`, `auth_challenges`, and `sessions`.
- **Files**: `migrations/00003_auth_org_rbac.sql`, `internal/store/queries/{org,users,rbac,auth}.sql`, `internal/store/dbgen/*`.
- **Commit**: `feat(u2-schema): add departments, users, managed RBAC, 2FA challenges, and sessions schema`
- **DONE WHEN**: `make sqlc` produces zero git diff, `00003_auth_org_rbac.sql` applies cleanly up/down on Postgres 17, and `make lint` passes.

#### `U2-C2` — Unit 2 OpenAPI 3.1 Contract & TypeScript Schema Sync
- **Concern**: Add all Unit 2 auth, 2FA Email OTP, WebAuthn Passkey, department, user directory/admin, and managed RBAC endpoints/schemas to `api/openapi.yaml` and regenerate frontend types.
- **Files**: `api/openapi.yaml`, `web/src/api/schema.d.ts`.
- **Commit**: `feat(u2-api): define auth, mandatory 2FA, passkey, department, user, and RBAC OpenAPI contract`
- **DONE WHEN**: `make gen-api` leaves zero diff in `web/src/api/schema.d.ts`, Swagger UI parses `api/openapi.yaml` cleanly, and `make lint` passes.

#### `U2-C3` — Org Hierarchy & Managed RBAC Domain Service + Edge-Case Unit Tests
- **Concern**: Pure domain rules and TDD unit tests for multi-department hierarchy (`employee`, `manager`, multiple `department_head`s), same-department upward `reports_to_id` validation (`422`), permission lookup, and last-active-admin protection (`409`).
- **Files**: `internal/org/org.go`, `internal/org/rbac.go`, `internal/org/org_test.go`.
- **Commit**: `feat(u2-org): add multi-department hierarchy and managed RBAC domain rules with unit tests`
- **DONE WHEN**: `go test -short -race ./internal/org/...` passes all boundary and negative invariant subtests and `make lint` passes.

#### `U2-C4` — Password (`argon2id`), Email OTP (SMTP) & Session Domain + Unit Tests
- **Concern**: Two-stage `argon2id` password verification, `2fa_pending` pre-auth token isolation, 6-digit Email OTP generation/TTL/lockout/replay/resend-cooldown rules, SMTP Mailpit sender interface, and full session lifecycle unit tests.
- **Files**: `internal/auth/password.go`, `internal/auth/otp.go`, `internal/auth/session.go`, `internal/auth/mailer.go`, `internal/auth/auth_test.go`.
- **Commit**: `feat(u2-auth): implement argon2id, Email OTP 2FA, and pre-auth session isolation with unit tests`
- **DONE WHEN**: `go test -short -race ./internal/auth/...` passes exact 5-minute TTL, lockout, replay, and `2fa_pending` rejection subtests and `make lint` passes.

#### `U2-C5` — WebAuthn Passkey Domain Service + Edge-Case Unit Tests
- **Concern**: Self-service Passkey registration/assertion ceremony verification, RP origin binding, cloned/non-monotonic `sign_count` rejection, and cross-user Passkey IDOR (`404`) unit tests.
- **Files**: `internal/auth/passkey.go`, `internal/auth/passkey_test.go`, `go.mod`, `go.sum`.
- **Commit**: `feat(u2-passkey): add WebAuthn passkey ceremonies and sign-count/IDOR unit tests`
- **DONE WHEN**: `go test -short -race ./internal/auth/...` passes wrong-origin, cloned `sign_count`, and cross-user IDOR subtests and `make lint` passes.

#### `U2-C6` — PostgreSQL Auth/Org/RBAC Store Adapters & Ledger Cleaners
- **Concern**: `pgx/v5` + `sqlc` store implementations for `internal/auth` and `internal/org`, session revocation on user deactivation, `audit_events` emission, and `TestdataCoordinator` cleaners for generated users/departments/roles.
- **Files**: `internal/store/auth_store.go`, `internal/store/org_store.go`, `internal/store/testdata_store.go`.
- **Commit**: `feat(u2-store): wire PostgreSQL store adapters and audit logging for auth, org, and RBAC`
- **DONE WHEN**: `go build ./...` and `make test-unit` pass cleanly and `make lint` passes.

#### `U2-C7` — Echo v5 Auth, Cookie/CSRF, Org & RBAC HTTP Handlers
- **Concern**: Same-origin `httpOnly` + `SameSite=Lax` session cookie middleware, CSRF token middleware (`403` on missing/invalid mutating token), `Authenticator` wiring, and all Unit 2 Echo v5 route handlers.
- **Files**: `internal/httpapi/csrf.go`, `internal/httpapi/auth_handlers.go`, `internal/httpapi/org_rbac_handlers.go`, `internal/httpapi/server.go`, `internal/httpapi/auth_handlers_test.go`, `cmd/ringi/main.go`.
- **Commit**: `feat(u2-http): expose auth, 2FA, passkey, org, and RBAC handlers with cookie and CSRF middleware`
- **DONE WHEN**: `go test -short -race ./internal/httpapi/...` passes pre-auth isolation, CSRF `403`, and RBAC guard tests and `make lint` passes.

#### `U2-C8` — `testcontainers-go` Auth, 2FA, CSRF & RBAC Endpoint Suite
- **Concern**: Real PostgreSQL integration tests verifying every Unit 2 OpenAPI operation, deactivation session kill, last-admin `409`, Passkey IDOR `404`, and `audit_events` auth entries.
- **Files**: `internal/endpoint/*_postgres_test.go`.
- **Commit**: `test(u2-endpoint): add testcontainers PostgreSQL suite for auth, 2FA, org, and RBAC endpoints`
- **DONE WHEN**: `make test-endpoint` passes with `-race` against `postgres:17-alpine` and `make lint` passes.

#### `U2-C9` — Frontend Login, Mandatory 2FA, Account Passkey UI & Vitest
- **Concern**: Replace the `U1` disabled login placeholder with the real two-stage Login → Email OTP / Passkey 2FA flow, session store, CSRF header injection, and Account Security Passkey management screen + Vitest specs.
- **Files**: `web/src/api/client.ts`, `web/src/stores/auth.ts`, `web/src/views/{LoginView.vue,TwoFactorView.vue,AccountSecurityView.vue}`, `web/src/App.vue`, `web/src/i18n/{ja,en}.json`, `web/src/__tests__/auth-flow.spec.ts`.
- **Commit**: `feat(u2-web-auth): build two-stage login, 2FA verification, and self-service passkey views`
- **DONE WHEN**: `cd web && npm test && npm run build` passes with `0` token violations and `make lint` passes.

#### `U2-C10` — Frontend Admin Departments, Users & Managed RBAC Views + Vitest
- **Concern**: Admin UI screens for managing multi-department structures (including multiple Department Heads), user provisioning/2FA reset/session revoke, and custom/built-in RBAC role permissions + Vitest specs.
- **Files**: `web/src/views/admin/{DepartmentsView.vue,UsersView.vue,RolesView.vue}`, `web/src/i18n/{ja,en}.json`, `web/src/__tests__/admin-rbac.spec.ts`.
- **Commit**: `feat(u2-web-admin): add admin departments, multi-tier users, and managed RBAC screens`
- **DONE WHEN**: `cd web && npm test && npm run build` passes and `make lint` passes.

#### `U2-C11` — First Real Playwright QA E2E (Login + Mailpit OTP) & Bilingual Docs
- **Concern**: Parallel Playwright E2E spec authenticating against `ringi-qa` (`:8090`) and fetching real 6-digit OTPs from QA Mailpit (`:8026`) using per-worker `worker{n}@qa.local` mailboxes (zero session backdoors), plus bilingual `docs/{en,jp}/` & AIDLC tracking updates.
- **Files**: `web/e2e/auth-2fa.spec.ts`, `docs/{en,jp}/{architecture/system-architecture.md,database/schema.md,screens/user/README.md,screens/admin/README.md}`, `aidlc-docs/{aidlc-state.md,audit.md}`, `README.md`, `README.ja.md`.
- **Commit**: `test(u2-e2e-docs): add parallel login + Mailpit OTP Playwright E2E and bilingual U2 docs`
- **DONE WHEN**: `make test-e2e` passes in parallel workers against `ringi-qa`, `docs/en` ↔ `docs/jp` parity holds, and `make lint` passes.

---

### U2.1 — Admin UX Foundation (Same PR as `U2`, Before Merge)
- **Branch & PR**: continues on `unit/2-auth-2fa-users-rbac` (Draft PR #4 — merge of `U2` is blocked until `U2.1` completes).
- **Governing skills**: `vue-components`, `design-system`, `ui-ux-pro-max`, `ui-styling`, `go-echo`, `go-sqlc-workflow`, `go-postgres-testing`, `go-testing`.

#### `U2.1-C1` — Paginate, Search & Sort ALL Admin Lists (API + Store + Endpoint Tests)
- **Concern**: Add shared `limit`/`offset` pagination (`default 20`, `max 100`, required `total`/`limit`/`offset`), `search` (`ILIKE` with `%`/`_` escaped, max 100 chars), and whitelisted `sort` (`422` on invalid) to `GET /api/v1/admin/users`, `GET /api/v1/admin/departments`, and `GET /api/v1/admin/rbac/roles` using SQL `LIMIT`/`OFFSET` + `COUNT(*)`.
- **Files**: `api/openapi.yaml`, `web/src/api/schema.d.ts`, `web/src/api/client.ts`, `internal/httpapi/*`, `internal/org/*`, `internal/store/{queries/*,dbgen/*,store_*.go}`, `internal/endpoint/*_postgres_test.go`.
- **Commit**: `feat(api): paginate ALL admin lists (users, departments, roles)`
- **DONE WHEN**: `make lint` `0 issues`, `make test-endpoint` `-race` green (incl. `ja`/`en` search, literal `%`/`_`, pagination disjointness, `422` negatives), OpenAPI `45/45`.

#### `U2.1-C2` — Authenticated Sidebar Shell & Feedback Primitives
- **Concern**: Extract authenticated left sidebar shell (brand, Account section, permission-gated Administration section, compact footer status replacing per-page status card, mobile collapse `nav-toggle`, skip-to-content, route-change focus to heading, 404 page for unknown authenticated routes), plus `ToastRegion` + `useToast` and `ConfirmDialog` modal (focus trap, Esc/backdrop, return focus).
- **Files**: `web/src/App.vue`, `web/src/components/shell/*`, `web/src/components/feedback/*`, `web/src/composables/useToast.ts`, `web/src/views/NotFoundView.vue`, `web/src/router/index.ts`, `web/src/i18n/{ja,en}.json`, `web/src/__tests__/*`, `web/e2e/{smoke,unauthorized}.spec.ts`.
- **Commit**: `refactor(web-admin): admin shell with side navigation`
- **DONE WHEN**: `make lint` `0 issues`, Vitest green, `make test-e2e` green.

#### `U2.1-C3` — Users List Pagination + Dedicated Create/Edit Pages
- **Concern**: Convert `/admin/users` to list-only with shared `Pagination`, debounced search, sortable columns, URL query state, designed empty/loading/error states, compact single-line row actions with `ConfirmDialog`; move create/edit to `/admin/users/new` and `/admin/users/:id/edit` with breadcrumbs, inline field errors, sticky save/cancel bar, password visibility toggle, and unsaved-changes guard.
- **Files**: `web/src/components/shared/PaginationBar.vue`, `web/src/views/admin/{UsersView,UserFormView}.vue`, `web/src/components/admin/users/*`, `web/src/composables/useAdminUsers.ts`, `web/src/router/index.ts`, `web/src/__tests__/*`, `web/e2e/admin-users.spec.ts`.
- **Commit**: `refactor(web-admin): users list pagination + create/edit pages`
- **DONE WHEN**: `make lint` `0 issues`, Vitest green, `make qa-up && make qa-reset && make test-e2e` green.

#### `U2.1-C4` — Departments, Tier Labels & Roles Dedicated Pages + RBAC Matrix
- **Concern**: Apply the same list-only + `Pagination` + search + sort + URL state + `ConfirmDialog` + toast pattern to Departments and Roles; move create/edit/tier-labels to dedicated deep-linkable routes; replace flat role permissions with a grouped permission matrix (prefix groups, select-all/indeterminate, search, selected count, system-role locks, assigned-user delete block).
- **Files**: `web/src/views/admin/{DepartmentsView,DepartmentFormView,TierLabelsView,RolesView,RoleFormView}.vue`, `web/src/components/admin/{departments,roles}/*`, `web/src/composables/{useAdminDepartments,useAdminRoles}.ts`, `web/src/router/index.ts`, `web/src/__tests__/*`, `web/e2e/admin-{departments,roles}.spec.ts`.
- **Commit**: `refactor(web-admin): departments, tier labels and roles pages`
- **DONE WHEN**: `make lint` `0 issues`, Vitest green, `make test-e2e` green twice consecutively.

#### `U2.1-C5` — Refresh Bilingual Docs, API List Standard & Fresh-Seed Screenshots
- **Concern**: Update `docs/{en,jp}/` with new routes, pagination/list standard (`docs/{en,jp}/architecture/api.md`), stale schema/architecture fixes (`00003_auth_org_rbac.sql`, app shell), retake all 12 screenshots on fresh `qa-reset` seed, and add parity screenshots for the new surfaces (sidebar list, create/edit, tier labels, RBAC matrix).
- **Files**: `docs/{en,jp}/architecture/*`, `docs/{en,jp}/database/schema.md`, `docs/{en,jp}/screens/{user,admin}/*`, `aidlc-docs/{aidlc-state.md,audit.md}`.
- **Commit**: `docs: refresh bilingual screen docs and screenshots`
- **DONE WHEN**: `make lint` `0 issues` (`docs/en` ↔ `docs/jp` parity), `make test-e2e` green, Draft PR #4 description updated in report.

---

### U3 — Request Types & Chain Configuration (Amount Rule as Data)
- **Branch & PR**: `unit/3-request-types-and-chains` → single PR into `main`.
- **Governing skills**: `go-migrations-goose`, `go-sqlc-workflow`, `go-interfaces-and-design`, `go-error-handling`, `go-echo`, `go-testing`, `go-postgres-testing`, `design-system`, `ui-styling`, `ui-ux-pro-max`.

#### `U3-C1` — Request Types & Ordered Workflow Steps Schema + `sqlc` Codegen
- **Concern**: Migration and `sqlc` queries for `request_types` (経費, 休暇, 購買, 汎用 + structured field definitions + amount policy) and `workflow_steps` (`position`, `target_kind`, `applicant_section_chief` / `applicant_department_head` / `finance_approver` per `Q3=A`, nullable `min_amount_yen`).
- **Files**: `migrations/00004_request_types_and_chains.sql`, `internal/store/queries/catalog.sql`, `internal/store/dbgen/*`.
- **Commit**: `feat(u3-schema): add request_types and data-driven workflow_steps schema`
- **DONE WHEN**: `make sqlc` produces zero diff, migration applies cleanly up/down, and `make lint` passes.

#### `U3-C2` — Unit 3 OpenAPI 3.1 Contract & TypeScript Schema Sync
- **Concern**: Add catalog listing, live chain-preview (`POST /api/v1/request-types/{typeId}/preview-chain`), and `workflow_admin`/`admin` request-type & step CRUD endpoints to `api/openapi.yaml` and regenerate `schema.d.ts`.
- **Files**: `api/openapi.yaml`, `web/src/api/schema.d.ts`.
- **Commit**: `feat(u3-api): define request-type catalog and data-driven chain builder OpenAPI contract`
- **DONE WHEN**: `make gen-api` leaves zero diff and `make lint` passes.

#### `U3-C3` — Data-Driven Chain Resolution Engine & Boundary Unit Tests
- **Concern**: Pure chain resolver and table-driven TDD tests covering `min_amount_yen` inclusive boundaries (`99_999` vs `100_000` vs `100_001`), amount policy validation (`required`/`optional`/`none`, negative Yen `422`), deterministic multi-Department-Head resolution, zero-holder failure, and strict `Q2=B` self-approval ban (`422`).
- **Files**: `internal/catalog/chain.go`, `internal/catalog/service.go`, `internal/catalog/chain_test.go`.
- **Commit**: `feat(u3-domain): implement data-driven chain resolver and amount-threshold boundary tests`
- **DONE WHEN**: `go test -short -race ./internal/catalog/...` passes all threshold and self-approval subtests and `make lint` passes.

#### `U3-C4` — Catalog PostgreSQL Store & Echo v5 Handlers
- **Concern**: Store persistence, atomic chain-step replacement transaction, audit event emission, and Echo v5 handlers for catalog read, chain preview, and admin CRUD.
- **Files**: `internal/store/catalog_store.go`, `internal/httpapi/catalog_handlers.go`, `internal/httpapi/catalog_handlers_test.go`, `internal/httpapi/server.go`, `cmd/ringi/main.go`.
- **Commit**: `feat(u3-http): wire catalog store and Echo handlers for request types and chain preview`
- **DONE WHEN**: `go test -short -race ./internal/httpapi/...` passes RBAC (`workflow_admin`/`admin`) and validation checks and `make lint` passes.

#### `U3-C5` — `testcontainers-go` Catalog & Chain-Preview Endpoint Suite
- **Concern**: PostgreSQL integration suite exercising request-type CRUD, atomic step updates, multi-head chain preview, self-approval `422`, and ledger cleanup registration.
- **Files**: `internal/store/catalog_postgres_test.go`, `internal/store/testdata_store.go`.
- **Commit**: `test(u3-endpoint): add testcontainers endpoint tests for request types and amount-rule chains`
- **DONE WHEN**: `make test-endpoint` passes with `-race` and `make lint` passes.

#### `U3-C6` — Admin Request Types & Structured Chain Builder UI + Vitest
- **Concern**: Structured admin forms for request types, ordered chain steps, `min_amount_yen` threshold rules, and interactive chain preview + Vitest unit tests.
- **Files**: `web/src/views/admin/{RequestTypesView.vue,ChainBuilderView.vue}`, `web/src/i18n/{ja,en}.json`, `web/src/__tests__/chain-builder.spec.ts`.
- **Commit**: `feat(u3-web): build admin request-type and structured approval-chain configuration UI`
- **DONE WHEN**: `cd web && npm test && npm run build` passes with `0` token violations and `make lint` passes.

#### `U3-C7` — Unit 3 Bilingual Schema/Screen Docs & AIDLC Tracking
- **Concern**: Update bilingual ER schema and admin screen design docs for `request_types` and `workflow_steps`, plus `aidlc-state.md`, `audit.md`, and READMEs.
- **Files**: `docs/{en,jp}/{database/schema.md,screens/admin/README.md}`, `aidlc-docs/{aidlc-state.md,audit.md}`, `README.md`, `README.ja.md`.
- **Commit**: `docs(u3): update bilingual schema and admin chain-builder design docs`
- **DONE WHEN**: `docs/en` ↔ `docs/jp` file parity holds and `make lint` passes.

---

### U4 — Lifecycle Core (Direct-Resume Return `Q1=B`, Proper Reject Comments, Withdraw & Dept-Chain IDOR)
- **Branch & PR**: `unit/4-lifecycle-core` → single PR into `main`.
- **Governing skills**: `go-migrations-goose`, `go-sqlc-workflow`, `go-pgx-deep`, `go-error-handling`, `go-context`, `go-interfaces-and-design`, `go-echo`, `go-security`, `go-testing`, `go-postgres-testing`.

#### `U4-C1` — Lifecycle Schema (`requests`, `step_instances`, `request_watchers`, `comments`) + `sqlc`
- **Concern**: Migration and `sqlc` queries for `requests` (including `withdrawn` terminal state and cycle counter), `step_instances` (DB check constraint enforcing `char_length(btrim(comment)) >= 10` on `returned`/`rejected`/`withdrawn`), `request_watchers` （参考共有）, and `comments`.
- **Files**: `migrations/00005_workflow_lifecycle.sql`, `internal/store/queries/workflow.sql`, `internal/store/dbgen/*`.
- **Commit**: `feat(u4-schema): add requests, multi-cycle step_instances, watchers, and comments schema`
- **DONE WHEN**: `make sqlc` leaves zero diff, DB check constraints enforce substantive comments on Postgres 17, and `make lint` passes.

#### `U4-C2` — Unit 4 OpenAPI 3.1 Contract & TypeScript Schema Sync
- **Concern**: Add pending queue, my/watched/department request lists, draft CRUD, submit/resubmit/withdraw, step approve/return/reject, watchers, comments, and decided print-payload endpoints to `api/openapi.yaml` + regenerate `schema.d.ts`.
- **Files**: `api/openapi.yaml`, `web/src/api/schema.d.ts`.
- **Commit**: `feat(u4-api): define workflow lifecycle, withdrawal, watchers, comments, and print OpenAPI contract`
- **DONE WHEN**: `make gen-api` leaves zero diff and `make lint` passes.

#### `U4-C3` — Lifecycle State Machine, Direct-Resume (`Q1=B`) & Withdrawal Domain + Unit Tests
- **Concern**: Pure `internal/workflow` state machine and TDD table tests for `CreateDraft`, `UpdateDraft`, `DeleteDraft`, `Submit`, `ApproveStep`, `ReturnStep` (`>= 10` runes), `Resubmit` (resuming at returning step unless amount edit altered chain structure), `RejectStep` (`>= 10` runes), and `Withdraw` （取り下げ — applicant-only while `in_review`, `>= 10`-rune reason, terminal `withdrawn`, cancelling queued steps).
- **Files**: `internal/workflow/comment_rule.go`, `internal/workflow/lifecycle.go`, `internal/workflow/lifecycle_test.go`.
- **Commit**: `feat(u4-domain): implement workflow state machine, Q1 direct-resume, and applicant withdrawal`
- **DONE WHEN**: `go test -short -race ./internal/workflow/...` passes UTF-8 rune boundary (`9` vs `10` runes), threshold-crossing resubmit, and terminal transition `409` subtests and `make lint` passes.

#### `U4-C4` — Department-Chain, Workflow-Chain & Watcher IDOR Policy + Matrix Unit Tests
- **Concern**: Upward department-chain + explicit step-chain + watcher read-only visibility policy returning `404` on peer, subordinate, cross-department, removed-watcher, and non-applicant `draft` probes, and `403` when a watcher attempts step actions.
- **Files**: `internal/workflow/visibility.go`, `internal/workflow/visibility_test.go`.
- **Commit**: `feat(u4-idor): enforce department-chain, step-chain, and watcher IDOR visibility rules`
- **DONE WHEN**: `go test -short -race ./internal/workflow/...` passes the full multi-department IDOR matrix and `make lint` passes.

#### `U4-C5` — Workflow PostgreSQL Store & Echo v5 Handlers
- **Concern**: Transactional `pgx/v5` store (`SELECT ... FOR UPDATE` / `:execrows` concurrency guard returning `409` on double-approve), `audit_events` recording on every transition, and Echo v5 handlers for all Unit 4 endpoints.
- **Files**: `internal/store/workflow_store.go`, `internal/httpapi/workflow_handlers.go`, `internal/httpapi/workflow_handlers_test.go`, `internal/httpapi/server.go`, `cmd/ringi/main.go`.
- **Commit**: `feat(u4-http): wire transactional workflow store and Echo v5 lifecycle handlers`
- **DONE WHEN**: `go test -short -race ./internal/httpapi/...` passes handler validation/status mapping tests and `make lint` passes.

#### `U4-C6` — `testcontainers-go` Lifecycle, Concurrency & IDOR Endpoint Suite
- **Concern**: Real PostgreSQL endpoint tests verifying OpenAPI schemas, direct-resume vs amount-escalation resubmission, applicant withdrawal, concurrent double-approve `409`, decided-only `/print` guard (`409` on undecided), and cross-department IDOR `404`.
- **Files**: `internal/store/workflow_postgres_test.go`.
- **Commit**: `test(u4-endpoint): add testcontainers suite for lifecycle, withdrawal, races, and IDOR`
- **DONE WHEN**: `make test-endpoint` passes with `-race` and `make lint` passes.

#### `U4-C7` — QA Journey Registrations `P1`–`P7` & `P10` + Ledger Cleaners
- **Concern**: Register real service-driven journeys **`P1` (`Submitted`), `P2` (`First approval done`), `P3` (`Fully approved`), `P4` (`Rejected`), `P5` (`Returned`), `P6` (`Returned & resubmitted`), `P7` (`Withdrawn`), and `P10` (`Amount rule`)** in `internal/testgen` with `testdata_records` stamping and ordered batch cleaners.
- **Files**: `internal/testgen/journeys_lifecycle.go`, `internal/testgen/journeys_lifecycle_test.go`, `internal/store/testdata_store.go`, `cmd/ringi/main.go`.
- **Commit**: `feat(u4-testgen): register real service journeys P1-P7 and P10 with ledger cleanup`
- **DONE WHEN**: `make test-unit` and `make test-endpoint` verify `app:generate-test-data` generates and cleanly deletes `P1`–`P7` and `P10` batches while preserving `audit_events`, and `make lint` passes.

#### `U4-C8` — Unit 4 Bilingual Architecture/Schema Docs & AIDLC Tracking
- **Concern**: Update `docs/{en,jp}/` lifecycle/IDOR sequence diagrams and ER schema for `00005_workflow_lifecycle.sql`, plus `aidlc-state.md`, `audit.md`, and READMEs.
- **Files**: `docs/{en,jp}/{architecture/system-architecture.md,database/schema.md}`, `aidlc-docs/{aidlc-state.md,audit.md}`, `README.md`, `README.ja.md`.
- **Commit**: `docs(u4): document lifecycle state machine, withdrawal, IDOR flows, and 00005 schema`
- **DONE WHEN**: `docs/en` ↔ `docs/jp` parity holds and `make lint` passes.

---

### U4B — Post-`U4` Bilingual Docs Folder Pack *(Dedicated Docs PR After `U4` Merges)*
- **Branch & PR**: `unit/4b-bilingual-docs-pack` (branched from `main` immediately after `U4` merges) → single docs-only PR into `main`.
- **Governing skills**: `design-system`, `ui-ux-pro-max`, `go-quality-gates`.

#### `U4B-C1` — Complete Bilingual `docs/en/` & `docs/jp/` Architecture, Schema & Screen Blueprint Pack
- **Concern**: Consolidate and cross-verify the full bilingual `docs/en/` and `docs/jp/` folder structure (local/QA/production architecture diagrams, `00001`–`00005` ER schema catalog, and complete User + Admin screen blueprints ahead of `U5` UI implementation).
- **Files**: `docs/en/**/*.md`, `docs/jp/**/*.md`, `aidlc-docs/{aidlc-state.md,audit.md}`.
- **Commit**: `docs(u4b): publish consolidated bilingual architecture, schema, and screen design pack`
- **DONE WHEN**: `docs/en/` and `docs/jp/` match 1:1 in file paths and Mermaid diagrams, zero application code files are touched, and `make lint` passes.

---

### U5 — Main Screens: Pending-Approvals Dashboard, My/Dept Requests, Timeline & Print View
- **Branch & PR**: `unit/5-core-screens` → single PR into `main`.
- **Governing skills**: `design-system`, `ui-ux-pro-max`, `ui-styling`, `design`, `brand`, `go-vue-spa-integration`.

#### `U5-C1` — Elapsed Wait-Time Formatter, Non-Colour Status Badges & App Navigation Shell
- **Concern**: Shared JA/EN elapsed wait-time utilities (`< 1m` → `> 72h` stale crossover), glyph-paired status badges (`draft`, `in_review`, `returned`, `approved`, `rejected`, `withdrawn`), department badges, and **extending** the `U2.1` sidebar navigation shell (do not build a second shell).
- **Files**: `web/src/utils/waitTime.ts`, `web/src/components/{StatusBadge.vue,DepartmentBadge.vue,AppNavbar.vue}`, `web/src/styles/tokens.css`, `web/src/i18n/{ja,en}.json`.
- **Commit**: `feat(u5-shell): add elapsed wait-time formatter, glyph status badges, and navigation shell`
- **DONE WHEN**: `cd web && npm run lint:tokens && npm run types:check` passes with `0` violations and `make lint` passes.

#### `U5-C2` — Vitest Edge-Case Specs for Wait-Time Crossover, Status Glyphs & 10-Rune Modal Guard
- **Concern**: TDD Vitest unit tests covering `activated_at ASC` sorting, JA/EN wait-time boundary formatting (`59s`, `59m`, `23h`, `72h`), non-colour status glyphs, and trimmed UTF-8 rune count (`>= 10`) gating for return/reject/withdraw modals.
- **Files**: `web/src/__tests__/{wait-time.spec.ts,decision-modal.spec.ts}`, `web/src/components/DecisionModal.vue`.
- **Commit**: `test(u5-vitest): add wait-time boundary, status glyph, and 10-rune comment modal unit tests`
- **DONE WHEN**: `cd web && npm test` passes all subtests and `make lint` passes.

#### `U5-C3` — Pending-Approvals Dashboard (`/`)
- **Concern**: Post-login home view displaying requests currently waiting on the signed-in approver ordered oldest-waiting first (`activated_at ASC`), live wait indicators, department badges, empty/loading/error states, and quick/detail decision triggers.
- **Files**: `web/src/views/PendingDashboardView.vue`, `web/src/App.vue`, `web/src/i18n/{ja,en}.json`.
- **Commit**: `feat(u5-dashboard): implement oldest-first pending approvals dashboard`
- **DONE WHEN**: `cd web && npm test && npm run build` passes with `0` token violations and `make lint` passes.

#### `U5-C4` — Scoped Request Lists (My / Shared CC / Department) & Compose/Resubmit Form
- **Concern**: **My Requests**, **Shared with Me （参考共有）**, manager/head **Department Requests**, and the structured Request Compose / Edit / Resubmit form with live amount-threshold chain preview and watcher picker.
- **Files**: `web/src/views/{RequestsListView.vue,RequestComposeView.vue}`, `web/src/components/{ChainPreviewPanel.vue,WatcherPicker.vue}`, `web/src/i18n/{ja,en}.json`.
- **Commit**: `feat(u5-requests): build scoped request lists and compose/resubmit form with live chain preview`
- **DONE WHEN**: `cd web && npm test && npm run build` passes and `make lint` passes.

#### `U5-C5` — Request Detail Multi-Cycle Timeline, Comments & Decided A4 Print View (`/requests/:id/print`)
- **Concern**: Multi-cycle step timeline (Cycle 1 return → Cycle 2 direct-resume history), applicant withdrawal modal, watcher management, discussion comments, and formal `@media print` A4 稟議書 sheet with 決裁欄 stamp grid for decided (`approved`/`rejected`) requests + undecided guard test.
- **Files**: `web/src/views/{RequestDetailView.vue,RequestPrintView.vue}`, `web/src/__tests__/print-guard.spec.ts`, `web/src/i18n/{ja,en}.json`.
- **Commit**: `feat(u5-detail-print): add multi-cycle request timeline, comments, withdrawal, and A4 print view`
- **DONE WHEN**: `cd web && npm test && npm run build` passes and `make lint` passes.

#### `U5-C6` — Core Persona Playwright E2E Suite Against `ringi-qa` (`P1`–`P7`, `P10`)
- **Concern**: Parallel browser E2E specs consuming per-worker generated batches (`P1`–`P7`, `P10`) to verify oldest-first Pending Dashboard, approve, return & resubmit, proper-comment reject, applicant withdraw, amount-threshold step insertion, My/Watched/Department views, and Decided Print View.
- **Files**: `web/e2e/{pending-dashboard.spec.ts,lifecycle-decisions.spec.ts,print-view.spec.ts}`.
- **Commit**: `test(u5-e2e): add core persona Playwright E2E flows across P1-P7 and P10 on ringi-qa`
- **DONE WHEN**: `make test-e2e` passes in parallel workers against `ringi-qa` (`0` retries locally) and `make lint` passes.

#### `U5-C7` — Unit 5 Bilingual User Screen Docs & AIDLC Tracking
- **Concern**: Update bilingual user screen design specifications for Pending Dashboard, Request Lists, Compose Form, Detail Timeline, and Print View, plus `aidlc-state.md`, `audit.md`, and READMEs.
- **Files**: `docs/{en,jp}/screens/user/README.md`, `aidlc-docs/{aidlc-state.md,audit.md}`, `README.md`, `README.ja.md`.
- **Commit**: `docs(u5): update bilingual user screen design docs for dashboard, timeline, and print view`
- **DONE WHEN**: `docs/en` ↔ `docs/jp` parity holds and `make lint` passes.

---

### U6 — Delegation （代理承認）, Persistent Navbar Notification Bar & Stale-Step Reminder Job
- **Branch & PR**: `unit/6-delegation-notifications-reminders` → single PR into `main`.
- **Governing skills**: `go-migrations-goose`, `go-sqlc-workflow`, `go-concurrency`, `go-context`, `go-http-production`, `go-echo`, `go-testing`, `go-postgres-testing`, `design-system`, `ui-styling`, `ui-ux-pro-max`.

#### `U6-C1` — Delegations & In-App Notifications Schema + `sqlc` Codegen
- **Concern**: Migration and `sqlc` queries for `delegations` (`principal_id`, `delegate_id`, `starts_at`, `ends_at`, `revoked_at`), `step_instances.acted_on_behalf_of_id` / `reminded_at`, and `notifications` (all workflow event types + `read_at`).
- **Files**: `migrations/00006_delegations_and_notifications.sql`, `internal/store/queries/{delegations,notifications}.sql`, `internal/store/dbgen/*`.
- **Commit**: `feat(u6-schema): add delegations, proxy attribution, and in-app notifications schema`
- **DONE WHEN**: `make sqlc` leaves zero diff, migration applies cleanly up/down, and `make lint` passes.

#### `U6-C2` — Unit 6 OpenAPI 3.1 Contract & TypeScript Schema Sync
- **Concern**: Add delegation CRUD (`GET`/`POST`/`PUT`/`DELETE /api/v1/delegations*`) and navbar notification bar endpoints (`GET /notifications`, `GET /notifications/unread-count`, `PUT .../read`, `PUT /notifications/read-all`) to `api/openapi.yaml` + regenerate `schema.d.ts`.
- **Files**: `api/openapi.yaml`, `web/src/api/schema.d.ts`.
- **Commit**: `feat(u6-api): define delegations and navbar notifications OpenAPI contract`
- **DONE WHEN**: `make gen-api` leaves zero diff and `make lint` passes.

#### `U6-C3` — Delegation Window & Proxy-Approval Domain + Boundary Unit Tests
- **Concern**: Pure delegation rules and TDD unit tests covering `now == starts_at` (inclusive), `now == ends_at` (exclusive), `ends_at <= starts_at` (`422`), self-delegation ban (`422`), delegate-is-applicant conflict (`403`), `on_behalf_of` audit attribution, and immediate visibility revocation (`404`) upon expiry/revoke.
- **Files**: `internal/notify/delegation.go`, `internal/notify/delegation_test.go`.
- **Commit**: `feat(u6-delegation): implement delegation window, proxy conflict guards, and boundary tests`
- **DONE WHEN**: `go test -short -race ./internal/notify/...` passes all boundary and conflict subtests and `make lint` passes.

#### `U6-C4` — Notification Fan-Out & `testing/synctest` Stale-Step Reminder Worker
- **Concern**: Event-to-notification fan-out (every lifecycle, comment, watcher, delegation, and withdrawal transition) plus bounded background stale-step reminder worker (`71h59m59s` untouched vs `72h00m00s` reminded, idempotent via `reminded_at`, clean `ctx.Done()` drain tested deterministically with `testing/synctest`).
- **Files**: `internal/notify/service.go`, `internal/notify/reminder_worker.go`, `internal/notify/reminder_worker_test.go`.
- **Commit**: `feat(u6-reminders): add notification fan-out and synctest-verified stale reminder worker`
- **DONE WHEN**: `go test -short -race ./internal/notify/...` passes deterministic `synctest` reminder and shutdown subtests (zero `time.Sleep`) and `make lint` passes.

#### `U6-C5` — Delegation/Notification Store, Echo Handlers & QA Journeys `P8`–`P9`
- **Concern**: PostgreSQL store integration, Echo v5 delegation & notification handlers, ordered shutdown wiring in `cmd/ringi`, and registration of journeys **`P8` (`Delegated step`)** and **`P9` (`Stale step` via backdated `Clock`)** in `internal/testgen`.
- **Files**: `internal/store/notify_store.go`, `internal/httpapi/notify_handlers.go`, `internal/testgen/journeys_delegation_stale.go`, `internal/testgen/journeys_delegation_stale_test.go`, `cmd/ringi/main.go`.
- **Commit**: `feat(u6-http-testgen): wire delegation/notification handlers and register journeys P8-P9`
- **DONE WHEN**: `make test-unit` passes including `P8`/`P9` backdated `Clock` journey tests and `make lint` passes.

#### `U6-C6` — `testcontainers-go` Delegation, Reminder & Notification IDOR Endpoint Suite
- **Concern**: Real PostgreSQL endpoint tests verifying proxy approval attribution, expired delegation `404`, cross-user `PUT /notifications/{otherId}/read` `404`, stale reminder sweep idempotency, and `P8`/`P9` batch cleanup.
- **Files**: `internal/store/notify_postgres_test.go`.
- **Commit**: `test(u6-endpoint): add testcontainers suite for delegations, notifications, and P8-P9 journeys`
- **DONE WHEN**: `make test-endpoint` passes with `-race` and `make lint` passes.

#### `U6-C7` — Frontend Delegation Settings & Persistent Top-Navbar Notification Drawer + Vitest
- **Concern**: User Delegation configuration view and persistent notification drawer **mounted in the `U2.1` shell/topbar** with live unread badge, mark-read/mark-all-read actions, proxy attribution badges on timeline/print views, and Vitest specs.
- **Files**: `web/src/views/DelegationSettingsView.vue`, `web/src/components/{NotificationDrawer.vue,AppNavbar.vue}`, `web/src/__tests__/notification-drawer.spec.ts`, `web/src/i18n/{ja,en}.json`.
- **Commit**: `feat(u6-web): build delegation settings and persistent navbar notification drawer`
- **DONE WHEN**: `cd web && npm test && npm run build` passes with `0` token violations and `make lint` passes.

#### `U6-C8` — Playwright QA E2E for Proxy Approval (`P8`), Stale Reminders (`P9`) & Notifications
- **Concern**: Parallel Playwright specs verifying delegated queue routing, `on_behalf_of` timeline/print attribution, stale-step reminder badges, and live unread notification counts on `ringi-qa`.
- **Files**: `web/e2e/delegation-notifications.spec.ts`.
- **Commit**: `test(u6-e2e): add Playwright E2E specs for proxy approval, stale reminders, and notifications`
- **DONE WHEN**: `make test-e2e` passes against `ringi-qa` and `make lint` passes.

#### `U6-C9` — Unit 6 Bilingual Architecture/Schema/Screen Docs & AIDLC Tracking
- **Concern**: Update bilingual architecture (scheduler & proxy flow), `00006` ER schema, and user screen docs, plus `aidlc-state.md`, `audit.md`, and READMEs.
- **Files**: `docs/{en,jp}/{architecture/system-architecture.md,database/schema.md,screens/user/README.md}`, `aidlc-docs/{aidlc-state.md,audit.md}`, `README.md`, `README.ja.md`.
- **Commit**: `docs(u6): document delegation routing, stale-reminder worker, and notification bar`
- **DONE WHEN**: `docs/en` ↔ `docs/jp` parity holds and `make lint` passes.

---

### U7 — Append-Only Audit Coverage, Auditor Explorer, Streaming CSV, Ops Dashboard & `/admin/docs`
- **Branch & PR**: `unit/7-audit-and-ops-dashboard` → single PR into `main`.
- **Governing skills**: `go-migrations-goose`, `go-sqlc-workflow`, `go-security`, `go-error-handling`, `go-echo`, `go-testing`, `go-postgres-testing`, `design-system`, `ui-ux-pro-max`, `ui-styling`.

#### `U7-C1` — Audit Explorer Indexes & System Manager Diagnostics `sqlc` Queries
- **Concern**: Composite filter indexes on `audit_events` (`department`, `entity`, `actor`, `created_at`) and read-model `sqlc` queries for Audit Explorer pagination/streaming and System Manager Operational Dashboard health checks.
- **Files**: `migrations/00007_audit_indexes.sql`, `internal/store/queries/{audit_explorer,ops_dashboard}.sql`, `internal/store/dbgen/*`.
- **Commit**: `feat(u7-schema): add audit explorer indexes and operational dashboard sqlc queries`
- **DONE WHEN**: `make sqlc` leaves zero diff, migration applies cleanly, and `make lint` passes.

#### `U7-C2` — Unit 7 OpenAPI 3.1 Contract & TypeScript Schema Sync
- **Concern**: Add `GET`-only Audit Explorer & streaming `export.csv` (`US-22`), System Manager Operational Dashboard & emergency delegation/reminder sweep commands, and `GET`-only `/api/v1/admin/docs*` endpoints to `api/openapi.yaml` + regenerate `schema.d.ts`.
- **Files**: `api/openapi.yaml`, `web/src/api/schema.d.ts`.
- **Commit**: `feat(u7-api): define audit explorer, CSV export, ops dashboard, and embedded docs OpenAPI contract`
- **DONE WHEN**: `make gen-api` leaves zero diff and `make lint` passes.

#### `U7-C3` — Audit CSV Formula-Injection Sanitizer, Embedded Docs Reader & Unit Tests
- **Concern**: Streaming UTF-8 BOM CSV formatter neutralising leading `=`, `+`, `-`, `@`, `\t`, `\r` cells, `//go:embed` reader for `docs/{en,jp}` with strict path-traversal rejection (`..`, `%2e%2e`, unknown `lang`), and org/chain readiness diagnostics + table/fuzz unit tests.
- **Files**: `docs/embed.go`, `internal/audit/csv.go`, `internal/audit/csv_test.go`, `internal/opsdash/docs_reader.go`, `internal/opsdash/diagnostics.go`, `internal/opsdash/opsdash_test.go`.
- **Commit**: `feat(u7-domain): implement CSV injection sanitizer, embedded docs reader, and ops diagnostics`
- **DONE WHEN**: `go test -short -race ./internal/audit/... ./internal/opsdash/...` passes CSV injection, UTF-8 BOM, path-traversal, and readiness diagnostic subtests and `make lint` passes.

#### `U7-C4` — Audit Explorer, Operational Dashboard & `/admin/docs` Store + Echo Handlers
- **Concern**: System-wide audit event coverage verification, streaming `export.csv` handler emitting `audit.exported_csv`, `auditor` read-only RBAC enforcement (`403` on writes), emergency admin delegation/reminder triggers, and `/api/v1/admin/docs*` handlers.
- **Files**: `internal/store/ops_audit_store.go`, `internal/httpapi/admin_ops_handlers.go`, `internal/httpapi/admin_ops_handlers_test.go`, `internal/httpapi/server.go`, `cmd/ringi/main.go`.
- **Commit**: `feat(u7-http): wire audit explorer, streaming CSV export, ops commands, and /admin/docs handlers`
- **DONE WHEN**: `go test -short -race ./internal/httpapi/...` passes `auditor` read-only `403` and traversal `400`/`404` tests and `make lint` passes.

#### `U7-C5` — `testcontainers-go` Audit Coverage, Streaming CSV (`US-22`) & Ops Endpoint Suite
- **Concern**: PostgreSQL endpoint suite verifying append-only trigger immunity across all event types, filterable Audit Explorer, streaming UTF-8 BOM CSV export (`ADR-019`), emergency delegation/reminder sweep actions, and `/api/v1/admin/docs`.
- **Files**: `internal/store/audit_ops_postgres_test.go`.
- **Commit**: `test(u7-endpoint): add testcontainers suite for audit explorer, streaming CSV export, and ops API`
- **DONE WHEN**: `make test-endpoint` passes with `-race` and `make lint` passes.

#### `U7-C6` — Frontend Ops Dashboard (`/admin`), Audit Explorer, Dev-Tools Panel & `/admin/docs` + Vitest
- **Concern**: Actionable System Manager command dashboard, filterable Audit Explorer, `TESTDATA_ENABLED`-gated System Dev-Tools batch UI (hidden outside QA/enabled dev), and read-only `/admin/docs` Mermaid/Markdown viewer with `JA`/`EN` toggle + Vitest specs.
- **Files**: `web/src/views/admin/{OpsDashboardView.vue,AuditExplorerView.vue,DesignDocsView.vue,DevToolsPanel.vue}`, `web/src/__tests__/admin-ops.spec.ts`, `web/src/i18n/{ja,en}.json`.
- **Commit**: `feat(u7-web): build operational command dashboard, audit explorer, dev-tools panel, and docs viewer`
- **DONE WHEN**: `cd web && npm test && npm run build` passes with `0` token violations and `make lint` passes.

#### `U7-C7` — Playwright QA E2E for Operational Triage, Audit Explorer, Dev-Tools & `/admin/docs`
- **Concern**: Parallel Playwright specs verifying `/admin` stalled-workflow triage, Audit Explorer filtering, gated Dev-Tools batch generation/cleanup UI, and `/admin/docs` `JA`/`EN` rendering on `ringi-qa`.
- **Files**: `web/e2e/admin-ops-audit.spec.ts`.
- **Commit**: `test(u7-e2e): add Playwright E2E specs for ops dashboard, audit explorer, dev-tools, and /admin/docs`
- **DONE WHEN**: `make test-e2e` passes against `ringi-qa` and `make lint` passes.

#### `U7-C8` — Unit 7 Bilingual Schema/Admin Screen Docs & AIDLC Tracking
- **Concern**: Update bilingual `00007` schema and admin screen design docs for `/admin`, Audit Explorer, Dev-Tools, and `/admin/docs`, plus `aidlc-state.md`, `audit.md`, and READMEs.
- **Files**: `docs/{en,jp}/{database/schema.md,screens/admin/README.md}`, `aidlc-docs/{aidlc-state.md,audit.md}`, `README.md`, `README.ja.md`.
- **Commit**: `docs(u7): update bilingual schema and admin screen docs for ops dashboard and audit explorer`
- **DONE WHEN**: `docs/en` ↔ `docs/jp` parity holds and `make lint` passes.

---

### U8 — Design System & JA/EN i18n Polish Pass
- **Branch & PR**: `unit/8-design-and-i18n-polish` → single PR into `main`.
- **Governing skills**: `design-system`, `ui-ux-pro-max`, `design`, `brand`, `ui-styling`.

#### `U8-C1` — Strict 3-Layer CSS Token & Responsive Layout Sweep
- **Concern**: Audit and refine all Vue views/components so spacing, typography (`Fraunces`, `Plus Jakarta Sans`, `IBM Plex Mono`, `tabular-nums`), surfaces, and `@media print` A4 rules bind strictly through Layer 3 component tokens with zero hardcoded literals or gradients.
- **Files**: `web/src/styles/tokens.css`, `web/src/views/**/*.vue`, `web/src/components/**/*.vue`.
- **Commit**: `style(u8-tokens): enforce strict three-layer CSS tokens and tabular-nums across all views`
- **DONE WHEN**: `cd web && npm run lint:tokens && npm run build` reports `0` violations and `make lint` passes.

#### `U8-C2` — Complete `ja`/`en` Copy, Empty/Loading/Error States & Placeholder Parity Spec
- **Concern**: Audit every user and admin screen for idiomatic corporate Japanese (`ja`) and English (`en`) copy, uniform empty/loading/error states, and automated Vitest key-set + `{placeholder}` parity verification.
- **Files**: `web/src/i18n/{ja,en}.json`, `web/src/__tests__/i18n-placeholder-parity.spec.ts`, `web/src/views/**/*.vue`.
- **Commit**: `feat(u8-i18n): complete JA/EN copy, empty-loading-error states, and placeholder parity tests`
- **DONE WHEN**: `cd web && npm test` verifies zero missing/orphan keys or mismatched interpolation placeholders and `make lint` passes.

#### `U8-C3` — WCAG AA Contrast, Keyboard Focus & Non-Colour-Only Status Vitest Audit
- **Concern**: Verify focus trapping in decision modals, ARIA landmarks/live regions, WCAG AA contrast pairings, and Vitest assertions that every status/alert badge renders both text and glyph alongside colour.
- **Files**: `web/src/components/**/*.vue`, `web/src/__tests__/a11y-status.spec.ts`.
- **Commit**: `test(u8-a11y): enforce keyboard focus management, ARIA landmarks, and non-colour status tests`
- **DONE WHEN**: `cd web && npm test && npm run build` passes and `make lint` passes.

#### `U8-C4` — Playwright Locale-Switching & Responsive Viewport Regression Spec
- **Concern**: Playwright E2E spec verifying live `JA` ↔ `EN` toggle persistence, keyboard modal navigation, and mobile/desktop viewport layout integrity on `ringi-qa`.
- **Files**: `web/e2e/i18n-a11y.spec.ts`.
- **Commit**: `test(u8-e2e): add Playwright JA/EN locale-switching and keyboard/responsive regression spec`
- **DONE WHEN**: `make test-e2e` passes against `ringi-qa` and `make lint` passes.

#### `U8-C5` — Unit 8 Bilingual Screen Docs Polish & AIDLC Tracking
- **Concern**: Sync `docs/{en,jp}/screens/{user,admin}/` with final polished states, tokens, and accessibility rules, plus `aidlc-state.md`, `audit.md`, and READMEs.
- **Files**: `docs/{en,jp}/screens/{user,admin}/README.md`, `aidlc-docs/{aidlc-state.md,audit.md}`, `README.md`, `README.ja.md`.
- **Commit**: `docs(u8): align bilingual screen specs with final design-token and i18n polish`
- **DONE WHEN**: `docs/en` ↔ `docs/jp` parity holds and `make lint` passes.

---

### U9 — Security/IDOR Hardening, Multi-Dept Demo Seed Preset & Full E2E CI Gate
- **Branch & PR**: `unit/9-hardening-and-demo-seed` → single PR into `main`.
- **Governing skills**: `go-security`, `go-postgres-testing`, `go-testing`, `go-observability`, `go-quality-gates`.

#### `U9-C1` — Exhaustive Cross-Handler 2FA, CSRF, RBAC & Cross-Department IDOR Matrix Suite
- **Concern**: Hardening audit across every HTTP route (`go-security` headers, body limits, `2fa_pending` isolation, CSRF enforcement) paired with a full multi-department (`Product` 2 heads vs `Sales` vs `Customer Service` vs `Finance` vs `Internal Audit`) `testcontainers-go` IDOR matrix test.
- **Files**: `internal/httpapi/security_headers.go`, `internal/httpapi/server.go`, `internal/store/security_idor_matrix_test.go`.
- **Commit**: `test(u9-security): add full route security audit and cross-department IDOR matrix suite`
- **DONE WHEN**: `make test-endpoint` passes every negative 2FA/CSRF/RBAC/IDOR probe and `make lint` passes.

#### `U9-C2` — Concurrent Step-Action Race (`SELECT ... FOR UPDATE`) & Go Fuzz Suite
- **Concern**: High-concurrency `testcontainers-go` race tests (simultaneous approve/reject/withdraw/delegate actions on the same step) plus Go `testing.F` fuzz targets (`FuzzSanitizeCSVCell`, `FuzzValidateSubstantiveComment`).
- **Files**: `internal/store/concurrency_race_test.go`, `internal/workflow/comment_fuzz_test.go`, `internal/audit/csv_fuzz_test.go`.
- **Commit**: `test(u9-race-fuzz): add concurrent step-transition race suite and CSV/comment fuzz targets`
- **DONE WHEN**: `make test-endpoint` (`-race`) and short fuzz smoke (`go test -fuzz=FuzzSanitizeCSVCell -fuzztime=3s ./internal/audit`) pass cleanly and `make lint` passes.

#### `U9-C3` — Request/Trace Correlation & `pgx` Query Observability Hooks
- **Concern**: End-to-end `X-Request-ID` correlation across Echo `slog` logs and `pgx` query tracer hooks + `/metrics` Prometheus RED counters on a gated/internal surface (`go-observability`).
- **Files**: `internal/httpapi/observability.go`, `internal/httpapi/observability_test.go`, `internal/store/tracer.go`, `cmd/ringi/main.go`.
- **Commit**: `feat(u9-observability): add request-ID log correlation, pgx tracer hooks, and RED metrics`
- **DONE WHEN**: `make test-unit` verifies request-ID propagation and metric counters and `make lint` passes.

#### `U9-C4` — Multi-Department Demo Seed Preset (`US-23`) Over Unified Journey Engine (`ADR-020`)
- **Concern**: Implement `--preset=demo` (`make demo-seed` / `make qa-seed`) as a thin preset over `ringi app:generate-test-data` (zero separate static seeder, strictly blocked in `APP_ENV=production`) populating the 10 multi-department personas across `Product` (2 Department Heads), `Sales`, `Customer Service`, `Finance & Admin`, and `Internal Audit` across all `P1`–`P10` patterns and request types.
- **Files**: `internal/testgen/preset_demo.go`, `internal/testgen/preset_demo_test.go`, `cmd/ringi/main.go`, `Makefile`.
- **Commit**: `feat(u9-demo-seed): add multi-department US-23 demo preset over unified journey engine`
- **DONE WHEN**: `make test-endpoint` verifies `--preset=demo` populates all 10 personas + `P1`–`P10` journeys and refuses execution when `APP_ENV=production`, and `make lint` passes.

#### `U9-C5` — Complete Parallel Playwright Persona E2E Matrix & Full `make test-all` CI Gate
- **Concern**: Complete the end-to-end Playwright suite across all `P1`–`P10` patterns and persona roles against `ringi-qa`, enforce zero quarantined flaky specs, and promote `make test-all` + `govulncheck` as non-bypassable CI merge gates.
- **Files**: `web/e2e/persona-matrix.spec.ts`, `.github/workflows/ci.yml`, `Makefile`.
- **Commit**: `test(u9-e2e-ci): complete multi-persona Playwright E2E matrix and enforce full CI gate`
- **DONE WHEN**: `make test-all`, `make vulncheck`, and `make lint` all pass with zero flaky retries.

#### `U9-C6` — Unit 9 Bilingual Architecture/Operations Docs & AIDLC Tracking
- **Concern**: Update bilingual architecture (observability & security boundaries) and local operations runbooks (`--preset=demo` & full E2E matrix), plus `aidlc-state.md`, `audit.md`, and READMEs.
- **Files**: `docs/{en,jp}/{architecture/system-architecture.md,operations/local-setup.md}`, `aidlc-docs/{aidlc-state.md,audit.md}`, `README.md`, `README.ja.md`.
- **Commit**: `docs(u9): update bilingual security, observability, and demo-seed operations docs`
- **DONE WHEN**: `docs/en` ↔ `docs/jp` parity holds and `make lint` passes.

---

### U10 — Product Documentation (`README.md` + `README.ja.md`), `CHANGELOG.md` & Close-Out
- **Branch & PR**: `unit/10-docs-and-closeout` → single PR into `main`.
- **Governing skills**: `brand`, `design`, `design-system`, `go-quality-gates`.

#### `U10-C1` — Final Bilingual `docs/en/` & `docs/jp/` Accuracy Audit
- **Concern**: Reconcile every Mermaid diagram, ER table/column/trigger definition, OpenAPI endpoint list, and screen specification across `docs/en/` and `docs/jp/` against the shipped migrations (`00001`–`00007`), `api/openapi.yaml`, and Vue routes.
- **Files**: `docs/en/**/*.md`, `docs/jp/**/*.md`.
- **Commit**: `docs(u10-specs): audit and reconcile bilingual architecture, schema, and screen docs`
- **DONE WHEN**: `docs/en` ↔ `docs/jp` parity holds with zero stale table/route references and `make lint` passes.

#### `U10-C2` — Product `README.md` & `README.ja.md` With Screenshots & Skill Attribution
- **Concern**: Evolve the planning READMEs into complete bilingual product documentation (problem statement, shipped v1 feature walkthrough, QA screenshots, architecture summary, explicit attribution of how `go-agent-skills` and the frontend skills shaped the system, quickstart, and author section).
- **Files**: `README.md`, `README.ja.md`, `docs/assets/*`.
- **Commit**: `docs(u10-readme): evolve planning READMEs into bilingual product docs with skill attribution`
- **DONE WHEN**: All links and embedded assets resolve cleanly in both `README.md` and `README.ja.md` and `make lint` passes.

#### `U10-C3` — `CHANGELOG.md` (`v1.0.0`)
- **Concern**: Author `CHANGELOG.md` summarising every unit (`U0`–`U10`), schema migration, API surface, security/QA capability, and architectural decision (`ADR-001`–`ADR-020`).
- **Files**: `CHANGELOG.md`.
- **Commit**: `docs(u10-changelog): add v1.0.0 CHANGELOG covering U0-U10`
- **DONE WHEN**: `CHANGELOG.md` accurately cross-references all units and ADRs and `make lint` passes.

#### `U10-C4` — Final AIDLC Close-Out Audit & State Completion
- **Concern**: Final verification sweep (`make lint`, `make vulncheck`, `make test-all`) recorded in `aidlc-docs/audit.md` and final milestone completion marked in `aidlc-docs/aidlc-state.md`.
- **Files**: `aidlc-docs/aidlc-state.md`, `aidlc-docs/audit.md`.
- **Commit**: `docs(u10-closeout): record final AIDLC audit and complete v1 execution state`
- **DONE WHEN**: All checklist items in `aidlc-state.md` are complete and `make lint` passes.

---

## Installment Chunk Index (`U2`–`U10` Feeding Plan)

| Unit | Chunk | Concern | Status |
|------|-------|---------|--------|
| `U2` | `U2-C1` | Org, user, RBAC, 2FA challenge & session schema + `sqlc` codegen | `not fed` |
| `U2` | `U2-C2` | Unit 2 OpenAPI 3.1 contract & TypeScript schema sync | `not fed` |
| `U2` | `U2-C3` | Org hierarchy & managed RBAC domain service + edge-case unit tests | `not fed` |
| `U2` | `U2-C4` | `argon2id`, Email OTP 2FA & pre-auth session isolation domain + unit tests | `not fed` |
| `U2` | `U2-C5` | WebAuthn Passkey ceremonies & `sign_count`/IDOR domain + unit tests | `not fed` |
| `U2` | `U2-C6` | PostgreSQL auth/org/RBAC store adapters, audit writes & ledger cleaners | `not fed` |
| `U2` | `U2-C7` | Echo v5 auth, `httpOnly` cookie/CSRF, org & RBAC HTTP handlers | `not fed` |
| `U2` | `U2-C8` | `testcontainers-go` auth, 2FA, CSRF & RBAC endpoint suite | `not fed` |
| `U2` | `U2-C9` | Frontend two-stage login, 2FA verification & passkey security views + Vitest | `not fed` |
| `U2` | `U2-C10` | Frontend admin departments, multi-tier users & RBAC screens + Vitest | `not fed` |
| `U2` | `U2-C11` | First real Playwright QA E2E (login + Mailpit OTP) & bilingual U2 docs | `fed` |
| `U2.1` | `U2.1-C1` | Paginate, search & sort ALL admin lists (users, departments, roles) | `not fed` |
| `U2.1` | `U2.1-C2` | Authenticated sidebar shell, toast & confirm dialog primitives, 404 page | `not fed` |
| `U2.1` | `U2.1-C3` | Users list pagination + dedicated create/edit pages | `not fed` |
| `U2.1` | `U2.1-C4` | Departments, tier labels & roles pages + grouped RBAC matrix | `not fed` |
| `U2.1` | `U2.1-C5` | Refresh bilingual docs, API list standard & fresh-seed screenshots | `not fed` |
| `U3` | `U3-C1` | `request_types` & data-driven `workflow_steps` schema + `sqlc` codegen | `not fed` |
| `U3` | `U3-C2` | Unit 3 OpenAPI 3.1 contract & TypeScript schema sync | `not fed` |
| `U3` | `U3-C3` | Data-driven chain resolver & amount-threshold/`Q2=B` boundary unit tests | `not fed` |
| `U3` | `U3-C4` | Catalog PostgreSQL store & Echo v5 catalog/chain-preview handlers | `not fed` |
| `U3` | `U3-C5` | `testcontainers-go` catalog & amount-rule chain endpoint suite | `not fed` |
| `U3` | `U3-C6` | Admin request-type & structured chain-builder UI + Vitest | `not fed` |
| `U3` | `U3-C7` | Unit 3 bilingual schema/admin screen docs & AIDLC tracking | `not fed` |
| `U4` | `U4-C1` | `requests`, `step_instances`, `request_watchers` & `comments` schema + `sqlc` | `not fed` |
| `U4` | `U4-C2` | Unit 4 OpenAPI 3.1 contract & TypeScript schema sync | `not fed` |
| `U4` | `U4-C3` | Lifecycle state machine, `Q1=B` direct-resume & withdrawal domain + unit tests | `not fed` |
| `U4` | `U4-C4` | Department-chain, step-chain & watcher IDOR policy + matrix unit tests | `not fed` |
| `U4` | `U4-C5` | Transactional workflow store & Echo v5 lifecycle/queue/print handlers | `not fed` |
| `U4` | `U4-C6` | `testcontainers-go` lifecycle, withdrawal, race & IDOR endpoint suite | `not fed` |
| `U4` | `U4-C7` | QA journey registrations `P1`–`P7` & `P10` + ledger cleaners | `not fed` |
| `U4` | `U4-C8` | Unit 4 bilingual architecture/schema docs & AIDLC tracking | `not fed` |
| `U4B` | `U4B-C1` | Post-`U4` consolidated bilingual `docs/en/` & `docs/jp/` folder pack PR | `not fed` |
| `U5` | `U5-C1` | Elapsed wait-time formatter, glyph status badges & navigation shell | `not fed` |
| `U5` | `U5-C2` | Vitest specs for wait-time crossover, status glyphs & 10-rune modal guard | `not fed` |
| `U5` | `U5-C3` | Oldest-first Pending-Approvals Dashboard (`/`) | `not fed` |
| `U5` | `U5-C4` | Scoped request lists (My / Shared CC / Dept) & compose/resubmit form | `not fed` |
| `U5` | `U5-C5` | Multi-cycle timeline, comments, withdrawal UI & decided A4 print view | `not fed` |
| `U5` | `U5-C6` | Core persona Playwright E2E suite across `P1`–`P7` & `P10` on `ringi-qa` | `not fed` |
| `U5` | `U5-C7` | Unit 5 bilingual user screen design docs & AIDLC tracking | `not fed` |
| `U6` | `U6-C1` | `delegations`, proxy attribution & `notifications` schema + `sqlc` codegen | `not fed` |
| `U6` | `U6-C2` | Unit 6 OpenAPI 3.1 contract & TypeScript schema sync | `not fed` |
| `U6` | `U6-C3` | Delegation window, proxy conflict guards & boundary unit tests | `not fed` |
| `U6` | `U6-C4` | Notification fan-out & `testing/synctest` stale-step reminder worker | `not fed` |
| `U6` | `U6-C5` | Delegation/notification store, Echo handlers & QA journeys `P8`–`P9` | `not fed` |
| `U6` | `U6-C6` | `testcontainers-go` delegation, notification IDOR & `P8`–`P9` endpoint suite | `not fed` |
| `U6` | `U6-C7` | Frontend delegation settings & persistent navbar notification drawer + Vitest | `not fed` |
| `U6` | `U6-C8` | Playwright QA E2E for proxy approval (`P8`), stale reminders (`P9`) & notifications | `not fed` |
| `U6` | `U6-C9` | Unit 6 bilingual architecture/schema/screen docs & AIDLC tracking | `not fed` |
| `U7` | `U7-C1` | Audit explorer indexes & operational dashboard `sqlc` queries | `not fed` |
| `U7` | `U7-C2` | Unit 7 OpenAPI 3.1 contract & TypeScript schema sync | `not fed` |
| `U7` | `U7-C3` | Audit CSV formula-injection sanitizer, embedded docs reader & unit tests | `not fed` |
| `U7` | `U7-C4` | Audit explorer, streaming CSV, ops commands & `/admin/docs` store + handlers | `not fed` |
| `U7` | `U7-C5` | `testcontainers-go` audit explorer, streaming CSV (`US-22`) & ops endpoint suite | `not fed` |
| `U7` | `U7-C6` | Frontend `/admin` ops dashboard, audit explorer, dev-tools & `/admin/docs` + Vitest | `not fed` |
| `U7` | `U7-C7` | Playwright QA E2E for ops triage, audit explorer, dev-tools & `/admin/docs` | `not fed` |
| `U7` | `U7-C8` | Unit 7 bilingual schema/admin screen docs & AIDLC tracking | `not fed` |
| `U8` | `U8-C1` | Strict 3-layer CSS token & `tabular-nums` sweep across all views | `not fed` |
| `U8` | `U8-C2` | Complete `ja`/`en` copy, empty/loading/error states & placeholder parity tests | `not fed` |
| `U8` | `U8-C3` | WCAG AA contrast, keyboard focus & non-colour status Vitest audit | `not fed` |
| `U8` | `U8-C4` | Playwright `JA`/`EN` locale-switching & responsive/keyboard regression spec | `not fed` |
| `U8` | `U8-C5` | Unit 8 bilingual screen docs alignment & AIDLC tracking | `not fed` |
| `U9` | `U9-C1` | Full route security audit & cross-department IDOR matrix suite | `not fed` |
| `U9` | `U9-C2` | Concurrent step-transition race (`FOR UPDATE`) suite & CSV/comment fuzz targets | `not fed` |
| `U9` | `U9-C3` | Request-ID log correlation, `pgx` tracer hooks & Prometheus RED metrics | `not fed` |
| `U9` | `U9-C4` | Multi-department `US-23` demo seed preset over unified journey engine | `not fed` |
| `U9` | `U9-C5` | Complete parallel Playwright persona E2E matrix & full `make test-all` CI gate | `not fed` |
| `U9` | `U9-C6` | Unit 9 bilingual security, observability & demo-seed operations docs | `not fed` |
| `U10` | `U10-C1` | Final bilingual `docs/en/` & `docs/jp/` accuracy reconciliation | `not fed` |
| `U10` | `U10-C2` | Evolve planning READMEs into bilingual product docs with skill attribution | `not fed` |
| `U10` | `U10-C3` | Author `v1.0.0` `CHANGELOG.md` covering `U0`–`U10` & `ADR-001`–`ADR-020` | `not fed` |
| `U10` | `U10-C4` | Final AIDLC close-out audit & v1 execution state completion | `not fed` |
