# AI-DLC Audit Trail — Ringi

## 2026-12-07T18:38:03+09:00 — Project Kickoff & Environment Verification
- **Request**: Build **Ringi** （稟議システム） in Go + Vue 3 as a full AIDLC project starting with Section 0.5 Bootstrap on `main`, followed immediately by Unit 0 Inception on a feature branch + PR, stopping hard at Gate 0 for author story review.
- **Environment**:
  - `go version go1.27.0 darwin/arm64` (satisfies Go 1.25+ baseline)
  - `node v26.5.0`, `git 2.54.0`, `docker 29.6.1`
- **Skill Reference Check**:
  - Inspected `spiderb59/go-agent-skills` (`docs/decisions.md` `D1`–`D10` and `skills/*/SKILL.md`) so Inception architecture and data model conform to house rules from day zero.

## 2026-12-07T18:50:00+09:00 — Section 0.5 Bootstrap Completed (`main`)
- Verified `https://github.com/spiderb59/Ringi` exists as a public empty repository.
- Committed `LICENSE` (MIT, Copyright 2026 Shital Mainali) and `.gitignore` (Go + Node) on `main` (`7aa7f72`).
- Added bilingual planning `README.md` and `README.ja.md` (`124ada5`), pushed to `origin/main`, and verified on GitHub. `main` is permanently locked against direct commits.

## 2026-12-07T19:07:00+09:00 — Unit 0 Inception Pack Authored, Refined with Author & Locked at Gate 0 (`unit/0-inception`)
- Pulled `origin/main` and checked out `unit/0-inception`.
- Incorporated live author inception requirements across all artifacts:
  1. **Multi-Department & Multi-Head Classification**: Multiple departments (`Product`, `Sales`, `Customer Service`, `Finance & Admin`, `Internal Audit`), multiple Department Heads across and within departments, and mandatory department-wise user classification (`department_id` + `department_tier`: `employee` / `manager` / `department_head` + optional same-department `reports_to_id`).
  2. **Mandatory 2FA Login**: Two-stage sign-in supporting **Email OTP** (delivered over SMTP to **Mailpit** locally) and **Passkeys (WebAuthn / FIDO2)** configurable from the user's/admin's own Account Security page.
  3. **Managed RBAC & Department-Chain IDOR**: Database-managed RBAC (`roles`, `permissions`, `role_permissions`, `user_roles`) + strict **Department-Chain & Workflow-Chain IDOR** (`employee < manager < department_head` inside `request.department_id` only; cross-department / peer / subordinate / draft probes return `404 Not Found`).
  4. **Proper Substantive Rejection & Return Comments**: Rejecting （却下） and Returning （差し戻し） enforce a proper meaningful written explanation (`>= 10` trimmed characters).
  5. **Persistent Navbar Notification Bar**: Live unread count and notification stream in the top navbar for **each and every update** (`step_assigned`, `request_resubmitted`, `step_progressed`, `request_approved`, `request_returned`, `request_rejected`, `comment_added`, `delegation_updated`, `stale_reminder`).
  6. **Actionable System Manager Operational Dashboard**: `/admin` designed as an operational command center (stalled/blocked triage with inline emergency delegation & reminder sweep triggers, org/chain readiness diagnostics with 1-click fixes, departmental flow matrix, 2FA/Passkey/session controls, and live governance stream) rather than a passive metric viewer.
  7. **Watchers / CC （参考共有）, Decided 稟議書 Print View & Audit CSV Export**: Added read-only Watchers/CC (`request_watchers` + `Shared with Me` tab + IDOR/navbar-notification/audit integration), formal A4 `@media print` 稟議書 sheet (`/requests/:id/print`) with 決裁欄 stamp grid for decided (`approved`/`rejected`) requests, and streaming Audit CSV Export (`GET /api/v1/admin/audit-events/export.csv` with UTF-8 BOM, CSV formula-injection sanitisation, and self-audited `audit.exported_csv` event).
  8. **Contract-First Per-Unit REST API Design & Docker Swagger UI (`api-design.md`)**: Authored `aidlc-docs/inception/api-design.md` defining dedicated `GET` / `POST` / `PUT` / `DELETE` endpoints per resource across Units 1–7 (`audit_events` strictly `GET`-only), added `swagger-ui` (`:8081`) to the Docker Compose specification mounting `api/openapi.yaml` live, and wired per-unit OpenAPI + `openapi-typescript` deliverables into `unit-of-work.md` and `NFR-7`.
  9. **Standing Bilingual Design & Diagram Docs Rule (`docs/en/` & `docs/jp/` + `/admin/docs`)**: Added Process Discipline Rule #7 requiring every unit to create/update bilingual (`docs/en` & `docs/jp`) Architectural Diagrams (local + production topology & flows), Database Schema Diagrams (updated per migration), and Screen Design Documents (both User and Admin sides), embedded via `//go:embed` and accessible read-only inside the Admin Panel (`/admin/docs`).
  10. **Standing TDD (`Red → Green → Refactor`) & Edge-Case Unit Testing Rule**: Added Process Discipline Rule #8, per-unit failing-test & boundary edge-case outlines across `U1`–`U9` in `unit-of-work.md`, `NFR-9` in `requirements.md`, and `ADR-013` in `decisions.md`.
  11. **Applicant Withdrawal （取り下げ） Amendment (`unit/0-inception`)**: Added `US-13B`, `requirements.md` `withdrawn` terminal state rule, `ADR-014`, `components.md` enums/audit/notification updates, `unit-of-work.md` U4 `Withdraw` scope & edge-case tests, and `POST /api/v1/requests/{requestId}/withdraw` in `api-design.md`.

## 2026-12-07T19:57:00+09:00 — Gate 0 Approved & Unit 1 Scaffold Completed (`unit/1-scaffold`)
- Pulled `origin/main` (with Unit 0 PR merged) and created `unit/1-scaffold`.
- Installed all 20 Go skills (`spiderb59/go-agent-skills`) and 5 frontend skills (`design-system`, `ui-ux-pro-max`, `design`, `brand`, `ui-styling` from `spiderb59/kafal-kids`) into `.agents/skills/`.
- Built Unit 1 walking skeleton via TDD (`go vet ./...`, `go test -race ./...`, `vitest run`, `vue-tsc --noEmit`, `vite build` all passing):
  - `cmd/ringi/main.go`, `internal/config`, `internal/store`, `internal/httpapi` (Echo v5 + `//go:embed` SPA + `/healthz` + `/readyz` + `/api/v1/meta`).
  - `migrations/00001_init_system_meta.sql` + `sqlc.yaml` v2 + `api/openapi.yaml` + `web/src/api/schema.d.ts`.
  - `web/` Vue 3 + Vite + `vue-i18n` (`ja` default, `en` secondary) + 3-tier CSS tokens (`paper`, `ink`, `pine`, `moss`, `vermillion`, `sand`).
  - `Dockerfile`, `compose.yaml` (`app :8080`, `postgres :5434`, `mailpit :8025/:1025`, `swagger-ui :8081`), `Makefile`, `.golangci.yml`, `.github/workflows/ci.yml`.
  - Bilingual `docs/en/` and `docs/jp/` foundation.
- **2026-12-08T06:21:00+09:00 — Unit 1 Skill-Compliance Audit**:
  - Audited `unit/1-scaffold` line-by-line against all installed skills and ran mechanical checkers (`check_go_version.py`, `check_ctx.py`, `validate-tokens.cjs`).
  - Synchronized Go 1.26 across `go.mod`, `Dockerfile`, and `ci.yml` (`go-version-file: go.mod`); aligned `.golangci.yml` to the exact curated 11-linter v2 set; enforced `recover -> request-id -> logging -> timeout` + 1 MiB `BodyLimit` + dev-only `:8081` Swagger CORS in Echo v5 (`echo.StatusCode(err)` mapping); wired `pgxpool.ParseConfig` pool sizing (`MaxConns`, `MaxConnLifetime`) and `-X main.version` stamping in `cmd/ringi/main.go`; upgraded `web/src/styles/tokens.css` to a full 3-layer (`primitive -> semantic -> component`) token architecture (`validate-tokens.cjs`: 0 violations) and wired OpenAPI-typed `fetchSystemMeta()` into `App.vue`.
- Recorded author's answers in `aidlc-docs/inception/inception-questions.md`: **`Q1=B`** (direct resume at returning step unless amount edit changed chain structure), **`Q2=B`** (strict ban on resolving steps to `applicant_id`), **`Q3=A`** (3 built-in org role targets + named users), **`Q4=B`** (`:8080` App, `:5434` Postgres, Mailpit `:8025`/`:1025`).
- **Status**: Opening Unit 0 Pull Request (`unit/0-inception` → `main`) and **stopping hard at Gate 0**. Zero scaffolding or application code written. Awaiting author PR review and merge.

## 2026-12-08 — Unit 1 + QA Foundation (`U1-QA`) on `unit/1-scaffold`
- **Action**: Implemented Unit 1 walking skeleton (commit `c0715fc`) followed by QA Foundation (`U1-QA`, separate commit on `unit/1-scaffold`) locking the six QA decisions (`ADR-015`–`ADR-020`).
- **Verification**:
  - Confirmed `migrations/00002_qa_foundation.sql` defines `audit_events` with FK-free UUID snapshot columns (`actor_id`, `subject_id`, `target_id`) and `trg_audit_events_append_only` (`SQLSTATE 55000`), ensuring `testdata_batches`/`testdata_records` cleanup never violates the append-only trigger.
  - Verified `make test-unit` (`go test -short -race ./...` + `vitest run`), `make test-endpoint` (`testcontainers-go` `postgres:17-alpine` OpenAPI contract + batch ledger cleanup), `make check-skills` (`gofmt`, `check_go_version.py`, `check_ctx.py`, `validate-tokens.cjs`), `go vet ./...`, frontend `vue-tsc` + `vite build`, and `diff` parity between `docs/en/` and `docs/jp/`.
  - Verified simultaneous Dev (`:8080`, `APP_ENV=development`, `TESTDATA_ENABLED=off` → `404` on `/api/v1/admin/dev-tools/testdata/*`) and QA (`:8090`, `APP_ENV=qa`, `TESTDATA_ENABLED=on`, `/api/openapi.yaml`) against isolated Docker PostgreSQL (`:5434` vs `:5435`) and Mailpit (`:8025` vs `:8026`) instances, CLI `app:generate-test-data --all` waiting for async job completion, `make fe-qa` / `make fe-dev` proxy switching, and Playwright E2E smoke (`web/e2e/smoke.spec.ts` asserting vermillion `QA ENVIRONMENT` banner and `(QA)` title suffix).
  - Note: Docker image build for `app` could not pull `node:22-alpine` / `golang:1.26-alpine` on this network due to an external registry TLS proxy certificate (`auth.docker.io`), so live Dev/QA verification ran the compiled host binary against the Dockerized Postgres + Mailpit containers (`compose.yaml` + `compose.qa.yaml`).

## 2026-12-13 — Unit 2 (`unit/2-auth-2fa-users-rbac`) Step 0 Skills Audit & Chunk `U2-C1`
- **Step 0 — Governing Skills Audit**: Audited `.agents/skills/` (25 vendored directories) against Unit 2's 14 governing skills (`go-migrations-goose`, `go-sqlc-workflow`, `go-pgx-deep`, `go-security`, `go-error-handling`, `go-context`, `go-interfaces-and-design`, `go-echo`, `go-testing`, `go-postgres-testing`, `go-vue-spa-integration`, `design-system`, `ui-styling`, `ui-ux-pro-max`). **Result: 14/14 already present, 0 missing** — no `chore(skills)` commit manufactured per installment rules.
- **Chunk `U2-C1` — Org, User, RBAC & Auth Schema + `sqlc` Codegen**:
  - Added `migrations/00003_auth_org_rbac.sql` (`departments`, `users`, `roles`, `permissions`, `role_permissions`, `user_roles`, `webauthn_credentials`, `auth_challenges`, `sessions`) with circular leader FKs broken via `ALTER TABLE`, case-insensitive email uniqueness (`uq_users_email_lower`), `BIGINT` `sign_count`, SHA-256 `token_hash`/`otp_hash` digests, and clean `-- +goose Down`.
  - Added typed `sqlc` queries in `internal/store/queries/{org,users,rbac,auth}.sql` and regenerated `internal/store/dbgen/*` via `make sqlc`.
  - Verified `00003_auth_org_rbac.sql` up (15 tables) → down (6 tables) → up (15 tables) cleanly on `postgres:17-alpine` via `goose v3.30.2`.
- **Chunk `U2-C2` — OpenAPI 3.1 Contract & TypeScript Schema Sync**:
  - Expanded `api/openapi.yaml` (`0.2.0`) with all 35 Unit 2 endpoints from `api-design.md` §2.1–2.5 (43 total operations across 33 paths), documenting `sessionCookie` (`ringi_session`), `preAuthCookie` (`ringi_2fa_pending`), and `csrfHeader` (`X-CSRF-Token`) security schemes and reusable error responses (`401`/`403`/`404`/`409`/`422`/`429`).
  - Regenerated `web/src/api/schema.d.ts` via `make gen-api` (`openapi-typescript 7.13.0`); verified `211` `$ref` pointers (`0` broken), zero sensitive hash/ceremony fields exposed, and `csrf_token` returned exclusively on `AuthMeResponse` (`GET /api/v1/auth/me`).
- **Chunk `U2-C3` — Org Hierarchy & Managed RBAC Domain Service + Unit Tests**:
  - Added pure domain package `internal/org` (`org.go`, `rbac.go`, `org_test.go`) with zero DB/HTTP coupling: typed `Tier` constants (`employee < manager < department_head`) with `Valid()`, `Rank()`, `IsAbove()`, renamable bilingual `TierLabel` (`DefaultTierLabels`, `ResolveTierLabels`), closed 16-code `Permission` catalog, `ValidateReportsTo` (self-report, missing/inactive/cross-department manager, tier order, cycle detection via 1-method `ParentLookup`), `ValidatePrimaryLeader`, `ValidateDeleteDepartment`, `ValidateDeleteRole`, `ValidateRenameRoleCode`, `ValidatePermissions`, and `ValidateLastActiveAdmin`.
  - Verified TDD `Red → Green` with `go test -race -v ./internal/org/...` and grep confirming zero raw tier or permission-code literals outside the constant blocks.
- **Phase A Audit of `U2-C1`..`U2-C3` (`b6b292a`)**:
  - Audited `00003_auth_org_rbac.sql`, `internal/store/queries/{org,users,rbac,auth}.sql`, `api/openapi.yaml` + `schema.d.ts`, and `internal/org/*` against governing skills, ADR-003/ADR-004, and `api-design.md` §2.1–2.5.
  - Found and fixed 1 catalog violation in dedicated commit `b6b292a`: `ListUsersFiltered` in `internal/store/queries/users.sql` omitted the optional `role_code` filter required by `GET /api/v1/admin/users?role=...`; regenerated `internal/store/dbgen/users.sql.go` via `make sqlc` and passed `make lint`.
- **Chunk `U2-C4` — Password (`argon2id`), Email OTP & Session Domain + Unit Tests**:
  - Added pure domain package `internal/auth` (`password.go`, `otp.go`, `session.go`, `mailer.go`, `auth_test.go`) with zero DB/HTTP/SMTP coupling and injected `Clock`: OWASP `argon2id` PHC hashing (`64 MiB`, `t=2`, `p=1`, `16B` salt, `32B` key, constant-time verify, malformed-hash rejection), closed `ChallengeKind` and `AuthMethod` constants, distinct redacted `PreAuthToken` (`r2fa_`) vs `SessionToken` (`rses_`) types with domain-separated SHA-256 digests, 6-digit Email OTP (`5m` exact TTL, `5`-attempt lockout, single-use replay rejection, `60s` resend cooldown + hash rotation), 256-bit CSRF synchronizer helpers, and 1-method `OTPMailer` interface.
  - Verified TDD `Red → Green` with `go test -short -race -v ./internal/auth/...`, zero raw closed-set literals outside constant blocks, and `make lint`.
- **Chunk `U2-C5` — WebAuthn Passkey Domain Service + Edge-Case Unit Tests**:
  - Added `github.com/go-webauthn/webauthn v0.18.2` (and promoted `golang.org/x/crypto v0.58.0` to direct require via `go mod tidy`).
  - Added `internal/auth/passkey.go` and `internal/auth/passkey_test.go` implementing pure WebAuthn registration and 2FA login ceremonies (`PasskeyService` with injected RP config & `Clock`, UV=`required`, ResidentKey=`preferred`, Attestation=`none`), strict `ValidateSignCount` (`0->0` & `new > stored`, rejecting `5->5`/`5->4` as `ErrPasskeyCloned`), W3C L3 `ValidateBackupFlags` (`BE` immutability + `BS=1 && BE=0` ban), and non-enumerating `CheckPasskeyOwner` (`ErrPasskeyNotFound` → `404`).
  - Verified with virtual P-256 authenticator tests (wrong origin, wrong RP ID, cloned sign counts, backup-flag flips, expired/replayed challenges, cross-user IDOR), zero `go mod tidy` diff, zero raw closed-set literals, and `make lint` (`golangci-lint@v2.15.0`: `0 issues.`).
- **Chunk `U2-C6` — PostgreSQL Auth/Org/RBAC Store Adapters, Seeding & Ledger Cleaners**:
  - Extended `internal/store/queries/{system_meta,auth,org,users,rbac,testdata}.sql` (including atomic `UpdateWebAuthnCredentialOnLogin` persisting `sign_count`, `backup_state`, and `last_used_at` under `((sign_count = 0 AND $2 = 0) OR sign_count < $2)`, batch role/passkey/member count queries avoiding N+1, `system_meta` upsert/delete for `org.tier_labels`, and `sqlc`-backed batch cleanup deletes) and regenerated `internal/store/dbgen/*` via `make sqlc` (zero diff).
  - Implemented `internal/store/auth_store.go` (`AuthStore`), `internal/store/org_store.go` (`OrgStore` + `DepartmentHierarchySnapshot` implementing `org.ParentLookup` without stored `context.Context`, idempotent `SeedRBAC` for the 16 closed permissions and 5 built-in system roles, `system_meta` tier-label overrides, atomic session revocation on user deactivation, and `pgconn.PgError` → domain sentinel translation), `internal/store/testdata_store.go` (`user` → `role` → `department` children-first ledger cleaners), and TDD unit tests in `internal/store/auth_org_store_test.go`.
  - Verified `make sqlc` zero diff, `go build ./...`, `make test-unit`, and `make lint` (`golangci-lint@v2.15.0`: `0 issues.`).
- **Chunk `U2-C7` — Echo v5 Auth, Cookie/CSRF, Org & RBAC HTTP Handlers**:
  - Added `internal/httpapi/csrf.go` (`SessionAuthenticator` resolving `httpOnly`, `SameSite=Lax` `ringi_session` cookies while rejecting `r2fa_` pre-auth tokens by construction; `requireCSRFMiddleware` enforcing constant-time `X-CSRF-Token` verification with `403` on mutating requests; `requirePermissionMiddleware` enforcing granular RBAC `403`).
  - Added `internal/httpapi/auth_handlers.go` and `internal/httpapi/org_rbac_handlers.go`, and updated `internal/httpapi/server.go` exposing all 35 Unit 2 OpenAPI operations across §2.1–2.5 with centralized `mapDomainError` status/envelope mapping (`401`/`403`/`404`/`409`/`422`/`429`), constant-time non-enumerating login (`auth.login_failed`, `auth.challenge_issued`, `auth.2fa_failed`, `auth.otp_resent`), Email OTP fallback preservation alongside WebAuthn 2FA, and cross-user Passkey IDOR `404`.
  - Updated `cmd/ringi/main.go` to run idempotent `orgStore.SeedRBAC` at startup after `store.MigrateUp`, wire `storeAuthAdapter` / `storeOrgAdapter`, `PasskeyService`, and context-aware `smtpOTPMailer` targeting Mailpit.
  - Verified TDD `Red → Green` in `internal/httpapi/auth_handlers_test.go` (`go test -short -race ./internal/httpapi/...`) and `make lint` (`golangci-lint@v2.15.0`: `0 issues.`).

## 2026-12-14..2026-12-20 — Unit 2 (`unit/2-auth-2fa-users-rbac`) Skills Re-Vendor (`v1.1.0` / `v1.2.1`) & Separation-of-Concerns Refactor (`R1a`..`R2`)
- **Skills Re-Vendors**:
  - `96b6de6`: Re-vendored `go-style-and-naming` and `go-interfaces-and-design` from `spiderb59/go-agent-skills` `v1.1.0` (closed-set enums, blank identifier, type switches, earned-only generics); `make lint` passed.
  - `5453331`: Re-vendored `spiderb59/go-agent-skills` `v1.2.1` adding separation-of-concerns rules (`go-project-layout` Rules 5/6/7: dependency direction toward domain, one concern per file without `"and"`, thin `main`; `go-interfaces-and-design` Rules 8/9: parse-call-respond handlers, concrete domain services, consumer-sized interfaces; `go-http-production` Rule 6 pointer); `make lint` passed.
- **Pre-Refactor Clock Fix (`0ec5e65`)**:
  - Enforced WebAuthn Passkey challenge expiry solely via injected `Clock` (`validateChallengeState`) rather than `go-webauthn`'s wall-clock `Timeouts.*.Enforce: true`; `make lint` passed.
- **Step `R1a` — Dependency Inversion & Domain Services (`09ae115`, `f6d3db5`)**:
  - Added characterization suite `internal/httpapi/characterize_r1a_test.go` (`09ae115`) locking route table dump (`50` dev / `54` QA routes), 43-route live auth/CSRF/RBAC middleware probes, audit payloads, cookie attributes, and golden JSON response/error shapes.
  - Inverted all `store -> httpapi` dependencies into `internal/config` (`MetaInfo`), `internal/testgen` (`GenerateTestdata*`, `Testdata*View`, `ValidationError`), `internal/auth` (`Principal`, `AuditEntry`, `UserRecord`, `AuthenticatedProfile`, auth sentinels), and `internal/org` (org models/inputs, org sentinels), and relocated `endpoint_postgres_test.go` to `internal/endpoint/` (`0` `httpapi` references in `internal/store`, tests included).
  - Extracted concrete `*auth.Service` (`internal/auth`) and `*org.Service` (`internal/org`) with concern-split 1–3 method domain store interfaces; deleted `AuthBackend` (23 methods), `OrgBackend` (19 methods), `storeAuthAdapter`, `storeOrgAdapter`, and `mapStoreErr`; narrowed `httpapi.Handler` to 1–3 method consumer interfaces. Verified `make lint` (`0 issues.`) and full Docker Postgres 17 suite (`217` → `227` `--- PASS` lines, `0` dropped assertions).
- **Step `R1b` — `internal/httpapi` Handler & Test Splits (`e69337f`)**:
  - Pure-move split of `auth_handlers.go`, `org_rbac_handlers.go`, and `auth_handlers_test.go` by flow into one-concern files (`handler.go`, `routes.go`, `dto.go`, `helpers.go`, `auth_{login,otp,passkey,me}.go`, `org_{departments,users,roles}.go`, `helpers_test.go`, `auth_{login,otp,passkey,me}_test.go`, `csrf_test.go`, `org_rbac_test.go`). Verified `make lint` (`0 issues.`) and full Docker suite (`227` `--- PASS` lines unchanged).
- **Step `R1b-2` — `internal/auth/service*` & `internal/httpapi` Characterization Harness Splits (`ef5b50d`)**:
  - Pure-move split of `internal/auth/service.go` (`service.go`, `service_{ports,login,otp,session,passkey,account,helpers}.go`), `internal/auth/service_test.go` (`service_stubs_test.go`, `service_{login,otp,session,passkey}_test.go`), and `internal/httpapi/characterize_harness_test.go` (`characterize_{memstore,server,webauthn}_test.go`).
  - Proven via `godecls_diff.py` (`PURE MOVE (205 declarations)` in `internal/auth`, `PURE MOVE (331 declarations)` in `internal/httpapi`), `comm -3` empty diff on all `227` full-suite `--- PASS` lines, shuffled short test pass, and `make lint` (`0 issues.`).
- **Step `R1c` — Thin `cmd/ringi/main.go` (`af46c77`, user approval: `"update audit.md and and aidlc state and continue wwth r1c"`)**:
  - Pure-move split of `cmd/ringi/main.go` (`452` → `53` lines) into `main.go`, `pool.go` (`26`), `migrate.go` (`28`), `serve.go` (`163`), `mailer.go` (`110`), and `testdata.go` (`129`), preceded by AIDLC tracking sync (`f1a4610`).
  - Proven via `godecls_diff.py` (`PURE MOVE (13 declarations)`), zero diff across 10 safe CLI invocations, `227` full-suite `--- PASS` lines, and `make lint` (`0 issues.`).
- **Step `R2` — `internal/store` File Splits by Concern (`e29d837`, user approval: `"GO"`)**:
  - Pure-move split of `auth_store.go`, `org_store.go`, and `auth_org_store_test.go` into 27 single-concern files (`auth_store.go`, `org_store.go`, `store_{queries,audit,errors,pgtype,login,account,otp,passkey,session,rbac_seed,tier_labels,departments,users,roles}.go`, `store_fake_db{,_org,_auth}_test.go`, `store_{rbac_seed,tier_labels,departments,users,session,passkey,errors}_test.go`, `testdata_store_test.go`), keeping `store.go`, `testdata_store.go`, `queries/*.sql`, `dbgen/*`, and all transaction boundaries untouched.
  - Proven via `godecls_diff.py` (`PURE MOVE (237 declarations)`), shuffled store unit tests (`0.459s`), `227` full-suite `--- PASS` lines (`comm` diff empty), and `make lint` (`0 issues.`).

## 2026-12-20T10:11+09:00 — AI-DLC Rule Amendments Adopted & Enforced Before `U2-C8` (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"AI-DLC rule amendments (approved by Shital, 20 Dec 2026)"* (`2026-12-20T10:10:41+09:00`).
- **Commits & Verification**:
  1. `820d547` (`chore(process): adopt 2026-12-20 AI-DLC rule amendments and depguard import boundaries`): Codified all 7 amendments (Step Report Gate, Known Failures Register, Race Detector Scope, Retried Commands, Import Boundaries in CI, Identifier Naming, Entrypoint Smoke Test) + confirmed conventions in `.agents/rules/ringi-process.md`, and enabled `depguard` in `.golangci.yml` enforcing `store`, `auth`/`org`, `httpapi`, and `config`/`testgen` import boundaries in both local `make lint`/pre-push and GitHub Actions CI (`golangci-lint-action@v7`). Proven with deliberate forbidden-import probe files (`net/http` in `internal/auth`, `internal/httpapi` in `internal/store`) rejected by `depguard` before removal; `make lint` passed (`0 issues.`).
  2. `cf3f796` (`chore(naming): remove unit and refactor-step prefixes from Go identifiers`): Renamed `unit2Queries` → `storeQueries`, `unit2TxFunc` → `storeTxFunc`, `translateUnit2Error` → `translateConstraintError`, `registerUnit2Cleaners` → `registerOrgCleaners`, `fakeUnit2DB` → `fakeStoreDB`, `newFakeUnit2DB` → `newFakeStoreDB`, `newTestUnit2Stores` → `newTestStores`, `TestTranslateUnit2Error_ConstraintMapping` → `TestTranslateConstraintError_ConstraintMapping`, `TestTestdataCoordinator_RegistersUnit2CleanersChildrenFirst` → `TestTestdataCoordinator_RegistersOrgCleanersChildrenFirst`, and `internal/httpapi/characterize_r1a_test.go` → `internal/httpapi/characterize_test.go` (`0` remaining unit/refactor-step identifiers across `cmd/`, `internal/`, and `web/`); `make lint` passed (`0 issues.`).
  3. `0f2f365` (`test(cmd): add real-Postgres migrate and serve entrypoint smoke test`) + `5eb7be6` (`fix(lint): place context.Context first in waitForReadyz test helper`): Added `cmd/ringi/smoke_postgres_test.go` (`TestEntrypointSmoke_MigrateServeAndQASystemMeta`) compiling the `ringi` binary with `-ldflags="-X main.version=0.2.0-smoke"`, running `ringi migrate` and `ringi serve` (`APP_ENV=qa`, `TESTDATA_ENABLED=on`) against a real Docker `postgres:17-alpine` `testcontainers-go` database, verifying `GET /readyz` (`200`), `GET /api/v1/meta` (`200`, `version: "0.2.0-smoke"`, `environment: "qa"`, `product_name: "Ringi"`, `default_locale: "ja"`), and `SIGTERM` graceful drain (`exit 0`). Verified `make lint` (`0 issues.`) and full `-race` suite (`go test -race -count=1 -v ./...`: `228` `--- PASS` lines, `0` skipped, and only the single registered Known Failure `TestOpenAPIEndpointChecklistAndQAWorkflow`).

## 2026-12-21T12:22+09:00 — `httpapi.NewHandler` Narrow `HandlerDeps` Constructor Refactor (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — replace grouped NewHandler interfaces (one commit, then STOP)"* (`2026-12-21T12:22:30+09:00`).
- **Action**:
  - Deleted grouped `AuthSingleCallStore` (5 embedded interfaces / 7 methods) and `OrgSingleCallStore` (9 embedded interfaces / 17 methods) from `internal/httpapi/handler.go`.
  - Replaced `NewHandler(authSvc, authStore, orgSvc, orgStore)` with `NewHandler(deps HandlerDeps) *Handler`, where every field on `HandlerDeps` is a narrow 1–3 method consumer-side interface matching `Handler`'s unchanged narrow fields (`go-interfaces-and-design` Rules 1, 8, 9), shifting all fan-out from `*auth.Service`, `*org.Service`, `*store.AuthStore`, and `*store.OrgStore` to the composition root.
  - Updated `cmd/ringi/serve.go`, `internal/httpapi/characterize_server_test.go`, and all 6 handler unit-test suites (`auth_{login,otp,passkey,me}_test.go`, `csrf_test.go`, `org_rbac_test.go`) to invoke `httpapi.NewHandler(httpapi.HandlerDeps{...})` without widening any test stub.
- **Verification**:
  - `grep -rn "AuthSingleCallStore\|OrgSingleCallStore" --include="*.go" .` → `0` matches.
  - `go test -race -count=1 -v ./...` → `228` `--- PASS` lines (identical before and after; `comm -3` diff empty; only the single registered Known Failure `TestOpenAPIEndpointChecklistAndQAWorkflow`).
  - `make lint` → `0 issues.`

## 2026-12-21T13:18+09:00 — Fail-Fast `httpapi.HandlerDeps.Validate()` Startup Check (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — HandlerDeps.Validate() nil-dependency check (one commit, then STOP)"* (`2026-12-21T13:18:17+09:00`).
- **Action**:
  - Added `func (d HandlerDeps) Validate() error` in `internal/httpapi/handler.go` collecting every nil dependency field (including typed-nil pointers wrapped in interface values) into a single descriptive error (`missing required handler dependencies: ...`), while keeping `NewHandler` permissive for partial-deps unit tests.
  - Invoked `handlerDeps.Validate()` solely at the composition root in `runServe` (`cmd/ringi/serve.go`) so `ringi serve` fails fast before serving HTTP traffic if any handler dependency is unwired.
  - Added table-driven TDD unit test `TestHandlerDeps_Validate` in `internal/httpapi/handler_test.go` covering fully-populated deps, each of the 21 `HandlerDeps` fields nil in turn (enforcing `len(cases) == reflect.TypeFor[httpapi.HandlerDeps]().NumField()`), typed-nil pointer rejection, and multi-field / all-field nil aggregation.
- **Verification**:
  - `grep` proof confirms `runServe` (`cmd/ringi/serve.go`) is the sole production caller of `HandlerDeps.Validate()`.
  - `go test -race -count=1 -v ./...` → `254` `--- PASS` lines (`228` previous + `26` new `TestHandlerDeps_Validate` test/subtests; `0` skipped; only the single registered Known Failure `TestOpenAPIEndpointChecklistAndQAWorkflow`).
  - `make lint` → `0 issues.`

## 2026-12-21T13:31+09:00 — CI Job Split & `golangci-lint` `v2.15.0` Version Pin (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — CI job split + golangci-lint version pin (one commit, then STOP)"* + follow-up specifying `lint` / `test` / `vulncheck` / `frontend` / `e2e` job split and `install-mode: goinstall` (`2026-12-21T13:29:48+09:00`, `2026-12-21T13:31:22+09:00`).
- **Action**:
  - Split the monolithic `verify` job in `.github/workflows/ci.yml` into 5 parallel independent jobs with zero `needs:` dependencies (`lint`, `test`, `vulncheck`, `frontend`, `e2e`), preserving triggers (`pull_request` / `push` on `main`), permissions, and every pre-existing check once.
  - Resolved the `golangci-lint` version disagreement between `Makefile` (`v2.15.0`) and `.github/workflows/ci.yml` (`version: latest`) by pinning `golangci/golangci-lint-action@v7` to `version: v2.15.0` with `install-mode: goinstall` and adding cross-referencing sync comments in `.github/workflows/ci.yml` and `Makefile`.
  - Left `TestOpenAPIEndpointChecklistAndQAWorkflow` unfiltered in `test` (registered Known Failure owned by `U2-C8`; `test` job is expected red until `U2-C8` lands). Note: GitHub branch-protection required checks on `main` must be updated manually from `verify` to `lint`, `test`, `vulncheck`, `frontend`, and `e2e`.
- **Verification**:
  - Local YAML syntax & structure validated via Ruby `Psych` (`YAML.safe_load`); `git diff` confirms `on:` block is unchanged.
  - `grep -rn "golangci-lint.*@latest\|version: latest" .github Makefile docs README*` → `0` matches; `.github/workflows/ci.yml` and `Makefile` both specify `v2.15.0`.
  - `make lint` → `0 issues.`

## 2026-12-21T14:55+09:00 — `U2-C8a` Endpoint Tests: Auth / Session / OTP / Passkey Operations (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Start now with TASK C8a only. Report, then wait for my \"continue\"."* (`2026-12-21T14:43:21+09:00`), then *"continue"* (`2026-12-21T14:51:29+09:00`).
- **Action** (test-only; zero production changes):
  - Added a shared real-Postgres full-stack harness (`internal/endpoint/harness_postgres_test.go`) wiring the real `auth.Service`, `org.Service`, `store.AuthStore`/`OrgStore`, `HandlerDeps.Validate()`, an adjustable injected clock, and a capturing OTP mailer; users and departments are seeded through the real `ProvisionUser` / `CreateDepartment` entry points.
  - Rewired `TestOpenAPIEndpointChecklistAndQAWorkflow` to the same stack (replacing the header-based `testRoleAuth` stub with real two-stage login + Email OTP + session cookie + CSRF for the admin dev-tools calls) and kept its existing coverage mechanism (`coveredOps` map vs. every path+verb in `api/openapi.yaml`); no parallel registry.
  - Covered 14 auth/session/OTP/passkey operations through that mechanism (`login`, `2fa/email/resend`, `2fa/email/verify`, `auth/me`, `me/preferences`, `me/passkeys` GET, `passkeys/begin`, `passkeys/finish`, `passkeys/{id}` PUT + DELETE, `2fa/passkey/begin`, `2fa/passkey/finish`, `me/password`, `auth/session` DELETE) with OpenAPI response-shape checks.
  - Added `TestAuthAndPasskeyEndpoints_SecurityNegatives`: unauthenticated 401 on 14 routes, pre-auth cookie isolation (pre-auth token and forged session cookie rejected on protected routes), missing/invalid/other-user CSRF 403 on 7 mutations, passkey cross-user IDOR 404 (never 403), wrong/expired/replayed OTP, resend cooldown 429, expired passkey registration challenge (422 per contract), wrong-origin and expired passkey login assertions 401.
- **Coverage**: `8/43` → `22/43` OpenAPI operations covered; checklist test now stops at an org/admin operation (C8b scope: 21 operations).
- **Verification**: `go test -race -count=1 -v ./...` → `260` `--- PASS` (was `254`; `+6` = new security-negatives test and 5 subtests), `0` skipped; only failure is the registered Known Failure `TestOpenAPIEndpointChecklistAndQAWorkflow`. `make lint` → `0 issues.`

## 2026-12-22T13:50+09:00 — `U2-C8b` Endpoint Tests: Org / Admin Operations; Known Failure Cleared (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"continue"* (`2026-12-21T14:57:20+09:00`, resumed `"continue"` `2026-12-22T13:49:52+09:00`) after the C8a report, under the gated C8a → C8b → C9 → C10 → C11 sequence.
- **Action** (test-only; zero production changes):
  - Added `internal/endpoint/org_admin_postgres_test.go`. `exerciseOrgAdminChecklist` covers the remaining 21 operations through the existing `coveredOps` checklist mechanism, against real PostgreSQL through the full HTTP stack, signed in as a real admin via login + Email OTP + CSRF: `GET /departments`, `GET /users/directory`, admin departments (list, create, get, update, delete), admin users (list+filters, create, get, update, deactivate, replace roles, revoke sessions, reset passkeys) and RBAC (permissions, roles list/create/get/update/delete). Includes live side-effect proofs (revoked session turns 401, deactivated user reports `is_active=false`, deleted department then 404).
  - `TestOrgAdminEndpoints_AuthorizationNegatives`: unauthenticated 401 on all 21 routes (route table asserted to be 21), authenticated-without-permission 403 on all 19 admin routes, lookup routes open to any authenticated user with no email/password/hash/token leakage in the directory, CSRF 403 on every admin mutation even for an admin (missing, forged, other-user token), unknown ids 404.
  - `TestOrgAdminEndpoints_ValidationHierarchyAndConflictRules`: 11 validation 422 cases; hierarchy and primary-leader rules rejected at the API boundary (equal-tier manager, cross-department manager, unknown manager, head reporting to employee, self-report, wrong-tier and wrong-department primary leaders, unknown leader) plus the valid-leader positive; 409 for duplicate department code / email / role code, system role delete, department in use, last active admin deactivation and last admin role removal.
- **Known Failures Register**: `TestOpenAPIEndpointChecklistAndQAWorkflow` removed from `aidlc-state.md`; it now passes with `OpenAPI checklist coverage: 43/43 operations covered`. The register is empty.
- **Verification**: `go test -race -count=1 -v ./...` → `292` `--- PASS` (was `260` with the checklist failing; `+32` = the checklist now passing, `+31` new test/subtest lines), `0` failures, `0` skipped. `make lint` → `0 issues.`

## 2026-12-22T14:12+09:00 — `U2-C9` Frontend Login, Mandatory 2FA & Account Passkey UI (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — U2-C9: frontend login, mandatory 2FA, account passkey UI (one commit, then STOP)"* (`2026-12-22T13:58:02+09:00`, resumed `"continue"` `2026-12-22T14:03:29+09:00`).
- **Action** (frontend only; zero Go changes):
  - Added runtime dependencies `pinia@^3.0.4` (`3.0.4`) and `vue-router@^4.6.5` (`4.6.5`), plus dev dependencies `@vue/test-utils@^2.6.0` (`2.6.0`) and `happy-dom@^21.0.4` (`21.0.4`) configured in `web/vitest.config.ts`.
  - Expanded `web/src/api/client.ts` with OpenAPI-typed auth & passkey client methods (`createApiClient`), same-origin `credentials: 'same-origin'`, in-memory `X-CSRF-Token` injection on mutating calls, `204` handling, and structured `ApiClientError` mapping.
  - Added native WebAuthn + Base64URL composable (`web/src/composables/useWebAuthn.ts`), focus helper (`web/src/composables/useFocusManagement.ts`), account security composable (`web/src/composables/useAccountSecurity.ts`), in-memory Pinia auth store (`web/src/stores/auth.ts`: `anonymous` / `preauth` / `authenticated` with reload recovery via `GET /api/v1/auth/me` and zero `localStorage`/`sessionStorage`/cookie writes), and guarded Vue Router (`web/src/router/index.ts`).
  - Built accessible token-styled `LoginView.vue`, `TwoFactorView.vue` (Email OTP with `inputmode="numeric"` + `autocomplete="one-time-code"` + resend, and Passkey 2FA mode switcher), and `AccountSecurityView.vue` (profile summary, passkey list/register/rename/delete, and password change), wired into `App.vue` + `main.ts` while preserving the backend-driven vermillion `QA ENVIRONMENT` banner and `(QA)` title suffix, with full `ja.json` / `en.json` i18n parity.
  - Added `web/src/__tests__/auth-flow.spec.ts` covering API client CSRF/error mapping, WebAuthn Base64URL/ceremonies with mocked `navigator.credentials`, store state machine, router guards, and view error/loading/interaction states.
- **Verification**:
  - `cd web && npm ci && npm run lint:tokens && npm run types:check && npm test && npm run build` → `0` token violations, `vue-tsc` clean, Vitest `2` files / `14` tests passed (up from `1` file / `4` tests), production bundle built cleanly.
  - `make lint` → `0 issues.`; `make test-endpoint` → `292` `--- PASS`, `0` failures, `0` skipped.

## 2026-12-22T14:23+09:00 — `U2-C8c` Finish C8: Audit Events, Deactivation Session Kill & Checklist Hardening (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — U2-C8c: finish C8 (audit events, deactivation session kill, checklist hardening) (test-only, one commit, then STOP)"* (`2026-12-22T14:21:40+09:00`).
- **Action** (test-only; zero production changes):
  - Added `internal/endpoint/audit_deactivation_postgres_test.go` querying `audit_events` via SQL on the real Postgres pool across all 22 HTTP-reachable audit events (`auth.login_failed`, `auth.challenge_issued`, `auth.otp_resent`, `auth.login_succeeded`, `user.preferences_updated`, `security.passkey_registered`, `security.passkey_updated`, `security.passkey_deleted`, `auth.password_change_failed`, `auth.password_changed`, `auth.logout`, `admin.department_created`, `admin.department_updated`, `admin.department_deleted`, `admin.user_created`, `admin.user_updated`, `admin.role_saved`, `admin.user_roles_updated`, `admin.role_deleted`, `security.sessions_revoked`, `security.passkeys_reset`, `admin.user_deactivated`), verifying `actor_kind`/`actor_id`/`entity_type`/`entity_id`, failure-path absence of success events, and zero secret leakage in `metadata` (`admin.tier_labels_updated` is not reachable over HTTP yet and deferred to C10).
  - Added `TestDeactivateUser_KillsLiveSessionWithoutPriorRevoke` proving `DELETE /api/v1/admin/users/{userId}` with no prior `/sessions` revoke immediately turns the user's live `ringi_session` cookie into `401`, blocks fresh login (`401`), and sets `revoked_at` in `sessions`.
  - Updated `TestOpenAPIEndpointChecklistAndQAWorkflow` to collect, sort, and report all uncovered OpenAPI operations in a single failure; replaced the user-directory substring scan with an exact contract-key check (`id`, `display_name_ja`, `display_name_en`, `department_id`, `department_tier`); corrected `U2-C8` `Files:` in `aidlc-docs/inception/unit-of-work.md` to `internal/endpoint/*_postgres_test.go`.
- **Verification**: `make lint` → `0 issues.`; `make test-endpoint` (`go test -race ./...`) → `294` `--- PASS` (`292` + `2` new tests), `0` failures, `0` skipped.

## 2026-12-22T18:55+09:00 — UUID Request-ID Propagation into `audit_events` (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — request-ID propagation to audit_events (one commit, then STOP)"* (`2026-12-22T18:50:00+09:00`, resumed *"continue"* `2026-12-22T18:52:01+09:00`).
- **Action** (zero new dependencies; `go.mod`/`go.sum` and `api/openapi.yaml` untouched):
  - Added stdlib-only leaf package `internal/reqid` (`New`, `Parse`, `WithID`, `FromContext`) generating canonical lowercase UUIDv4 values via `crypto/rand` and accepting only 36-char `8-4-4-4-12` hex strings (case-insensitive, normalized to lowercase), with `reqid_boundary` enforced by `depguard` in `.golangci.yml`.
  - Added `internal/httpapi/request_id.go` (`requestIDMiddleware` registered **before** `middleware.Recover()` so `401`/`404`/`5xx`, timeouts, and recovered panics all carry `X-Request-Id`; `requestLoggerMiddleware` reading `X-Request-Id` from the response header after the handler runs so log lines and audit rows share one identifier) and wired both in `internal/httpapi/server.go`.
  - Updated `insertAuditEntry` (`internal/store/store_audit.go`) to fall back to `reqid.FromContext(ctx)` when `entry.RequestID == ""`, leaving non-HTTP seed/CLI writes `NULL`. (Known separate writer noted: `internal/store/testdata_store.go`'s `insertAudit` does not route through `insertAuditEntry`.)
  - Added TDD unit tests (`internal/reqid/reqid_test.go`, `internal/httpapi/request_id_test.go`) and updated `TestAuditEvents_AllReachableOperationsAndNoSecretLeakage` (`internal/endpoint/audit_deactivation_postgres_test.go`) to assert every HTTP-triggered audit row's `request_id` equals its response `X-Request-Id` header.
- **Verification**: `make lint` → `0 issues.`; `go test -race -count=1 -v ./...` → `320` `--- PASS` (`294` baseline + `26` new tests/subtests), `0` failures, `0` skipped.

## 2026-12-22T19:01+09:00 — Admin Tier-Label Override Endpoints (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: Selected *"Add the missing tier-labels OpenAPI + HTTP endpoints first in a separate backend chunk, then build U2-C10"* (`2026-12-22T18:58:16+09:00`).
- **Action**:
  - Added `GET /api/v1/admin/tier-labels` and `PUT /api/v1/admin/tier-labels` (`departments:manage`, CSRF on `PUT`) with strict `TierLabelEntry`, `TierLabelsResponse`, and `UpdateTierLabelsRequest` schemas in `api/openapi.yaml` and regenerated `web/src/api/schema.d.ts` via `make gen-api`.
  - Added narrow 2-method `TierLabelStore` interface and handlers in `internal/httpapi/org_tier_labels.go`, wired `TierLabels` into `Handler` / `HandlerDeps` (`Validate()` check + `cmd/ringi/serve.go` + test harnesses) with zero store changes.
  - Added both endpoints to `TestOpenAPIEndpointChecklistAndQAWorkflow` (`45/45` operations covered), updated the golden route dump in `internal/httpapi/characterize_test.go`, and asserted `admin.tier_labels_updated` with `request_id == X-Request-Id` in `internal/endpoint/audit_deactivation_postgres_test.go`.
- **Verification**: `make lint` → `0 issues.`; `go test -race -count=1 -v ./...` → `321` `--- PASS` (`320` + `1` new `TierLabels` `HandlerDeps.Validate` subtest), `0` failures, `0` skipped.

## 2026-12-22T19:04+09:00 — `U2-C10` Frontend Admin Departments, Multi-Tier Users & Managed RBAC Views (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"now for c10"* (`2026-12-22T18:58:16+09:00`).
- **Action** (frontend only; zero Go changes):
  - Extended `web/src/api/client.ts` with OpenAPI-typed admin methods for departments, tier-label overrides, user directory/admin/roles/sessions/passkeys, and RBAC permissions/roles (reusing in-memory CSRF token injection).
  - Added permission-guarded routes (`/admin/departments`, `/admin/users`, `/admin/roles`) in `web/src/router/index.ts` and permission-gated nav links in `web/src/App.vue`.
  - Built accessible, token-styled `web/src/views/admin/DepartmentsView.vue` (departments CRUD, primary leader selectors, editable bilingual tier-label overrides), `web/src/views/admin/UsersView.vue` (filters, provision/edit, role checkboxes, revoke sessions, reset passkeys, inline-confirmed deactivate), and `web/src/views/admin/RolesView.vue` (system-role delete protection, permission checkboxes, custom role CRUD).
  - Added matching `admin.*` namespaces to `web/src/i18n/en.json` and `web/src/i18n/ja.json`.
  - Added `web/src/__tests__/admin-rbac.spec.ts` covering route permission guards, department CRUD + tier labels + `409` delete conflict, user session/passkey/deactivate flows, and system-role protection + custom role CRUD (and updated the `auth-flow.spec.ts` API stub for the new client methods).
- **Verification**: `cd web && npm run lint:tokens && npm run types:check && npm test && npm run build` → `0` token violations, `vue-tsc` clean, Vitest `3` files / `19` tests passed (up from `2` files / `14` tests), production bundle built cleanly.

## 2026-12-22T19:13+09:00 — Add `vue-components` Skill (EN/JA) (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — Vue skill, tier-label hardening, admin UI fixes, structure (4 commits, in order, then STOP)"* (`2026-12-22T19:12:46+09:00`).
- **Action**:
  - Added `.agents/skills/vue-components/SKILL.md` and `.agents/skills/vue-components/SKILL.ja.md` (mirroring `go-vue-spa-integration/SKILL.ja.md` frontmatter and structure). No `.agents/skills/` index file exists.
- **Verification**: `make lint` → `0 issues.` (gate run on push).

## 2026-12-22T19:15+09:00 — Harden Tier-Label Contract & Open Authenticated Read (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — Vue skill, tier-label hardening, admin UI fixes, structure (4 commits, in order, then STOP)"* (`2026-12-22T19:12:46+09:00`).
- **Action**:
  - Replaced `GET /api/v1/admin/tier-labels` with authenticated `GET /api/v1/tier-labels` (no permission, no CSRF) and documented full REPLACE semantics on `PUT /api/v1/admin/tier-labels` in `api/openapi.yaml`; added `maxLength: 40` on `TierLabelEntry` and `TierLabelState { label, default, overridden }` on `TierLabelsResponse`; regenerated `web/src/api/schema.d.ts`.
  - Added pure `org.ValidateTierLabelOverrides` (`<= 40` runes, rejects `unicode.Cc` / `unicode.Cf` including `\n`, `\t`, NUL, `U+202E`, `U+200B`, and invalid tiers) with table-driven unit tests (`internal/org/tier_labels_test.go`).
  - Updated `OrgStore.SaveTierLabelOverrides` to validate before any DB write and return persisted trimmed overrides; updated `httpapi.TierLabelStore` to `GetTierLabelOverrides` + `SaveTierLabelOverrides` and computed `default`/`label`/`overridden` in `internal/httpapi/org_tier_labels.go`; updated `characterize_*`, `handler_test.go`, and `internal/endpoint` real-Postgres tests (`45/45` OpenAPI checklist, REPLACE/fallback/clear, `422` zero-audit guarantee, `401`/`403`/CSRF negatives, `admin.tier_labels_updated` metadata + `request_id`).
  - Minimal mechanical web updates (`client.ts`, `DepartmentsView.vue` `.label` read, and test mocks) to keep `types:check` and Vitest green.
- **Verification**: `make lint` → `0 issues.`; `go test -race -count=1 -v ./...` → `334` `--- PASS` (`321` + `13` new), `0` failures, `0` skipped; `cd web && npm run types:check && npm test` → `3` files / `19` tests passed.

## 2026-12-22T19:16+09:00 — Admin UI Fixes: `TierLabelsForm`, Destructive Confirmations & `autocomplete` (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — Vue skill, tier-label hardening, admin UI fixes, structure (4 commits, in order, then STOP)"* (`2026-12-22T19:12:46+09:00`).
- **Action** (frontend only; zero Go changes):
  - Created presentational `web/src/components/admin/departments/TierLabelsForm.vue` (typed `defineProps`/`defineEmits`, zero API/router/store imports) showing defaults as helper text, text-only `"Overridden"`/`"上書き中"` badges, per-tier `"Reset to default"`, `maxlength="40"`, `autocomplete="off"`, disabled Save when unchanged, `aria-live` error/notice regions, and minimal diff payloads (`""` for default-equal languages; omitted unchanged tiers so defaults are never frozen into overrides).
  - Added inline two-step confirmations with focus transfer/return for **Revoke sessions** and **Reset passkeys** in `UsersView.vue` (per action & per user; zero API call before confirm; matching `ja.json`/`en.json` wording).
  - Set `autocomplete="new-password"` on the admin create-user password input and `autocomplete="off"` on admin text/email/code/description inputs.
  - Added focused Vitest suite `web/src/__tests__/tier-labels-and-confirms.spec.ts` (`4` tests) and updated `admin-rbac.spec.ts` for the new confirmation clicks and `TierLabelState` response shape.
- **Verification**: `cd web && npm run lint:tokens && npm run types:check && npm test && npm run build` → `0` token violations, `vue-tsc` clean, Vitest `4` files / `23` tests passed (up from `3` / `19`), production build clean; `make lint` → `0 issues.`.

## 2026-12-22T19:19+09:00 — Extract Admin Composables & Presentational Child Components (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — Vue skill, tier-label hardening, admin UI fixes, structure (4 commits, in order, then STOP)"* (`2026-12-22T19:12:46+09:00`).
- **Action** (behaviour-preserving frontend refactor; zero Go changes, zero test changes):
  - Extracted API/state composables: `useAdminDepartments.ts`, `useAdminUsers.ts`, and `useAdminRoles.ts` (owning loading, error, notice, and all API calls).
  - Extracted presentational child components (typed `defineProps`/`defineEmits`, zero API/router/store imports): `departments/{DepartmentTable,DepartmentForm}.vue` (keeping `TierLabelsForm.vue`), `users/{UserFilterBar,UserTable,UserForm}.vue`, and `roles/{RoleTable,RoleForm}.vue`.
  - Slimmed route views: `DepartmentsView.vue` (`472` → `129`), `UsersView.vue` (`738` → `123`), `RolesView.vue` (`418` → `117`), total `1628` → `369` lines (`-77%`).
  - Grep proof: zero `getActiveApiClient` calls under `web/src/views/admin/`; `8/8` child components under `web/src/components/admin/` declare typed `defineProps`.
- **Verification**: `cd web && npm run lint:tokens && npm run types:check && npm test && npm run build` → `0` token violations, `vue-tsc` clean, Vitest `4` files / `23` tests passed unchanged, production build clean; `make lint` → `0 issues.`.

## 2026-12-22T19:23+09:00 — Pre-C11 Cleanup: Focus Refs, Tier-Label Separators, Reset `aria-label`s & Split Test (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — cleanup before C11 (one commit, then STOP)"* (`2026-12-22T19:22:44+09:00`).
- **Action**:
  - Replaced the sole `document.querySelector` in `web/src/components/admin/users/UserTable.vue` with keyed template ref maps (`triggerButtons` / `confirmButtons` keyed by `${userId}:${kind}`) so focus moves to the confirm button on open and returns to the trigger on cancel with zero DOM queries (`data-testid` values unchanged).
  - Updated `validateTierLabelValue` in `internal/org/org.go` to also reject Unicode line/paragraph separators (`unicode.Zl` `U+2028`, `unicode.Zp` `U+2029`) and added both rows to `internal/org/tier_labels_test.go`.
  - Added distinct `:aria-label`s (`t('admin.departments.tierResetAriaLabel', { tier: tierKeyLabel(tier) })`) on the three "Reset to default" buttons in `TierLabelsForm.vue` with matching `en.json`/`ja.json` keys (visible text unchanged), asserted in the existing `TierLabelsForm` test.
  - Split the bundled `UsersView` test in `web/src/__tests__/tier-labels-and-confirms.spec.ts` into three focused tests (`autocomplete="new-password"`, revoke sessions, reset passkeys) mounted with `attachTo: document.body` + `activeElement` assertions (proven to fail when the focus call is disabled).
- **Verification**: `grep -rn "querySelector\|getElementById" web/src --exclude-dir=__tests__` → `0` matches; `make lint` → `0 issues.`; `go test -race -count=1 -v ./...` → `336` `--- PASS` (`334` + `2`), `0` fail, `0` skip; `cd web && npm run lint:tokens && npm run types:check && npm test && npm run build` → `0` token violations, `vue-tsc` clean, Vitest `4` files / `25` tests passed (`23` + `2`), production build clean.

## 2026-12-22T19:51+09:00 — QA Seed Journey (`qa-accounts`) Before `U2-C11` (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — QA seed journey before C11 (one commit, then STOP)"* (`2026-12-22T19:37:04+09:00`).
- **Action** (zero direct SQL, zero `SeedRBAC` edits, zero new endpoints/env vars; `internal/testgen` remains a leaf package):
  - Added `cmd/ringi/qa_seed.go` registering pattern `qa-accounts` **only** when `cfg.TestdataEnabled` (`TESTDATA_ENABLED=on`), shared by both `cmd/ringi/serve.go` and `cmd/ringi/testdata.go` via `buildTestdataRegistry`. Production startup still refuses `TESTDATA_ENABLED=on` (`internal/config/config.go:129-131`).
  - Idempotently creates QA department `QA` (`QA部門` / `QA`) and provisions `admin@qa.local` (`department_head`, built-in role `admin`) and `applicant@qa.local` (`employee`, built-in role `applicant`) through the real `orgStore.CreateDepartment` and `orgSvc.ProvisionUser` entry points using QA-only password `RingiQA-Local-2026!`, recording newly created entities in the journey ledger (`jctx.Record`).
  - Added `cmd/ringi/qa_seed_postgres_test.go` covering `TESTDATA_ENABLED=off` (empty registry), real-Postgres seeding + `auth.VerifyPassword` + role/permission checks, and second-run idempotency.
- **Verification**:
  - `make lint` → `0 issues.`; `go test -race -count=1 -v ./...` → `338` `--- PASS` (`336` + `2`), `0` fail, `0` skip; Vitest `4` files / `25` tests passed.
  - Live QA proof (`make qa-up && make qa-reset && make qa-seed`): run 1 `generated_records: 3`, run 2 `generated_records: 0` (clean no-op); `POST /api/v1/auth/login` returned `200` for both `admin@qa.local` and `applicant@qa.local` with OTP emails delivered to QA Mailpit (`:8026`); `make test-e2e` → `1 passed` (`smoke.spec.ts`).

## 2026-12-22T19:55+09:00 — `U2-C11` Commit 1: Playwright E2E Suite for U2 Auth & Admin Flows (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — U2-C11: Playwright E2E + bilingual docs (TWO commits, STOP after each)"* (`2026-12-22T19:31:55+09:00`, resumed *"continue"* `2026-12-22T19:54:07+09:00`).
- **Action** (zero production UI/API changes; `smoke.spec.ts` unchanged):
  - Fixed OTP staleness in `web/e2e/fixtures.ts` (`snapshotMessageIDs` + `waitForNewOTPCandidates` excluding prior Mailpit IDs) and added `loginWithEmailOTP` with a per-email temp-file lock so 5 parallel workers never burn each other's 5-attempt OTP challenge.
  - Added 5 concern-split E2E specs (9 new tests, 10 total with `smoke.spec.ts`): `auth.spec.ts` (admin Email OTP login + `qa-banner` + `nav-admin-*`, wrong-OTP rejection + valid retry, Chromium CDP virtual-authenticator **Passkey register + sign-out + Passkey 2FA login**), `admin-departments.spec.ts` (CRUD + inline confirm; tier-label override, reload persistence, and `finally` reset-to-default), `admin-users.spec.ts` (provision/edit/cancel+confirm revoke/cancel+confirm reset/deactivate), `admin-roles.spec.ts` (custom role CRUD + inline confirm), and `unauthorized.spec.ts` (anonymous redirect + non-admin redirect on all 3 `/admin/*` routes).
- **Verification**: `make test-e2e && make test-e2e` → **`10 passed (7.7s)`** then **`10 passed (10.5s)`** across 5 parallel workers (`0` failed, `0` skipped); `make lint` → `0 issues.`; Go/Vitest untouched (`338` PASS / `4` files, `25` tests).

## 2026-12-22T19:57+09:00 — `U2-C11` Commit 2: Bilingual U2 Screens, Permission Matrix & QA E2E Runbook (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — U2-C11: Playwright E2E + bilingual docs (TWO commits, STOP after each)"* (`2026-12-22T19:31:55+09:00`, resumed *"continue"* `2026-12-22T19:56:52+09:00`).
- **Action** (documentation only; zero code changes; `docs/en/` and `docs/jp/` in exact parity):
  - Updated `docs/{en,jp}/screens/user/README.md` with shipped U2 two-stage login, Email OTP + Passkey 2FA, Account & Security, and redirect behavior (no longer `"upcoming"`).
  - Updated `docs/{en,jp}/screens/admin/README.md` with shipped Departments + Tier Labels (`GET /api/v1/tier-labels`, `PUT /api/v1/admin/tier-labels`, REPLACE semantics), Users + confirmations/`autocomplete`, Roles/RBAC + system-role protection, exact router permission matrix, Dev-Tools gating, and honest **Known Issues** (tier-label lost updates, best-effort audit writes, `testdata_store.go` `insertAudit` bypass).
  - Added `docs/{en,jp}/operations/qa-e2e.md` documenting QA stack topology (`:8090`/`:5435`/`:8026`/`:1026`), `make qa-*` / `test-e2e`, `qa-accounts` credentials, Mailpit OTP staleness fix + parallel worker lock, and Passkey virtual-authenticator E2E status (**passing**).
  - Marked `U2-C11` done and **`U2` complete** in `aidlc-docs/aidlc-state.md`.
- **Verification**: `make lint` → `0 issues.` (includes `docs/en` ↔ `docs/jp` parity diff); `make test-e2e` → `10 passed`.

## 2026-12-22T19:59+09:00 — Bilingual U2 Screen Screenshots Added to Screen Docs (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"gemnerate screenshot and add it to screen docs"* (`2026-12-22T19:58:43+09:00`).
- **Action**: Captured 12 full-page screenshots (6 English, 6 Japanese) from the live `ringi-qa` stack (`http://localhost:8090`, `1280×860`) via Playwright without mutating QA accounts (`login.png`, `two-factor-email.png`, `account-security.png`, `departments.png`, `users.png`, `roles.png`) under `docs/{en,jp}/screens/{user,admin}/images/` and embedded them in `docs/{en,jp}/screens/{user,admin}/README.md`.
- **Verification**: `make lint` → `0 issues.` (includes `docs/en` ↔ `docs/jp` exact parity diff).

## 2026-12-22T22:16+09:00 — `U2.1` Admin UX Foundation Recorded as Unit of Work (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — U2.1 Admin UX Foundation: sidebar shell, pagination, separate pages (same PR #4, before U2 merge; gated, STOP after each commit)"* (`2026-12-22T22:16:32+09:00`).
- **Action** (documentation & governing skill only; zero code changes):
  - Added Process Discipline Rule #9 (mandatory server-side `limit`/`offset` pagination, `search`, and whitelisted `sort` on all growing list endpoints) and `U2.1` (`U2.1-C1`..`U2.1-C5`) to `aidlc-docs/inception/unit-of-work.md`, noting `U5-C1` extends the `U2.1` shell and `U6-C7` mounts the notification drawer inside it.
  - Added `U2.1` checklist entry to `aidlc-docs/aidlc-state.md` blocking `U2` merge until `U2.1` completes.
  - Added Rule #9 ("Admin page pattern") to `.agents/skills/vue-components/SKILL.md` and `SKILL.ja.md`.
- **Verification**: `make lint` → `0 issues.` (gate run on push).

## 2026-12-22T22:23+09:00 — `U2.1-C1`: Paginate All Admin Lists (Users, Departments, Roles) (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — U2.1 Admin UX Foundation: sidebar shell, pagination, separate pages"* (`2026-12-22T22:16:32+09:00`, resumed *"continue"* `2026-12-22T22:18:36+09:00`).
- **Action** (backend pagination, `search`, whitelisted `sort`, OpenAPI 3.1 + TS schema sync, client helper & mock updates):
  - Added pure domain helper `internal/org/list_query.go` (`DefaultListLimit = 20`, `MaxListLimit = 100`, `MaxSearchRunes = 100`, `ListParams`, `ParseListParams`, `EscapeILIKE`, `ILIKEPattern`) + unit tests in `internal/org/list_query_test.go`.
  - Added `CountAdmin{Departments,Users,Roles}` and `ListAdmin{Departments,Users,Roles}Page` in `internal/store/queries/{org,users,rbac}.sql` with `ILIKE ... ESCAPE '\'`, whitelisted `CASE` `ORDER BY` + `id ASC` tiebreaker, and `LIMIT`/`OFFSET`; regenerated `internal/store/dbgen/*` via `make sqlc`.
  - Added `ListAdmin{Departments,Users,Roles}Page` returning `(items, total, error)` in `internal/store/store_{departments,users,roles}.go` and wired into `internal/store/store_queries.go`.
  - Updated `internal/httpapi/org_{departments,users,roles}.go` handlers to parse `limit`/`offset`/`search`/`sort` via `org.ParseListParams` and return `{ departments|users|roles, total, limit, offset }`.
  - Updated `api/openapi.yaml` and regenerated `web/src/api/schema.d.ts` with `search`, `sort`, `limit`, `offset`, `422`, and required `total`/`limit`/`offset` (noting fixed-catalog exemption for `getTierLabels` and `listPermissions`).
  - Updated `web/src/api/client.ts` (`ListPageFilter`, `ListAdminUsersFilter`), `web/src/composables/useAdminUsers.ts` (`limit: 100` for option lookups), and Vitest mocks (`auth-flow.spec.ts`, `admin-rbac.spec.ts`, `tier-labels-and-confirms.spec.ts`).
  - Added real-Postgres endpoint test `internal/endpoint/admin_lists_postgres_test.go` (25 users across 2 disjoint pages, offset beyond end, `en`/`ja`/case-insensitive/literal `%`/`_` search, composed filter+pagination, `422` negatives).
- **Verification**:
  - `make lint` → `0 issues.` (`gofmt`, `check_go_version.py`, `check_ctx.py`, `go vet`, `golangci-lint@v2.15.0`, `go test -short -race ./...`, `docs` parity, `lint:tokens`, `vue-tsc`, Vitest `4` files / `25` tests).
  - Full Go race suite: `go test -race -count=1 -v ./...` → `355` `--- PASS` (`338` + `17`), `0` fail, `0` skip.
- **Retried Commands**:
  - `make sqlc` (sandboxed): failed (`403 Forbidden` fetching from `proxy.golang.org`); retried outside sandbox and passed.
  - `go test -race` / `make lint`: first run failed on `db.depts undefined` typo in `internal/store/store_fake_db_org_test.go:601`; fixed to `db.departments` and re-ran cleanly.
  - `make lint`: next run failed on 4 Vitest assertions (`admin-rbac.spec.ts` ×1, `tier-labels-and-confirms.spec.ts` ×3) because exact URL checks missed `?limit=100`; updated mock URL matchers to `startsWith(...)` with `total`/`limit`/`offset` and re-ran cleanly.

## 2026-12-22T22:28+09:00 — `U2.1-C2`: Admin Shell with Side Navigation (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — U2.1 Admin UX Foundation: sidebar shell, pagination, separate pages"* (`2026-12-22T22:16:32+09:00`, resumed *"continue"* `2026-12-22T22:24:00+09:00`).
- **Action** (frontend shell, feedback primitives, 404 route; zero Go/API changes; all existing `data-testid` values preserved):
  - Added layout & overlay tokens (`--size-content-max`, `--size-sidebar`, `--radius-lg`, `--z-drawer`, `--z-modal`, `--z-toast`, `--color-bg-overlay`, `--shadow-elevated`) to `web/src/styles/tokens.css`.
  - Added queued toast system (`web/src/composables/useToast.ts` + `web/src/components/ui/ToastRegion.vue`, max 3 visible, auto-dismiss 5s, manual dismiss, `aria-live` polite/assertive).
  - Added reusable `web/src/components/ui/ConfirmDialog.vue` modal (`role="dialog"`, `aria-modal="true"`, focus trap, Esc & backdrop dismiss, trigger focus restoration).
  - Added presentational `AppSidebar.vue` (brand, `Account` + permission-gated `Administration` sections, `aria-current="page"`, user email/locale/sign-out footer, compact status line replacing legacy `.status-card`, zero router/store/API imports), `AuthenticatedShell.vue` (skip-to-content link, `@media (max-width: 56.25em)` mobile drawer with `nav-toggle`/`aria-expanded`/Esc focus return, route-change heading focus), and `CenteredAuthShell.vue` (no-sidebar layout for `/login` and `/login/2fa`).
  - Added `web/src/views/NotFoundView.vue` for unknown authenticated routes and updated `web/src/router/index.ts` (`meta: { layout: 'auth' }` on login/2FA) and `web/src/App.vue` (preserving full-width `qa-banner`).
  - Added matching `en`/`ja` keys in `web/src/i18n/{en,ja}.json` and 7 new tests in `web/src/__tests__/app-shell.spec.ts`.
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest `5` files / `32` tests passed, up from `4` / `25`).
  - `cd web && npm run build` → clean production build (`dist/assets/index-BysE7CEC.js`).
  - `make qa-up && make test-e2e` → `10 passed (8.9s)` across 5 parallel workers on live rebuilt `ringi-qa`.
- **Retried Commands**:
  - `make lint`: first run flagged `max-width: 899px` in `AuthenticatedShell.vue` via `validate-tokens.cjs`; changed to `max-width: 56.25em`.
  - `make lint`: next two runs failed `vue-tsc` in the new `app-shell.spec.ts` (`roles` is `string[]` and `passkey_count` is required on `AuthMeResponse`); fixed fixture typing and re-ran cleanly.

## 2026-12-22T22:33+09:00 — `U2.1-C3`: Users List Pagination & Separate Create/Edit Pages (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — U2.1 Admin UX Foundation: sidebar shell, pagination, separate pages"* (`2026-12-22T22:16:32+09:00`, resumed *"continue"* `2026-12-22T22:29:25+09:00`).
- **Action** (zero Go/API changes; existing `data-testid` values preserved; new routes inherit permission guards):
  - Added `--size-form-max` token to `web/src/styles/tokens.css`.
  - Added shared presentational `web/src/components/ui/PaginationBar.vue` (`Showing X–Y of Z`, `10`/`20`/`50` page sizes, prev/next, windowed page buttons, `aria-current="page"`).
  - Updated `web/src/composables/useAdminUsers.ts` with server-side `total`/`limit`/`offset`/`sort`, `loadPage`, `loadFormContext` (paginating forward if `total > 100` for deep-link edit), and `useToast()` feedback (replacing inline notice banners). Note: department/role dropdown option lookups request `limit: 100` (matching `MaxListLimit = 100`).
  - Refactored `UsersView.vue` to list-only (`user-new-button`, URL query state, loading skeleton `aria-busy`, error Retry, empty CTA, `ConfirmDialog` modals for revoke/reset/deactivate), `UserFilterBar.vue` (300ms debounced search + clear button), `UserTable.vue` (sortable `email`/`name` headers with `aria-sort`, sticky header, compact single-line row actions), and `UserForm.vue` (required markers, inline field errors, password visibility toggle, `autocomplete="new-password"`, dirty tracking, sticky save/cancel bar).
  - Added dedicated `web/src/views/admin/UserEditView.vue` (`/admin/users/new`, `/admin/users/:id/edit`) with breadcrumbs and `onBeforeRouteLeave` unsaved-changes guard modal; updated `web/src/router/index.ts` and `web/src/i18n/{en,ja}.json`.
  - Updated Vitest (`admin-rbac.spec.ts`, `tier-labels-and-confirms.spec.ts`) and E2E specs (`admin-users.spec.ts`, `auth.spec.ts`).
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest `5` files / `32` tests passed).
  - `cd web && npm run build` → clean production build (`dist/assets/index-DNOxM1Cp.js`).
  - `make qa-up && make qa-reset && make test-e2e` (after `auth.spec.ts` update) → `10 passed (9.1s)` across 5 parallel workers.
- **Retried Commands**:
  - `make lint`: first run flagged 4 hardcoded `rem` values via `validate-tokens.cjs`; replaced with `var(--space-8)` and `var(--size-form-max)`.
  - `make lint`: second run failed 2 focus assertions in `tier-labels-and-confirms.spec.ts` because jsdom `.trigger('click')` does not move focus to the clicked button; added `.focus()` before click to match browser behavior.
  - `make test-e2e`: first run failed 2 tests in `auth.spec.ts` waiting for inline `user-input-email` on `/admin/users`; updated `auth.spec.ts` to click `user-new-button` first and expect `toast-success`.

## 2026-12-22T22:38+09:00 — `U2.1-C4`: Departments, Tier Labels & Roles Pages + Permission Matrix (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — U2.1 Admin UX Foundation: sidebar shell, pagination, separate pages"* (`2026-12-22T22:16:32+09:00`, resumed *"continue"* `2026-12-22T22:34:55+09:00`).
- **Action** (zero Go/API changes; existing `data-testid` values preserved; all new routes inherit permission guards):
  - Updated `useAdminDepartments.ts` and `useAdminRoles.ts` with server-side `total`/`limit`/`offset`/`sort`/`search`, `loadPage`, `loadFormContext` (paginates forward if `total > 100` for deep-link edits), `loadTierLabels`, and `useToast()` feedback.
  - Refactored `DepartmentsView.vue` (list-only, `dept-new-button`, `tier-labels-button`, debounced search, `PaginationBar`, URL query state, loading skeleton, error Retry, empty CTA, `ConfirmDialog`), `DepartmentTable.vue` (sortable `code`/`name`, sticky header, single-line actions), and `DepartmentForm.vue` (required markers, inline field errors, dirty tracking, sticky save/cancel bar).
  - Added dedicated `DepartmentEditView.vue` (`/admin/departments/new`, `/admin/departments/:id/edit` with breadcrumbs and `onBeforeRouteLeave` unsaved-changes modal) and `TierLabelsView.vue` (`/admin/departments/tier-labels`).
  - Refactored `RolesView.vue` (list-only, `role-new-button`, debounced search, `PaginationBar`, URL query state, loading skeleton, error Retry, empty CTA, `ConfirmDialog`), `RoleTable.vue` (sortable `code`/`name`, sticky header, permission **chips/pills**, single-line actions, system-role hide + assigned-user disabled delete), and `RoleForm.vue` (**grouped permission matrix** by code prefix with group select-all/indeterminate, permission search, selected count, system-role lock, sticky save/cancel bar).
  - Added dedicated `RoleEditView.vue` (`/admin/roles/new`, `/admin/roles/:id/edit` with breadcrumbs and `onBeforeRouteLeave` unsaved-changes modal), updated `web/src/router/index.ts`, added `Tier labels` nav link in `AuthenticatedShell.vue` (now backed by a live route), and synced `en`/`ja` keys in `web/src/i18n/{en,ja}.json`.
  - Updated Vitest (`admin-rbac.spec.ts`) and E2E specs (`admin-departments.spec.ts`, `admin-roles.spec.ts`).
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest `5` files / `32` tests passed).
  - `cd web && npm run build` → clean production build (`dist/assets/index-DsLEPuS3.js`).
  - `make qa-up && make qa-reset && make test-e2e && make test-e2e` → Run 1 **`10 passed (8.8s)`**, Run 2 **`10 passed (8.9s)`** across 5 parallel workers.
- **Retried Commands**: none (first run green).

## 2026-12-22T22:45+09:00 — `U2.1-C5`: Bilingual Engineering Docs & Fresh-Seed Screenshots (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"contunue and for the screen deocs create ait as a professiinal enginner document with screenshrot"* (`2026-12-22T22:39:46+09:00`).
- **Action** (complete `U2.1` documentation, 20 fresh-seed bilingual screenshots, and 3 small visual polish fixes spotted during screenshot review):
  - Added `docs/{en,jp}/architecture/api.md` documenting contract-first governance, auth/CSRF/request-ID headers, the mandatory server-side list standard (`limit`, `offset`, `search`, whitelisted `sort`, `total`/`limit`/`offset`), and fixed-catalog exemptions (`getTierLabels`, `listPermissions`).
  - Updated `docs/{en,jp}/database/schema.md` through `00003_auth_org_rbac.sql` with complete ER diagram and constraint notes.
  - Updated `docs/{en,jp}/architecture/system-architecture.md` with `CenteredAuthShell` / `AuthenticatedShell` separation, feedback primitives, and composable layering.
  - Rewrote `docs/{en,jp}/screens/{user,admin}/README.md` as professional engineering specifications (route tables, RBAC matrix, state diagrams, interaction contracts, accessibility/security invariants, known issues, `data-testid` lists, and embedded screenshots).
  - Reset QA DB (`make qa-reset`) and captured 20 fresh-seed screenshots (`10` EN + `10` JP at `1280×800`, full-page): `login`, `two-factor-email`, `account-security`, `departments`, `department-new`, `tier-labels`, `users`, `user-new`, `roles`, and `role-new`.
  - Fixed 3 visual polish defects spotted during screenshot review: right-aligned header CTAs on `UsersView.vue`/`DepartmentsView.vue`, `<div class="row-actions">` inside `<td>` on `RoleTable.vue`/`UserTable.vue` for crisp full-width row borders, and non-overlapping static bottom action bar on `RoleForm.vue`.
  - Marked `U2.1` complete in `aidlc-docs/aidlc-state.md` (clearing the `U2` merge block).
- **Verification**:
  - `make lint` → `0 issues.` (`docs/en` ↔ `docs/jp` exact parity diff, `0` token violations, `vue-tsc` clean, Vitest `5` files / `32` tests passed).
  - `make test-e2e` → **`10 passed (8.5s)`** across 5 parallel workers.
- **Retried Commands**: none (first run green).

## 2026-12-22T22:53+09:00 — Fix Users Table Actions Column Clipping (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — fix Users table Actions column clipping (one commit, then STOP)"* (`2026-12-22T22:49:02+09:00`).
- **Root Cause**: At `1280×800` with the left sidebar, `.table-wrap` was `934px` wide while `.data-table` measured `1196px` (`262px` horizontal overflow) because 4 inline row buttons forced the `ACTIONS` column past the right edge.
- **Action** (layout fix only; zero API, route, permission, or `ConfirmDialog` changes; all existing `user-*-<email>` `data-testid` values preserved):
  - Updated `web/src/components/admin/users/UserTable.vue`: replaced the 4 inline row buttons with `Edit` + an accessible overflow menu (`⋯`, `data-testid="user-actions-<email>"`, `aria-haspopup="menu"`, `aria-expanded`, `role="menu"` / `role="menuitem"`, `position: fixed` to avoid card clipping, Esc close returning focus, `ArrowDown`/`ArrowUp`/`Home`/`End` keyboard navigation, outside-click/resize close) containing `Revoke sessions`, `Reset passkeys`, and `Deactivate`.
  - Tightened `.data-table th, .data-table td` padding to `var(--space-2)` so English headers fit inside `934px` with **`0px` overflow**.
  - Added `--size-menu-min` token (`web/src/styles/tokens.css`) and `admin.users.moreActionsAria` key (`web/src/i18n/{en,ja}.json`).
  - Updated Vitest (`admin-rbac.spec.ts`, `tier-labels-and-confirms.spec.ts` + new keyboard/Esc/focus-return test) and E2E (`admin-users.spec.ts`).
  - Recaptured `docs/{en,jp}/screens/admin/images/users.png` on fresh `make qa-reset` seed (`1280×800`); both visually confirmed spotless with zero clipping (`en`: `934/934`, `ja`: `934/934`).
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest `5` files / `33` tests passed).
  - `make qa-up && make qa-reset && make test-e2e` → **`10 passed (7.4s)`** across 5 parallel workers.
- **Retried Commands**:
  - `make lint`: first run flagged `min-width: 11rem` in `UserTable.vue` via `validate-tokens.cjs`; moved to `--size-menu-min` token.
  - `make lint`: second run threw `menuPanelRef.value.querySelectorAll is not a function` because `ref="menuPanelRef"` inside `v-for` binds an array in Vue 3; switched to function ref `:ref="setMenuPanelRef"`.
  - `make test-e2e`: first run timed out in `admin-users.spec.ts` (`element was detached from the DOM`) because `window.addEventListener('scroll', onWindowChange, true)` fired during Playwright auto-scroll, and EN still had `63px` overflow; removed the capture `scroll` listener and tightened cell padding to `var(--space-2)` → EN & JP `0px` overflow and `10 passed (7.4s)`.

## 2026-12-22T23:05+09:00 — `H1`: Hash CSRF Token at Rest (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — pre-merge hardening from read-only audit (gated sequence, STOP after each commit)"* (`2026-12-22T23:00:14+09:00`).
- **Action** (security hardening; zero OpenAPI/frontend changes; pre-existing sessions retain matching SHA-256 hash):
  - Added `migrations/00004_hash_csrf_token.sql` (`csrf_token_hash BYTEA NOT NULL CHECK (octet_length(csrf_token_hash) = 32)`, backfilling `sha256(convert_to('ringi:csrf:v1:' || csrf_token, 'UTF8'))` and dropping plaintext `csrf_token`; reversible `-- +goose Down`).
  - Updated `internal/store/queries/auth.sql` and regenerated `internal/store/dbgen/auth.sql.go` via `make sqlc`; updated `store_queries.go`, `store_session.go`, `store_passkey.go`, and `store_fake_db_auth_test.go`.
  - Updated `internal/auth/` (`session.go`, `principal.go`, `service.go`, `service_session.go`, `service_otp.go`, `service_passkey.go`): replaced plaintext `CSRFToken` on `Session` and `Principal` with `CSRFTokenHash []byte`; added domain-separated `HashCSRFToken`, constant-time `VerifyCSRFTokenHash`, and HMAC-SHA256 `DeriveCSRFToken(secret, sessionID)` keyed by `cfg.SessionSecret` so `GET /api/v1/auth/me` re-delivers the exact token across browser reloads without plaintext DB storage.
  - Updated `internal/httpapi/` (`csrf.go`, `server.go`, `auth_me.go` + test stubs) and wired `CSRFSecret` in `cmd/ringi/serve.go` and test harnesses.
  - Added `internal/endpoint/csrf_hash_postgres_test.go` (valid CSRF `200`, wrong CSRF `403`, DB stores only 32-byte digest matching `auth.HashCSRFToken`).
- **Verification**:
  - `grep -rn "csrf_token\b\|CSRFToken\b" internal/store internal/auth migrations/00004*`: zero plaintext `csrf_token` column references in `store` or `auth`.
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest `5` files / `33` tests passed).
  - `go test -race -count=1 -v ./...` → **`356` PASS** (`355` + `1`), **`0` FAIL**, **`0` SKIP**.
- **Retried Commands**:
  - `make lint` / `go test -race`: fixed `gofmt` in 2 test files, matched `dbgen.CreateSessionRow` in `store_queries.go` / `store_session.go` / `store_fake_db_auth_test.go`, and updated `csrf_hash_postgres_test.go` to use `newEndpointStack` / `loginWithEmailOTP`.

## 2026-12-22T23:09+09:00 — `H2`: Audit Integrity & Request-ID Propagation (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — pre-merge hardening from read-only audit (gated sequence, STOP after each commit)"* (`2026-12-22T23:00:14+09:00`, resumed *"continue"* `2026-12-22T23:06:54+09:00`).
- **Action** (zero swallowed audit errors; unified `insertAuditEntry`; bilingual policy docs):
  - `internal/auth/service.go` + `service_helpers.go`: replaced `_ = s.audit.RecordAuditEvent(ctx, entry)` with structured `slog` error logging (`ErrorContext`) and an atomic `AuditFailureCount()` counter (`Logger` optional in `ServiceConfig`, defaults to `slog.Default()`). Documented why auth ceremony/failure paths stay fail-open (avoiding permanent lockout / DoS during transient ledger outages) while never failing silently.
  - `internal/store/testdata_store.go`: removed `insertAudit` and routed all 4 testdata audit writes (`generate_triggered`, `generate_completed`, `generate_failed`, `batch_cleaned`) through `insertAuditEntry` so `request_id` propagates from `context.Context`; returned errors from `FailTestdataBatch` and `insertAuditEntry` in `failJobAndBatch` instead of swallowing them; simplified `parseOptionalActor`.
  - Documented the audit integrity policy in `docs/{en,jp}/architecture/api.md`.
  - Added `internal/auth/service_audit_test.go` (failure injection verifying structured error log + `AuditFailureCount() == 1` + fail-open `ErrInvalidCredentials`) and `internal/endpoint/audit_integrity_postgres_test.go` (proving `testdata.generate_triggered` carries `request_id` from `context.Context`).
- **Verification**:
  - `grep -rn "_ =.*audit\|_ =.*Audit\|insertAudit\b" --include="*.go" .` → zero matches.
  - `make lint` → `0 issues.` (`docs/en` ↔ `docs/jp` parity, `0` token violations, `vue-tsc` clean, Vitest `5` files / `33` tests passed).
  - `go test -race -count=1 -v ./...` → **`358` PASS** (`356` + `2`), **`0` FAIL**, **`0` SKIP**.
- **Retried Commands**:
  - `make lint` / `go test -race`: fixed local stub type and method name (`svc.Login`) in the new `service_audit_test.go`.

## 2026-12-22T23:13+09:00 — `H3`: Paginate User Directory (`GET /api/v1/users/directory`) (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — pre-merge hardening from read-only audit (gated sequence, STOP after each commit)"* (`2026-12-22T23:00:14+09:00`, resumed *"continue"* `2026-12-22T23:10:16+09:00`).
- **Action** (list standard compliance per Process Discipline Rule #9):
  - `internal/store/queries/users.sql`: added `CountUsersDirectory` and `ListUsersDirectoryPage` (active users only, escaped `ILIKE ... ESCAPE '\'` on `email`/`display_name_ja`/`display_name_en`, safe picker projection, `id ASC` tiebreaker, `LIMIT`/`OFFSET`); regenerated `internal/store/dbgen/*` via `make sqlc`.
  - Updated `internal/store/store_queries.go`, `store_users.go`, `store_fake_db_org_test.go`, `internal/httpapi/org_users.go` (`org.ParseListParams`), and test stubs (`org_rbac_test.go`, `characterize_memstore_test.go`).
  - Updated `api/openapi.yaml` (`search`, `limit`, `offset`, `422`, required `total`/`limit`/`offset` on `UserDirectoryListResponse`) and regenerated `web/src/api/schema.d.ts` via `make gen-api`.
  - Updated `web/src/api/client.ts` (`listUserDirectory(filter)`), `web/src/composables/useAdminDepartments.ts` (passes `limit: 100` for department leader pickers), and Vitest mocks (`auth-flow.spec.ts`, `admin-rbac.spec.ts`).
  - Added real-Postgres endpoint test `internal/endpoint/user_directory_postgres_test.go` (25 active users across 2 disjoint pages, safe projection check, offset beyond end, EN/JA + literal `%`/`_` search, `422` negatives).
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest `5` files / `33` tests passed).
  - `go test -race -count=1 -v ./...` → **`359` PASS** (`358` + `1`), **`0` FAIL**, **`0` SKIP**.
- **Retried Commands**:
  - `make lint` / `go test -race`: matched argument order of `org.ParseListParams` in `org_users.go` and `*string` return of `org.ILIKEPattern` in `store_users.go`.

## 2026-12-22T23:18+09:00 — `H4`: Optimistic Concurrency Version for Tier Labels (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — pre-merge hardening from read-only audit (gated sequence, STOP after each commit)"* (`2026-12-22T23:00:14+09:00`, resumed *"continue"* `2026-12-22T23:13:56+09:00`).
- **Action** (versioned JSON envelope in `system_meta` key `org.tier_labels`; no new migration required):
  - `internal/org/org.go`: added `TierLabelsConflictError { CurrentVersion int }`.
  - `internal/store/queries/system_meta.sql` + regenerated `internal/store/dbgen/system_meta.sql.go`: added `InsertSystemMetaIfAbsent` and `GetSystemMetaValueForUpdate` (`FOR UPDATE`).
  - `internal/store/store_queries.go` + `store_tier_labels.go`: stored `{"version": N, "overrides": {...}}` in `system_meta` (legacy unwrapped rows decode as `version: 1`); serialized concurrent writers inside `withTx` via `InsertSystemMetaIfAbsent` + `GetSystemMetaValueForUpdate`; stale `expectedVersion` returns `*org.TierLabelsConflictError` with zero DB/audit write; clearing all overrides persists incremented version + empty map so version is strictly monotonic.
  - `internal/httpapi/org_tier_labels.go` + `server.go`: threaded `version` through `TierLabelStore`, `tierLabelsResp`, and `updateTierLabelsReq` (`< 1` → `422`); mapped `*org.TierLabelsConflictError` in `centralErrorHandler` to `409 Conflict` with `{"error":{"code":"conflict","message":"...","current_version":N}}`.
  - `api/openapi.yaml` + regenerated `web/src/api/schema.d.ts`: required `version` (`minimum: 1`) on `TierLabelsResponse` and `UpdateTierLabelsRequest`; documented `409` on `PUT /api/v1/admin/tier-labels`.
  - `web/src/components/admin/departments/TierLabelsForm.vue` + `web/src/composables/useAdminDepartments.ts`: included `version: props.tierLabels.version` in `PUT` payload; on `ApiClientError` `status === 409`, showed error toast and reloaded latest `getTierLabels()`.
  - Updated stubs/tests (`handler_test.go`, `characterize_memstore_test.go`, `store_fake_db_test.go`, `store_tier_labels_test.go`, `audit_deactivation_postgres_test.go`, `org_admin_postgres_test.go`, `admin-rbac.spec.ts`, `auth-flow.spec.ts`, `tier-labels-and-confirms.spec.ts`).
  - Added real-Postgres endpoint test `internal/endpoint/tier_labels_concurrency_postgres_test.go` (`TestTierLabels_OptimisticConcurrencyPreventsLostUpdates`: concurrent read v1 → A saves v1→v2 `200` → stale B with v1 gets `409` with `current_version: 2`, zero extra audit rows, A's labels intact).
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest `5` files / `33` tests passed).
  - `go test -race -count=1 -v ./...` → **`360` PASS** (`359` + `1`), **`0` FAIL**, **`0` SKIP**.
- **Retried Commands**:
  - `api/openapi.yaml`: accidental multi-replacement of `"403": Forbidden` across 31 operations was reverted immediately via `git checkout -- api/openapi.yaml` and re-applied with exact surrounding context (2 edits only).
  - `make lint`: `vue-tsc` flagged missing `version: 1` on `TierLabelsResponse` mocks in `web/src/__tests__/auth-flow.spec.ts` and `web/src/__tests__/tier-labels-and-confirms.spec.ts`; added `version: 1` to both and re-ran `make lint` → green.

## 2026-12-22T23:23+09:00 — `H5`: Cleanup Bundle (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — pre-merge hardening from read-only audit (gated sequence, STOP after each commit)"* (`2026-12-22T23:00:14+09:00`, resumed *"continue"* `2026-12-22T23:19:23+09:00`).
- **Action**:
  - **Dead SQL query removed**: dropped unused `ListUsersDirectory` from `internal/store/queries/users.sql`, `internal/store/store_queries.go`, `internal/store/store_fake_db_org_test.go`, and regenerated `internal/store/dbgen/users.sql.go` via `make sqlc`. Kept `ListAdminUsers` because `cmd/ringi/qa_seed.go` and `cmd/ringi/qa_seed_postgres_test.go` actively call it.
  - **Split `UserForm.vue`**: extracted `web/src/components/admin/users/UserCredentialsSection.vue` and `web/src/components/admin/users/UserOrgRolesSection.vue`, keeping `UserForm.vue` as the thin form wrapper with identical props, emits, validation, dirty tracking, and `data-testid` values.
  - **`PaginationBar.vue` unit tests**: added `web/src/__tests__/pagination-bar.spec.ts` (4 tests: first page, last page, empty total, page-size change, `aria-current`, prev/next disabled).
  - **Bilingual README parity**: updated `README.md` and `README.ja.md` roadmap checkbox (`U2` + `U2.1` complete) and status section.
  - **CI Vitest deduplication**: updated `.github/workflows/ci.yml` `test` job to drop `setup-node` / `npm ci` and run `make test-endpoint` only so Vitest runs once in the `frontend` job (local `make lint` and `make test-unit` unchanged).
  - **Security headers middleware**: added `internal/httpapi/security_headers.go` (`X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `X-Frame-Options: DENY`; CSP deferral to Unit 9 documented) registered right after `requestIDMiddleware()` in `internal/httpapi/server.go`, plus `internal/httpapi/security_headers_test.go`.
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`6` files / `37` tests passed**).
  - `go test -race -count=1 -v ./...` → **`364` PASS** (`360` + `4`), **`0` FAIL**, **`0` SKIP**.
  - `make qa-up && make qa-reset && make test-e2e` → **`10 passed (7.4s)`**.
- **Retried Commands**:
  - `make lint`: first run failed `go vet` on `stubMetaStore` in `security_headers_test.go` (changed to `package httpapi_test` using `fakeMetaStore{}`); second run failed `vue-tsc` on `createAppI18n` import in `pagination-bar.spec.ts` (used `createI18n` from `vue-i18n`) and `canManageRBAC` prop casing in `UserOrgRolesSection.vue` (renamed to `canManageRbac`); third run passed cleanly.
  - `make test-e2e`: first run after `make qa-up` (without reset) failed 2 tests (`admin-roles`, `admin-users`) because the persisted QA DB still had `admin@qa.local` toggled to `en` locale from the earlier screenshot run, showing English names instead of JA; re-ran with `make qa-reset && make test-e2e` → `10 passed (7.4s)`.

## 2026-12-22T23:26+09:00 — `H6`: Dev-Only System Admin Seeder (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Ringi — pre-merge hardening from read-only audit (gated sequence, STOP after each commit)"* (`2026-12-22T23:00:14+09:00`, resumed *"continue"* `2026-12-22T23:23:31+09:00`).
- **Action**:
  - Added `cmd/ringi/dev_admin.go` implementing `ringi app:seed-dev-admin`:
    - Strictly guards `cfg.AppEnv == "development"` (refuses `qa`, `production`, and any other value). Never auto-runs on startup.
    - Reads `DEV_ADMIN_EMAIL` and `DEV_ADMIN_PASSWORD` from env only (no hardcoded passwords); enforces `auth.MinPasswordRunes` (`12`).
    - Idempotent by email (`already_exists`, zero mutations); refuses with conflict error naming the existing user if another active user holds the `admin` role.
    - Creates/finds `HQ` (`本社` / `Head Office`), provisions active `department_head` user with `admin` role via `org.Service.ProvisionUser` (same `auth.HashPassword` hasher), leaving `ActorID: ""` so `insertAuditEntry` records `actor_kind = "system"` in the same transaction.
  - Wired `app:seed-dev-admin` in `cmd/ringi/main.go`, added `make dev-seed-admin` in `Makefile`, documented placeholder env var names in `.env.example`, and added the optional dev-seeder step (env names only) to `README.md` and `README.ja.md`.
  - Added real-Postgres test `cmd/ringi/dev_admin_postgres_test.go` (`TestSeedDevAdmin_GuardsAndLifecycle`: `qa`/`production` refusal, missing/short env refusal, first run creates `HQ` + 1 admin + `actor_kind = "system"` audit row, auth + role/permission check, second run `already_exists`, conflicting second email refused).
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`6` files / `37` tests passed**).
  - `go test -race -count=1 -v ./...` → **`370` PASS** (`364` + `6`), **`0` FAIL**, **`0` SKIP**.
- **Retried Commands**:
  - `make lint`: fixed `cfg.Environment` → `cfg.AppEnv` in `cmd/ringi/dev_admin.go`, `store.MigrateUp(ctx, pool)` signature (removed unused `migrations` import), and `store.NewAuthStore(st, time.Now)` in `cmd/ringi/dev_admin_postgres_test.go`; re-ran `make lint` → green.

## 2026-12-22T23:28+09:00 — Reject Placeholder `SESSION_SECRET` in QA (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"One small commit, then STOP... Reject placeholder in qa too; QA compose sets its own explicit non-placeholder SESSION_SECRET so qa-up/E2E keep working; development default unchanged."* (`2026-12-22T23:26:34+09:00`).
- **Action**:
  - `internal/config/config.go`: extended placeholder `SESSION_SECRET` rejection in `Config.Validate()` from `production` only to both `production` and `qa`; `development` default unchanged.
  - `compose.qa.yaml`: updated `SESSION_SECRET` default fallback to an explicit non-placeholder QA value (`ringi-qa-compose-only-static-session-key-2026-0001`).
  - `internal/config/config_test.go`: updated existing QA test with a non-placeholder secret and added `placeholder session secret rejected in qa` and `real 64-char hex session secret accepted in qa` alongside `placeholder session secret rejected in production`.
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`6` files / `37` tests passed**).
  - `make test-endpoint` (`go test -race ./...`) → exit `0`, all packages green (`internal/config` `1.229s`, `cmd/ringi` `15.124s`, `internal/endpoint` `23.868s`).
  - `make qa-up && make qa-reset && make test-e2e` → **`10 passed (9.5s)`**.

## 2026-12-24T12:27+09:00 — `A1`: Atomic OTP Attempt Reservation & Lockout (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT A1"* (`2026-12-24T12:22:50+09:00`) under the full pre-merge sequence plan (`2026-12-24T12:21:54+09:00`).
- **Pre-fix proof**:
  - `TestEmailOTP_ConcurrentWrongCodesBoundAttempts` (50 parallel wrong codes): FAILED on iteration 1 (`attempts = 48 exceeds max_attempts = 5`).
  - `TestEmailOTP_ExpiredAndLockedChallengeCannotConsume`: FAILED (`ConsumeChallengeAndCreateSession succeeded on expired challenge, want error`).
- **Action**:
  - `internal/store/queries/auth.sql` + regenerated `internal/store/dbgen/auth.sql.go` via `make sqlc`: added `AND expires_at > now() AND attempts < max_attempts` predicates to both `IncrementAuthChallengeAttempts` and `ConsumeAuthChallenge`.
  - `internal/auth/service_ports.go`, `internal/store/store_otp.go`: replaced `RecordFailedOTPAttempt` with `ReserveOTPAttempt(ctx, challengeID) (int, int, error)` executing the bounded atomic `UPDATE` without emitting a bogus `auth.2fa_failed` event on successful logins.
  - `internal/auth/service_otp.go`: validated `Kind`, `ConsumedAt`, and `ExpiresAt`, then reserved an attempt slot atomically **before** comparing the OTP code; any DB/store error fails closed (removed discarded error); used fresh atomic counts for `VerifyEmailOTP` and `auth.2fa_failed` audit metadata.
  - Updated test doubles (`internal/auth/service_stubs_test.go`, `internal/httpapi/characterize_memstore_test.go`, `internal/store/store_fake_db_auth_test.go`) to enforce the same predicates.
  - Added tests: `internal/endpoint/otp_lockout_postgres_test.go` (3 iterations × 50 parallel wrong codes + valid code after lockout `429` + expired/locked SQL consume guards) and `TestService_VerifyEmailOTP_ReserveErrorFailsClosed` in `internal/auth/service_otp_test.go`.
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`6` files / `37` tests passed**).
  - `make test-endpoint` (`go test -race ./...`) → exit `0`, all packages green (`cmd/ringi` `17.910s`, `internal/auth` `4.397s`, `internal/endpoint` `54.717s`, `internal/httpapi` `2.419s`, `internal/store` `1.435s`).

## 2026-12-24T12:30+09:00 — `A1.1`: Allow Correct OTP on Final Reserved Attempt (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT A1.1 — fix(auth): allow correct OTP on final reserved attempt"* (`2026-12-24T12:29:08+09:00`).
- **Action**:
  - `internal/store/queries/auth.sql` + regenerated `internal/store/dbgen/auth.sql.go`: relaxed `ConsumeAuthChallenge` predicate from `attempts < max_attempts` to `attempts <= max_attempts` while keeping `IncrementAuthChallengeAttempts` strictly `attempts < max_attempts` so a 6th guess still cannot reserve.
  - `internal/store/store_fake_db_auth_test.go`: mirrored `ch.Attempts > ch.MaxAttempts` in `ConsumeAuthChallenge`.
  - `internal/endpoint/otp_lockout_postgres_test.go`: updated direct store-level over-limit check to `max_attempts + 1` and added `TestEmailOTP_FifthReservedAttemptAllowedSixthRejected` (`4 wrong + correct on 5th -> 200`; `5 wrong + correct on 6th -> 429`). Concurrency test unchanged.
- **Verification**:
  - `make sqlc` → exit `0`.
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`6` files / `37` tests passed**).
  - `make test-endpoint` (`go test -race ./...`) → exit `0`, all packages green (`cmd/ringi` `16.214s`, `internal/endpoint` `57.961s`, `internal/store` `1.514s`).

## 2026-12-24T12:39+09:00 — `A2`: Tiered Rate Limiting, Argon2 Cap & Password Max Length (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT A2"* (`2026-12-24T12:33:35+09:00`) under the full pre-merge sequence plan (`2026-12-24T12:21:54+09:00`).
- **Dependency**: Promoted existing indirect dependency `golang.org/x/time@v0.15.0` to direct in `go.mod` (only approved dependency in the sequence).
- **Action**:
  - **Config** (`internal/config/config.go`, `config_test.go`, `compose.qa.yaml`): added `RATE_LIMIT_ENABLED` (default `true`; `false` allowed in `development`/`qa` only, refused in `production`), `RATE_LIMIT_AUTH_PER_MINUTE=10`, `RATE_LIMIT_AUTH_BURST=20`, `ARGON2_MAX_CONCURRENT` (default `runtime.NumCPU()`), and `TRUSTED_PROXIES` (CIDR/IP parser failing fast on invalid entries). Set high QA compose defaults (`600`/`600`) so E2E never trips.
  - **Password max length & Argon2 semaphore** (`internal/auth/password.go`, `service.go`, `service_login.go`, `service_account.go`, `password_limits_test.go`): added `MaxPasswordRunes = 256` in `ValidateNewPassword` and `loginReq.Validate()`; added context-aware `Argon2Limiter` (`DefaultArgon2WaitTimeout = 2s`, returning `ErrPasswordHashBusy` → `503 service_busy`) wrapping **every** `VerifyPassword` (including unknown-email dummy hash) and `hashPassword` call.
  - **Tiered rate limiter** (`internal/httpapi/ratelimit.go`, `ratelimit_test.go`, `routes.go`, `server.go`, `cmd/ringi/serve.go`): own token-bucket middleware (`auth` 10/min burst 20 by IP; `mutation` 60/min burst 30 by user ID; `read` 300/min burst 100 by user ID or IP; `/healthz`, `/readyz`, `/api/openapi.yaml` exempt). Bounded map (`100k` entries with shared overflow limiter), idle eviction (`>30m`, cleanup every `10m` bounded by `ctx`), `Retry-After` header, standard `429` `ErrorResponse` identical for known/unknown emails, trusted-proxy-only `X-Forwarded-For` walking (never trusts raw XFF).
  - **OpenAPI & Frontend** (`api/openapi.yaml`, `web/src/api/schema.d.ts`, `LoginView.vue`, `AccountSecurityView.vue`, `UserCredentialsSection.vue`, `web/src/i18n/{en,ja}.json`, `auth-flow.spec.ts`): added `maxLength: 256` / `maxlength="256"` on password fields, `429` responses on `/api/v1/auth/login` and `/api/v1/auth/me/password`, localized `login.rateLimited` message + disabled submit button on `429`, and Vitest `429` test.
- **Trade-off**: in-process limiter is per-instance; `A3`'s PostgreSQL throttle provides the multi-instance backstop for authentication endpoints.
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`6` files / `38` tests passed**).
  - `make test-endpoint` (`go test -race ./...`) → exit `0`, all packages green (`cmd/ringi` `16.405s`, `internal/auth` `4.129s`, `internal/config` `1.144s`, `internal/endpoint` `60.359s`, `internal/httpapi` `2.223s`, `internal/store` `1.353s`).
  - `npm --prefix web run build` → succeeded (`2.22s`).
- **Retried Commands**:
  - `make lint`: (1) `gofmt -w cmd/ringi/serve.go internal/auth/service.go`; (2) fixed `PrincipalFromContext` → `principalFromContext(c.Request().Context())` in `internal/httpapi/ratelimit.go`; (3) fixed CSRF header in `TestRateLimiter_PerUserIsolationAndExemptRoutes` and attached dev-tools rate limiters per-route (giving `generate` & `DELETE batches` the `mutation` tier and preserving Echo's route table snapshot in `TestCharacterize_RouteDumpAndMiddlewareProbes`).

## 2026-12-24T12:51+09:00 — `A3`: Per-Account Throttle & Password-Change CAS (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT A3"* (`2026-12-24T12:41:01+09:00`) under the full pre-merge sequence plan (`2026-12-24T12:21:54+09:00`).
- **Action**:
  - **Migration & SQL**: added `migrations/00005_auth_throttles.sql` (`auth_throttles(scope, key_hash, failures, window_start, locked_until)` with `login_email` / `password_change_user` CHECK and 32-byte digest CHECK). Added `GetAuthThrottle`, atomic upsert `RecordAuthThrottleFailure`, and `ResetAuthThrottle` in `internal/store/queries/auth.sql`. Updated `UpdateUserPasswordHash` in `internal/store/queries/users.sql` to CAS (`AND password_hash = $3`). Regenerated `dbgen` via `make sqlc`.
  - **Config** (`internal/config/config.go`, `config_test.go`): added `AUTH_THROTTLE_MAX_FAILURES=10`, `AUTH_THROTTLE_WINDOW=15m`, `AUTH_THROTTLE_LOCK_DURATION=15m` with positive-value validation.
  - **Domain & Store** (`internal/auth/throttle.go`, `service_ports.go`, `service.go`, `service_login.go`, `service_account.go`, `internal/store/store_throttle.go`, `store_account.go`, `store_queries.go`): checked lock **before** password verify returning `ErrAccountThrottled` (`429 rate_limited`, identical for known/unknown emails); counted wrong password and inactive account; reset on success; audited `auth.login_throttled` with **no email or secrets**; CAS mismatch returns `ErrPasswordConflict` (`409`) without revoking sessions.
  - **HTTP, OpenAPI & Docs**: mapped `ErrAccountThrottled` (`429`) and `ErrPasswordConflict` (`409`) in `internal/httpapi/server.go`; added `409` on `PUT /api/v1/auth/me/password` in `api/openapi.yaml` and regenerated `web/src/api/schema.d.ts`; documented throttling and the **lock-DoS trade-off** (bounded by `A2`'s per-IP limiter + 15m auto-expiry) in `docs/{en,jp}/architecture/api.md`.
  - **Tests**: added `internal/endpoint/auth_throttle_postgres_test.go` (locked correct password still `429`, unknown email parity, zero PII/secret in `auth.login_throttled`, reset on success + expiry, concurrent password-change CAS → 1× `204` + 1× `409`).
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`6` files / `38` tests passed**).
  - `make test-endpoint` (`go test -race ./...`) → exit `0`, all packages green (`cmd/ringi` `16.301s`, `internal/endpoint` `88.960s`).
- **Retried Commands**:
  - `make lint`: fixed `loadOpenAPI` → `loadOpenAPIDoc` in `internal/endpoint/auth_throttle_postgres_test.go`.
  - `make test-endpoint`: removed duplicate `Throttles`/`ThrottlePolicy` struct fields in `cmd/ringi/serve.go`, ran `gofmt`, and re-ran cleanly.

## 2026-12-26T22:06+09:00 — `A4`: Last-Admin Advisory Lock & Recovery CLI (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT A4"* (`2026-12-24T12:56:22+09:00`, resumed *"continue"* `2026-12-24T13:09:11+09:00` and `2026-12-26T22:05:49+09:00`) under the full pre-merge sequence plan (`2026-12-24T12:21:54+09:00`).
- **Pre-fix proof**:
  - `TestLastAdminGuard_ConcurrentDeactivationNeverLeavesZeroAdmins`: **FAILED** on round 1 — `ZERO active admins left after concurrent deactivation (succeeded=2, errs=[<nil> <nil>])`.
- **Action**:
  - **Advisory lock & SQL**: added `AcquireLastAdminLock` (`pg_advisory_xact_lock(bigint)`) to `internal/store/queries/rbac.sql` and regenerated `internal/store/dbgen/rbac.sql.go` via `make sqlc`; added shared helper `acquireLastAdminLockTx` with fixed key `0x52494e4749_000001` in `internal/store/store_admin_lock.go`, called at the start of `UpdateUser`, `DeactivateUser`, `ReplaceUserRoles`, `UpdateRole`, `DeleteRole`, and `RecoverAdmin`.
  - **Recovery CLI**: added `cmd/ringi/admin_recover.go` wired in `cmd/ringi/main.go` as `ringi admin:recover --email <address>` (all environments; requires `RECOVER_ADMIN_CONFIRM=yes`; reactivates + grants `admin` role; never sets/prints passwords; idempotent; writes `admin.recovered` with `actor_kind = "system"`).
  - **Runbook docs**: added bilingual `docs/en/operations/admin-recovery.md` and `docs/jp/operations/admin-recovery.md`.
  - **Tests**: added `internal/endpoint/last_admin_concurrency_postgres_test.go` (`20` rounds concurrent deactivation of last 2 admins → exactly 1 succeeds, 1 remains every round) and `cmd/ringi/admin_recover_postgres_test.go` (`RECOVER_ADMIN_CONFIRM=yes` required, reactivates + grants `admin`, password hash untouched, `admin.recovered` system audit event, idempotent rerun).
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`6` files / `38` tests passed**, `docs/en` ↔ `docs/jp` parity clean).
  - `make test-endpoint` (`go test -race ./...`) → exit `0`, all packages green (`cmd/ringi` `19.545s`, `internal/endpoint` `141.206s`, `internal/store` `1.585s`).

## 2026-12-26T22:18+09:00 — `A3.1`: Hardening of `A1`–`A4` (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT A3.1 — fix(auth): fail-closed wiring, audit once per lock, IPv6 /64 keys, limiter coverage, Retry-After UI, A4 follow-ups"* (`2026-12-26T22:09:00+09:00`).
- **Action**:
  1. `internal/auth/service.go` `NewService` now returns `(*Service, error)` failing closed when `OTPAttempts` or `Throttles` is nil; removed all `!= nil` guards in `service_otp.go`, `service_login.go`, and `service_account.go`; updated all 9 callers and added `TestNewService_RequiresOTPAttemptsAndThrottles`.
  2. `auth.login_throttled` is audited **once** when a lock begins (`RecordThrottleFailure` with `lockedUntil != nil`), never on rejected locked attempts; updated `TestLoginThrottle_LockoutUnknownEmailParityAndReset` (20 attempts on locked email → exactly 1 event).
  3. `internal/httpapi/ratelimit.go` `clientIP` normalizes IPv6 addresses (direct and XFF) to their `/64` prefix while leaving IPv4 and IPv4-mapped addresses unchanged; added `TestRateLimiter_IPv6NormalizedTo64AndIPv4MappedUnchanged`.
  4. Recorded route tiers at registration (`recordRouteTier` / `RouteTier`) and added `TestRateLimiter_RouteCoverage` checking every registered `/api/v1/*` route.
  5. Frontend `Retry-After` UI: exposed `retryAfterSeconds` on `ApiClientError` (`web/src/api/client.ts`); added `web/src/composables/useRetryCooldown.ts`; wired countdown + disabled submit into `LoginView.vue`, `TwoFactorView.vue` (verify & resend), and `useAccountSecurity.ts` / `AccountSecurityView.vue` with identical EN/JA keys; added `web/src/__tests__/retry-after.spec.ts`.
  6. `go.mod`: promoted `golang.org/x/time v0.15.0` to direct (only changed dependency line); replaced literal `256` in `internal/httpapi/auth_login.go` with `auth.MaxPasswordRunes`; updated `ReserveOTPAttempt` (`internal/store/store_otp.go` + `GetAuthChallengeStateByID` SQL) to distinguish consumed, expired, and locked-out challenges.
  7. `A4` follow-ups: added `internal/endpoint/last_admin_variants_concurrency_postgres_test.go` (`ReplaceUserRoles`, `UpdateRole`+`DeactivateUser`, `DeleteRole`+`DeactivateUser`, 20 rounds each); `RecoverAdmin` now resets the `login_email` throttle row inside the same transaction (tested in `admin_recover_postgres_test.go`); removed `var _ = org.PermRBACManage` and unused `org` import in `internal/store/store_admin_lock.go`.
- **Temporary lock-disable proofs (7a)**:
  - `ReplaceUserRoles` without lock: **FAILED** round 1 — `ZERO active admins left after concurrent ReplaceUserRoles (errs=[<nil> <nil>])`.
  - `UpdateRole` without lock: **FAILED** round 1 — `ZERO active admins left after concurrent UpdateRole+DeactivateUser (errs=[<nil> <nil>])`.
  - `DeleteRole` rejects assigned roles via `ErrRoleInUse`, so disabling its lock alone does not allow zero admins from an unassigned custom role; lock retained for full serialization against concurrent assignments.
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`7` files / `42` tests passed**).
  - `make test-endpoint` (`go test -race ./...`) → exit `0`, all packages green (`cmd/ringi` `15.485s`, `internal/auth` `3.407s`, `internal/endpoint` `155.407s`, `internal/httpapi` `1.916s`, `internal/store` `1.230s`).
  - `npm --prefix web run build` → succeeded (`729ms`).
- **Retried Commands**:
  - `make lint`: (1) simplified `TestRateLimiter_RouteCoverage` to populate 1 non-nil handler per route group; (2) added `resendAvailableAt: null` in `retry-after.spec.ts`; (3) set `auth.initialized = true` and targeted `form.stack-form` in `retry-after.spec.ts`.

## 2026-12-26T22:26+09:00 — `A3.2`: Register Routes & Rate-Limit Tiers in One Call (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT A3.2 — refactor(httpapi): register routes and rate-limit tiers in one call"* (`2026-12-26T22:22:30+09:00`).
- **Action**:
  1. Added `(*RateLimiter).route(group, groupPrefix, method, path, tier, handler, middleware...)` in `internal/httpapi/ratelimit.go` that atomically records the tier and registers the route with the tier's middleware appended after any guards.
  2. Converted all 42 `/api/v1` routes in `internal/httpapi/routes.go` (37) and `internal/httpapi/server.go` (5) to `rl.route(...)`, removing all separate `recordRouteTier` calls (`RouteTier` retained for tests). No route changed tier, path, method, guard order, or handler.
  3. Extended `TestRateLimiter_RouteCoverage` in `internal/httpapi/ratelimit_test.go` to parse `api/openapi.yaml` via existing `go.yaml.in/yaml/v3`, convert `{param}` to `:param`, and assert exact count and set equality with registered `/api/v1` Echo routes.
  4. Added `TestRateLimiter_TierBurstsEnforcedThroughHelper` verifying burst-to-429 enforcement for one real route per tier (`auth`, `mutation`, `read`).
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`7` files / `42` tests passed**).
  - `make test-endpoint` (`go test -race ./...`) → exit `0`, all packages green (`cmd/ringi` `12.256s`, `internal/endpoint` `141.917s`, `internal/httpapi` `1.505s`).
- **Retried Commands**:
  - `make lint`: fixed `group.Add` single return value (`_ = group.Add(...)`) in `internal/httpapi/ratelimit.go`.

## 2026-12-26T22:35+09:00 — `P1`: Move Remaining Environment Reads & Runtime Literals into `internal/config` (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT P1"* (`2026-12-26T22:30:14+09:00`), with P1 amendments (`2026-12-26T22:29:55+09:00`) keeping `APP_ENV`/`SESSION_SECRET` defaults and existing `RATE_LIMIT_*`/`ARGON2_MAX_CONCURRENT`/`TRUSTED_PROXIES`/`AUTH_THROTTLE_*` unchanged, and classifying `cmd/ringi/dev_admin.go:35-36` (`DEV_ADMIN_EMAIL`, `DEV_ADMIN_PASSWORD`) and `cmd/ringi/admin_recover.go:24` (`RECOVER_ADMIN_CONFIRM`) as rule C CLI inputs/guard alongside `cmd/ringi/mailer.go` (`P3`).
- **Action**:
  1. Added typed config structs `WebAuthnConfig` (`WEBAUTHN_RP_ID`, `WEBAUTHN_RP_DISPLAY_NAME`, `WEBAUTHN_RP_ORIGINS`), `HTTPServerConfig` (`HTTP_READ_HEADER_TIMEOUT`, `HTTP_READ_TIMEOUT`, `HTTP_WRITE_TIMEOUT`, `HTTP_IDLE_TIMEOUT`), `DBPoolConfig` (`DB_MAX_CONN_LIFETIME`, `DB_MAX_CONN_IDLE_TIME`), and `ProductName` (`PRODUCT_NAME`, default `"Ringi"`) in `internal/config/config.go` with `parseDurationEnv` and `Validate()` invariants.
  2. Production requires `WEBAUTHN_RP_ID` and `https://` `WEBAUTHN_RP_ORIGINS`; dev/qa keep `localhost` defaults. `WEBAUTHN_RP_DISPLAY_NAME` defaults to `ProductName`. `DATABASE_URL` credentialed localhost default applies to `development` only (`qa`/`production` must set it explicitly). Exported `config.DefaultRequestTimeout` and `config.DefaultProductName`.
  3. Removed `os.Getenv` and `"Ringi"`/localhost fallbacks from `cmd/ringi/serve.go`; wired `cfg.HTTPServer`, `cfg.WebAuthn`, and `cfg.DBPool` (`cmd/ringi/pool.go`).
  4. Extracted named constants `metaQueryTimeout = 2 * time.Second` (`internal/store/store.go`) and `readyzPingTimeout = 1 * time.Second` (`internal/httpapi/server.go`), and replaced the repeated `15 * time.Second` fallback in `httpapi.NewServer` with `config.DefaultRequestTimeout`.
  5. Updated `.env.example` and `.env.qa.example` to document all `internal/config` variables. Verified `GET /api/v1/meta` already requires and returns `product_name` in `api/openapi.yaml` (`MetaResponse`) and `internal/httpapi/server.go`.
  6. Added table-driven tests in `internal/config/config_test.go` covering defaults, `qa`/`production` fallbacks, `PRODUCT_NAME` propagation, malformed durations, and `Validate()` invariants.
- **Verification**:
  - `make lint` → `0 issues.` (`0` token violations, `vue-tsc` clean, Vitest **`7` files / `42` tests passed**).
  - `make test-endpoint` (`go test -race ./...`) → exit `0` (`cmd/ringi` `12.009s`, `internal/config` `1.143s`, `internal/endpoint` `145.765s`, `internal/httpapi` `1.511s`, `internal/store` `1.242s`).
- **Retried Commands**:
  - `make lint`: initial sandboxed run returned `403 Forbidden` on `proxy.golang.org` for `golangci-lint@v2.15.0`; re-ran with sandbox bypass (`exit 0`).

## 2026-12-27T09:46+09:00 — `P2`: Shared Locale Package, Role Code Constant, Display-Name Helper & Decoupled Passkey TTL (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT P2"* (`2026-12-27T09:43:17+09:00`).
- **Action**:
  1. Added stdlib-only leaf package `internal/locale` (`Locale`, `JA`, `EN`, `Default = JA`, `Supported()` defensive copy, `ValidationMessage()`, `Parse()`, `String()`, `Valid()`, `Pick(l, ja, en)`) with table-driven unit tests (`internal/locale/locale_test.go`).
  2. Added `locale_boundary` `depguard` rule to `.golangci.yml` enforcing `internal/locale` as a leaf package.
  3. Replaced all non-test `"ja"`/`"en"` literals (except JSON struct tags in `internal/httpapi/org_tier_labels.go`) across `internal/org/service.go`, `internal/httpapi/{server,auth_me,org_users}.go`, `internal/store/{store,store_account,store_users}.go`, and `cmd/ringi/{dev_admin,qa_seed}.go`; validation messages (`"must be ja or en"`) are built from `locale.Supported()` via `locale.ValidationMessage()`. Removed redundant `store.LocaleJA` / `store.LocaleEN`.
  4. Added `localizedDisplayName` helper in `internal/auth/service_helpers.go` using `locale.Parse` + `locale.Pick` and replaced duplicated display-name logic in `internal/auth/service_login.go` and `internal/auth/service_otp.go`.
  5. Added `org.RoleCodeAdmin = "admin"` in `internal/org/rbac.go` and replaced all non-test `"admin"` literals in `internal/httpapi/server.go`, `internal/store/{store_rbac_seed,store_admin_lock}.go`, and `cmd/ringi/{dev_admin,qa_seed}.go`.
  6. Added `auth.DefaultPasskeyChallengeTTL = 5 * time.Minute` in `internal/auth/passkey.go` and decoupled `internal/auth/passkey.go` and `cmd/ringi/serve.go` from `auth.DefaultOTPPolicy().TTL`.
- **Verification**:
  - `go build ./... && make lint` → `0 issues.`; `make test-endpoint` (`go test -race ./...`) → exit `0` (`cmd/ringi` `20.892s`, `internal/auth` `4.523s`, `internal/endpoint` `287.571s`, `internal/httpapi` `2.255s`, `internal/locale` `1.247s`, `internal/org` `1.247s`, `internal/store` `1.436s`).

## 2026-12-27T10:02+09:00 — `P3`: Extract `internal/mail` & Move Mail Config into `internal/config` (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT P3"* (`2026-12-27T09:57:53+09:00`), with strict `depguard` allow-list refinement (`list-mode: strict`, `allow: ["$gostd"]`).
- **Action**:
  1. Extracted stdlib-only `internal/mail` (`Message`, `Validate()`, `Sender`, `SMTPSender`, `NewSMTPSender`, plain SMTP `Send` moved as-is; TLS/auth deferred to `A7`) with `internal/mail/mail_test.go` (validation + in-process fake SMTP server covering envelope/DATA, 550 error, and context cancellation).
  2. Added `mail_boundary` strict allow-list `depguard` rule (`list-mode: strict`, `allow: ["$gostd"]`, excluding `*_test.go`) and denied `internal/mail` inside `domain_boundary` (`internal/auth`, `internal/org`). Proved `mail_boundary` rejects `internal/locale` via `golangci-lint` (`1 issues: depguard: 1`), then removed the temporary import.
  3. Added typed `MailConfig` (`SMTP_ADDR`, `MAIL_FROM`, `MAIL_FROM_NAME`) in `internal/config/config.go` (`MAIL_FROM_NAME` defaults to `ProductName`; `dev`/`qa` keep `localhost:1025` / `noreply@ringi.local` defaults; `production` requires `SMTP_ADDR` and `MAIL_FROM`; validates `host:port`, `net/mail.ParseAddress`, and no CR/LF). Added table-driven tests in `internal/config/config_test.go`.
  4. Added `ValidFor time.Duration` to `auth.EmailOTPMessage` (`internal/auth/mailer.go`) and populated it from `s.otpPolicy.TTL` in both `internal/auth/service_login.go` and `internal/auth/service_otp.go`.
  5. Slimmed `cmd/ringi/mailer.go` to an `auth.OTPMailer` adapter delegating to `mail.Sender` with identical subject/body and zero `os.Getenv` or `DATABASE_URL` `@postgres:` guess; added `cmd/ringi/mailer_test.go`.
  6. Set explicit `SMTP_ADDR` and `MAIL_FROM` in `compose.yaml` and `compose.qa.yaml` (replacing unused `SMTP_HOST`/`SMTP_PORT`), and documented `SMTP_ADDR`, `MAIL_FROM`, `MAIL_FROM_NAME` in `.env.example` and `.env.qa.example`.

## 2026-12-27T10:15+09:00 — `P4`: HTML & Plain-Text Email Layout, Login OTP Templates & Full MIME Serialization (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT P4"* (`2026-12-27T10:08:09+09:00`), with MIME ownership amendment (`2026-12-27T10:07:57+09:00`) moving all MIME work into `P4` so `A7` covers TLS and auth only.
- **Action**:
  1. Added `internal/mail/palette.go` mirroring `web/src/styles/tokens.css` light palette with `TestPaletteMatchesTokensCSS` drift test and `TestEmailTextContrast` (`>= 4.5:1` WCAG check; body/footer text uses `ColorInk`/`ColorPine` because `ColorMoss` on white is `4.12:1`).
  2. Implemented full RFC 5322 MIME serialization in `internal/mail/mail.go` (`SMTPSender`): `multipart/alternative` (`text/plain` first, `text/html` last) via `mime/multipart`, Q-encoded UTF-8 `Subject` (`mime.QEncoding.Encode`), `Date`, `Message-ID` (`<uuid-v4@domain-of-From>`), `MIME-Version: 1.0`, `quoted-printable` bodies via `mime/quotedprintable`, keeping `net/mail.Address.String()` for `From`. Added `net/mail.ParseAddress` recipient validation to `Message.Validate()`.
  3. Added `internal/mail/renderer.go` (`embed.FS` parsed at startup so bad templates fail boot) with shared `layout.{html,txt}.tmpl` (`{{block "content"}}`), per-locale header/footer chrome in Go, and `login_otp/{ja,en}.{subject,txt,html}.tmpl` (no links, no images, no `http(s):`/`data:` URLs, `>= 14px`, `< 100KB`, hidden preheader, clock time in `JST` without RFC3339, `[QA]` subject prefix in `qa`, locale fallback to `ja`, static subjects with no untrusted input).
  4. Wired `mail.Renderer` into `cmd/ringi/mailer.go` and `cmd/ringi/serve.go`; added dev/qa-only preview CLI `ringi dev:send-sample-mail --to <addr> [--locale ja|en]` (`cmd/ringi/sample_mail.go`, `cmd/ringi/main.go`).
  5. Added golden tests (`internal/mail/testdata/*.golden`, `-update` flag), escaping/fallback tests, and updated fake-SMTP tests (`mr.NextRawPart()`) asserting MIME order, headers, quoted-printable decoding, and Japanese subject round-trip decoding.
  6. Added bilingual docs `docs/{en,jp}/operations/adding-an-email.md`.

## 2026-12-27T10:15+09:00 — `P4.1`: Fix Dark-Mode Email Body Text Contrast (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT P4.1"* (`2026-12-27T10:12:51+09:00`, review finding on `P4` `d9c6acc` Mailpit `ja` dark-mode sample).
- **Action**:
  1. In `internal/mail/templates/layout.html.tmpl` dark `@media` block, replaced non-token card hex shades (`#242C2A`, `#3A4743`) with `tokens.css` primitives (`ColorInk`, `ColorMoss`), expanded `.email-text` override to `.email-text, .email-text p, .email-text strong { color: {{.Palette.Paper}} !important; }`, and added `.email-muted { color: {{.Palette.Sand}} !important; }`.
  2. Added `class="email-text"` (and `email-muted` on expiry) to every body `<p>` in `internal/mail/templates/login_otp/{ja,en}.html.tmpl` so inline `color:{{.Palette.Ink}}` no longer hides text in dark mode. Light-mode rendering, subjects, text parts, MIME, and template structure are unchanged.
  3. Extended `internal/mail/palette_test.go` with dark-mode contrast checks (`ColorPaper` on `ColorInk` `14.34:1`, `ColorSand` on `ColorInk` `11.70:1`, both `>= 4.5:1`) and `internal/mail/renderer_test.go` asserting dark-mode CSS rules and `email-text` classes on body paragraphs.
  4. Updated only the two HTML golden files (`internal/mail/testdata/login_otp.{ja,en}.html.golden`).

## 2026-12-27T10:39+09:00 — `P5`: Bilingual Configuration Reference & Env-Variable Drift Check (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT P5"* (`2026-12-27T10:35:19+09:00`).
- **Action**:
  1. Added bilingual configuration reference `docs/en/operations/configuration.md` and `docs/jp/operations/configuration.md` documenting every environment variable grouped by Core, Database, HTTP Server & Security, WebAuthn, Mail/SMTP, Dev Tools & QA, CLI Inputs (`DEV_ADMIN_EMAIL`, `DEV_ADMIN_PASSWORD`, `RECOVER_ADMIN_CONFIRM`), Compose-Only Host Variables (including `POSTGRES_*`, `SWAGGER_JSON`, `WITH_CREDENTIALS`), and Test Fixtures (`TESTCONTAINERS_SKIP`, `PATH`), with secrets marked.
  2. Added stdlib-only `scripts/check_config_docs.py` verifying sync between Go code (`internal/config` reads + allowlisted CLI inputs; fails on any unexpected `os.Getenv`/`os.LookupEnv` outside `internal/config`), `.env*.example`, `compose*.yaml`, and both `docs/{en,jp}/operations/configuration.md` (fails on undocumented or unused variables).
  3. Added unit tests in `scripts/test_check_config_docs.py` covering clean repo, undocumented code var, documented-but-unused var, unexpected `os.Getenv` outside `internal/config`, and allowlisted CLI input.
  4. Wired both scripts into `Makefile` (`lint` target) and `.github/workflows/ci.yml` (`lint` job).

## 2026-12-27T10:44+09:00 — `P6`: Machine-Readable Error Reasons (Backend & Contract) (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"run only p6"* (`2026-12-27T10:38:33+09:00`).
- **Action**:
  1. Added stdlib-only leaf package `internal/reason` (`Reason`, `Params`, `All()`, `Valid()`, `String()`) with `reason_boundary` strict `depguard` rule (`list-mode: strict`, `allow: ["$gostd"]`) and `internal/reason/reason_test.go`.
  2. Added `ErrorReason` enum to `api/openapi.yaml`, added required `reason` to `ErrorResponse.error` and `ErrorDetail` (plus optional `params` on `ErrorDetail`), documented `message` as English diagnostic text for logs (not display), and regenerated `web/src/api/schema.d.ts` via `npm run gen:api`.
  3. Added `Reason`, `Params`, and `EffectiveReason()` (defaulting to `reason.InvalidValue`) to all four `ValidationError` structs (`internal/auth`, `internal/org`, `internal/testgen`, `internal/httpapi`). Populated exact `Reason` and `Params` (`{min}`, `{max}`) across `internal/auth/`, `internal/org/`, and `internal/httpapi/` validation sites.
  4. Replaced the long `switch` in `internal/httpapi/server.go` (`mapDomainError`) with table-driven `sentinelMappings` preserving all existing HTTP statuses and `code` strings, keeping login/OTP internal failures generic (`unauthenticated`), and adding `reason` to `apiErrorBody`, `apiErrorDetail`, and `TierLabelsConflictError` (`reason.Conflict`).
  5. Added `internal/httpapi/error_reasons_test.go`: table test over all `sentinelMappings`, generic-auth security assertions, `go/parser` AST completeness check over all exported `Err*` sentinels in `internal/auth` and `internal/org` (allowlisting only `auth.ErrMalformedPasswordHash`), and `ValidationError` `reason`/`params` assertions.

## 2026-12-27T11:32+09:00 — `P6.1`: Document OpenAPI `429` & `Retry-After` on All Rate-Limited Operations (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT P6.1"* (`2026-12-27T11:28:57+09:00`, review finding on `P6` `32ff446`).
- **Action**:
  1. Verified `api/openapi.yaml` lines 225, 251, 269, and 396 already contain straight ASCII `"429":` keys (0 curly quotes found on disk) and added a regression check rejecting non-ASCII curly quotes (`\u201c`/`\u201d`/`\u2018`/`\u2019`).
  2. Added `Retry-After` response header documentation (`integer`, `minimum: 1`) to the shared `components.responses.TooManyRequests` response.
  3. Added `"429": $ref: "#/components/responses/TooManyRequests"` to all 38 missing rate-limited `/api/v1/*` operations (`42/42` rate-limited operations now document `429`; `/healthz`, `/readyz`, and `/api/openapi.yaml` are exempt because they are registered outside `cfg.RateLimiter` in `server.go`).
  4. Regenerated `web/src/api/schema.d.ts` via `npm run gen:api`.
  5. Added `TestOpenAPI_RateLimit429Coverage` in `internal/httpapi/ratelimit_test.go` enforcing zero curly quotes, `Retry-After` on `TooManyRequests`, and `429` coverage across all 42 rate-limited operations.

## 2026-12-27T11:40+09:00 — `P6.2`: Fix E2E Mailpit OTP Extraction After `P4` Layout (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT P6.2"* (`2026-12-27T11:37:09+09:00`).
- **Root Cause (Category 3 — fixture parsing, verified live against Mailpit)**:
  - `P4` added a preheader, header wordmark, greeting, and instructions ahead of the 6-digit OTP code. Mailpit's `/api/v1/search` `Snippet` truncates before the code in Japanese emails (`"Ringi のログイン確認コード（有効期限 5 分）です。 Ringi DEVELOPMENT 山田 太郎 様 Ringi へのログイン確認コードをお送りします。以下の 6 桁のコードを..."`). `web/e2e/fixtures.ts` only searched `msg.Snippet`, so every login test timed out.
- **Action**:
  1. Extracted `web/e2e/otp-parser.ts` (`extractOTP`, `extractOTPFromText`, `extractOTPFromHTML`) preferring decoded plain-text body, then stripped HTML (ignoring `<style>` blocks), then legacy `Snippet`.
  2. Updated `web/e2e/fixtures.ts` to fetch `GET /api/v1/message/<ID>` for each new Mailpit message and pass `detail.Text`, `detail.HTML`, and `msg.Snippet` to `extractOTP`.
  3. Added Vitest unit tests in `web/src/__tests__/e2e-otp-parser.spec.ts` covering the truncated `ja` snippet failure mode, full `ja`/`en` `P4` text bodies, HTML fallback ignoring `<style>` hex colors, and legacy snippet fallback.

## 2026-12-27T11:59+09:00 — `P7`: Localized Error Messages in the UI (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"run commit p7"* (`2026-12-27T11:55:53+09:00`).
- **Action**:
  1. Exported `ErrorReason` and added `readonly reason: ErrorReason | null` to `ApiClientError` (`web/src/api/client.ts`), parsed from `raw.error.reason`.
  2. Added `web/src/i18n/errors.ts` with exhaustive `ERROR_REASON_KEYS: Record<ErrorReason, string>` (compile-time error if any backend reason is missing) and `localizeApiError(error, t)` returning `{ banner, fields }`. Handles `422` field interpolation (`{field}`, `{min}`, `{max}`), status fallbacks (`400`/`401`/`403`/`404`/`409`/`422`/`429`/`5xx`), network (`TypeError`), timeout (`AbortError`/`TimeoutError`), and unknown errors. Raw server `error.message` is never returned.
  3. Added identical `fields.*` and `errors.*` key sets (all 38 reasons + statuses + network/timeout/unknown) to `web/src/i18n/en.json` and `web/src/i18n/ja.json`.
  4. Replaced raw `err.message` in `useAdminDepartments.ts`, `useAdminRoles.ts`, and `useAdminUsers.ts` with `localizeApiError(err, t).banner`, and replaced raw DOM/English fallback strings in `useWebAuthn.ts` with typed error kind codes.
  5. Added `web/src/__tests__/error-localization.spec.ts` verifying every reason in `en` and `ja`, interpolation, unknown-reason status fallback (never leaking server text), and network/timeout mapping.

## 2026-12-27T12:14+09:00 — `P8`: Locale Resolution, `html lang`, Page Titles, Localized Labels & Shared Constants (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT P8."* (`2026-12-27T12:10:18+09:00`).
- **Action**:
  1. Added `web/src/i18n/locale.ts` implementing strict locale resolution (`user > localStorage["ringi.locale"] > /meta.default_locale > browser ja/en > "ja"`), with `ringi.locale` as the sole `localStorage` key. Updated `web/src/i18n/index.ts` and `web/src/App.vue` (persists toggle to `ringi.locale`, re-resolves on `/meta` arrival, syncs `document.documentElement.lang`, and builds `<page> | <product>` document titles from `route.meta.titleKey` + `/meta.product_name` keeping `(QA)` suffix).
  2. Added `meta.titleKey` on every route in `web/src/router/index.ts` and symmetric `common.breadcrumb` + `titles.*` keys in `web/src/i18n/en.json` and `web/src/i18n/ja.json`.
  3. Replaced hardcoded `aria-label="Breadcrumb"` with `:aria-label="t('common.breadcrumb')"` in `DepartmentEditView.vue`, `TierLabelsView.vue`, `UserEditView.vue`, and `RoleEditView.vue`.
  4. Added `web/src/composables/useLocalized.ts` (`pick` / `pickLocalized`) and `web/src/composables/useFormatters.ts` (`dateTime`), wired into `AccountSecurityView.vue`.
  5. Added `web/src/constants/limits.ts` (`PAGE_SIZE_OPTIONS`, `DEFAULT_PAGE_SIZE`, `TIER_LABEL_MAX_LENGTH`, `OTP_CODE_LENGTH`, `PASSKEY_LABEL_MAX_LENGTH`, `SEARCH_DEBOUNCE_MS`) and wired `PAGE_SIZE_OPTIONS` into `PaginationBar.vue`.
  6. Added `web/src/__tests__/locale-and-docs.spec.ts` covering resolution order, `ringi.locale` storage, `pickLocalized` empty-English fallback, and OpenAPI `maxLength`/limit drift.

## 2026-12-27T12:30+09:00 — `P9`: Preserve Deep Links, Explain Denied Access & Role-Aware Landing (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"continue"* (`2026-12-27T12:27:42+09:00`).
- **Action**:
  1. Added `web/src/router/navigation.ts` exporting `sanitizeRedirect` (rejecting `//`, `\`, schemes, control chars, `/login`, `/login/2fa`), `landingRoute` (first allowed admin section `departments` → `users` → `roles`, else `account-security`), `loginRedirectLocation` (exported for `B4`), and `postLoginLocation`.
  2. Updated `web/src/router/index.ts` guards: anonymous users preserve deep links via `loginRedirectLocation(to)`; pre-auth preserves `redirect`; authenticated users on `/login`/`/login/2fa` resolve via `postLoginLocation`; `/` uses `landingRoute`; missing permission emits localized `errors.accessDenied` toast and redirects to `landingRoute`.
  3. Updated `web/src/views/LoginView.vue` and `web/src/views/TwoFactorView.vue` to preserve `redirect` across login/2FA and back-to-login, and navigate via `postLoginLocation` on OTP/passkey success.
  4. Added identical `errors.accessDenied` keys to `web/src/i18n/en.json` and `web/src/i18n/ja.json`.
  5. Added `web/src/__tests__/navigation-flow.spec.ts` covering open-redirect rejection, role-aware landing, deep-link round-trip across auth phases, and denied-access toast.

## 2026-12-27T12:34+09:00 — `A7`: SMTP TLS 1.2+, Auth, Total Deadline & Concurrency Semaphore (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT A7."* (`2026-12-27T12:31:05+09:00`). MIME serialization was already completed in `P4` (`d9c6acc`).
- **Action**:
  1. Extended `config.MailConfig` (`internal/config/config.go`) with `SMTP_USERNAME`, `SMTP_PASSWORD` (`Secret`, redacted in logs), and `SMTP_TLS_MODE` (`none` default in `dev`/`qa` for Mailpit, `starttls` default in `production`; production rejects `none` and requires credentials). Updated `internal/config/config_test.go`.
  2. Extended `mail.SMTPSender` (`internal/mail/mail.go`) with `TLSMode` (`none`/`starttls`/`implicit`), `SMTPOptions`, `NewSMTPSenderWithOptions`, TLS 1.2+ `ServerName` enforcement (`starttls` refuses servers without `STARTTLS`; `implicit` dials over TLS), `PlainAuth` strictly over TLS, `10s` default total deadline (`context.WithTimeout` + `conn.SetDeadline`), and bounded concurrency semaphore (default `8`).
  3. Wired `cfg.Mail.Username`, `cfg.Mail.Password`, and `cfg.Mail.TLSMode` into `cmd/ringi/mailer.go`.
  4. Documented `SMTP_TLS_MODE`, `SMTP_USERNAME`, and `SMTP_PASSWORD` in `.env.example`, `.env.qa.example`, and `docs/{en,jp}/operations/configuration.md`.
  5. Added `internal/mail/tls_test.go` covering `STARTTLS` refusal, `STARTTLS` upgrade + `AUTH PLAIN`, implicit TLS + `AUTH PLAIN`, plaintext `none` never sending `AUTH`, and semaphore wait timeout.

## 2026-12-27T12:41+09:00 — `P9.1`: Fix CI E2E Post-Login Expectation for Role-Aware Landing (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT P9.1"* (`2026-12-27T12:39:51+09:00`).
- **Action**:
  1. Updated `loginWithEmailOTP` in `web/e2e/fixtures.ts` to wait for the stable `authenticated-shell` testid (from `AuthenticatedShell.vue`) instead of `account-security-view`, since `P9` `landingRoute` sends admins to their first allowed admin section (`/admin/departments`).
  2. Updated the admin login assertion in `web/e2e/auth.spec.ts` to expect `admin-departments-view` on post-OTP landing; non-admin `applicant` assertions in `auth.spec.ts` and `unauthorized.spec.ts` remain `account-security-view`.
  3. Confirmed `admin-departments.spec.ts`, `admin-users.spec.ts`, and `admin-roles.spec.ts` already navigate via `nav-admin-*` after `loginWithEmailOTP` and need no change.

## 2026-12-27T12:55+09:00 — `B1`: Actor-vs-Target Privileged Permission Subset Enforcement & `manageable` Field (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT B1"* (`2026-12-27T12:45:24+09:00`); *"Option A, with exhaustive partition test."* (`2026-12-27T12:54:05+09:00`).
- **Action**:
  1. Partitioned the 16 closed RBAC permissions in `internal/org/rbac.go` into 10 `privilegedPermissions` (administrative capabilities enforced by subset rules) and 6 `workflowPermissions` (end-user capabilities excluded so `admin` can manage `applicant`/`approver`/`auditor` without weakening separation of duties). Added `PrivilegedPermissions`, `WorkflowPermissions`, `IsPrivileged`, `MissingPermissions`, `IsPermissionSubset`, `MissingPrivilegedPermissions`, `IsPrivilegedPermissionSubset`, and `org.ErrForbidden`.
  2. Added `Permissions []Permission` on `org.AdminUser`; added `PermissionReader`, `DeniedActionAuditor`, `WithAuthorization`, `AuthorizeTargetUser`, `AuthorizeRoleAssignment`, and `AuthorizeRolePermissions` on `org.Service` (emitting `admin.action_denied` on deny without swallowing audit errors).
  3. Extended `internal/store/store_users.go` to populate `AdminUser.Permissions` in `ListAdminUsersPage` (via `ListRoles` + `ListAllRolePermissions`, zero N+1) and `loadAdminUserTx` (via `ListPermissionCodesByUser`), and added `GetUserPermissions`, `GetRolePermissions`, and `RecordActionDenied` (routing through `insertAuditEntry`).
  4. Added required `manageable: boolean` to `AdminUserDetail` in `api/openapi.yaml` and regenerated `web/src/api/schema.d.ts`.
  5. Added `org.ErrForbidden` to `sentinelMappings` in `internal/httpapi/server.go`, wired `AdminAuthorizer` through `Handler`/`HandlerDeps`/`Validate`/`NewHandler`/`serve.go`, enforced subset checks on user create/update/deactivate/assign_roles/revoke_sessions/reset_passkeys and role create/update/delete, and computed `manageable` in `toAdminUserResp`.
  6. Updated `web/src/components/admin/users/UserTable.vue` to hide destructive overflow actions when `!user.manageable`.
  7. Added exhaustive partition & unit tests (`internal/org/authorization_test.go`), real-Postgres endpoint matrix tests (`internal/endpoint/admin_authz_postgres_test.go`), updated `error_reasons_test.go`/`handler_test.go`/`characterize_test.go`, and added a Vitest test asserting `manageable: false` hides overflow actions (`web/src/__tests__/tier-labels-and-confirms.spec.ts`).

## 2026-12-27T13:00+09:00 — `B2`: Error Discipline, Session Touch Throttling & Worker Retry (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT B2."* (`2026-12-27T12:58:45+09:00`).
- **Action**:
  1. Throttled `TouchSession` in `internal/auth/service_session.go` to `sessionTouchInterval = 1m` (`sess.LastSeenAt.IsZero() || now.Sub(sess.LastSeenAt) >= 1m`) and logged failures structurally via `slog.WarnContext` while keeping valid sessions fail-open.
  2. Eliminated discarded errors in `internal/store/testdata_store.go`: propagated `MarkTestdataBatchRunning`, `failJobAndBatch`, `json.Marshal` (`progress`/`counts`), and `json.Unmarshal` (`GetJob`/`ListBatches`) errors instead of discarding them.
  3. Added bounded exponential retry backoff (capped at `5s`) and structured `consecutive_errors` / `retry_backoff` logging in `internal/testgen/worker.go`, resetting consecutive failure count on success.
  4. Added unit tests in `internal/auth/service_session_test.go` (throttle skip, touch after 1m, structured warning on failure) and `internal/testgen/worker_test.go` (error log with `consecutive_errors` and retry).

## 2026-12-27T13:10+09:00 — `B3`: Fail-Closed `APP_ENV` and `SESSION_SECRET` Config (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT B3"* (`2026-12-27T13:09:01+09:00`).
- **Action**:
  1. Removed defaults for `APP_ENV` and `SESSION_SECRET` in `internal/config/config.go` (`Load` reads them verbatim; `Validate` rejects empty values fail-fast).
  2. Added `validateSessionSecret` enforcing `>= 32` chars in all environments, length-only in `development`, and `>= 12` distinct characters plus placeholder marker rejection (`placeholder`, `changeme`, `change-me`, `example`, `replace`, `dev-only`, `dev-local`, `todo`, `secret-key`, `your-secret`) in `qa` and `production`.
  3. Updated `Makefile` `env-init` to generate a random 256-bit `SESSION_SECRET` when the line is empty or contains `placeholder-secret`.
  4. Updated `docs/en/operations/configuration.md` and `docs/jp/operations/configuration.md` for required `APP_ENV`/`SESSION_SECRET` semantics.
  5. Added `TestConfig_ValidateSessionSecretPolicy` and empty-default check in `internal/config/config_test.go`.

## 2026-12-27T13:14+09:00 — `B4`: Central Frontend 401 Hook, Request Timeout & Guarded JSON Parsing (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT B4."* (`2026-12-27T13:13:00+09:00`).
- **Action**:
  1. Extended `web/src/api/client.ts` with `DEFAULT_REQUEST_TIMEOUT_MS = 20_000`, `ApiTimeoutError` (`name: 'TimeoutError'`, mapped to `errors.timeout` in `web/src/i18n/errors.ts`), `onUnauthorized` option + `bindDefaultUnauthorizedHandler`, `AbortController` timeout per request, and guarded `res.json()` throwing typed `ApiClientError(status, 'invalid_json', ...)`.
  2. Opted out credential/bootstrap/logout endpoints (`getMeta`, `login`, `verifyEmailOTP`, `finishPasskeyLogin`, `getMe`, `logout`) from `onUnauthorized`.
  3. Wired `bindDefaultUnauthorizedHandler` in `web/src/main.ts` to call `auth.clearSession()` and redirect via `loginRedirectLocation(current)` (`P9` helper) when not already on `/login` or `/login/2fa`.
  4. Removed duplicated `err.status === 401` checks from `web/src/composables/useAccountSecurity.ts` (4) and `web/src/stores/auth.ts` (2 pre-auth handlers), keeping `clearSession` exported on the auth store.
  5. Added `web/src/__tests__/api-client-session.spec.ts` (4 tests covering central 401, opt-outs, timeout → `errors.timeout`, and guarded `res.json()`).

## 2026-12-27T13:15+09:00 — `B3.1`: Use Non-Placeholder `SESSION_SECRET` in Entrypoint Smoke Test (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"also fix this"* (`2026-12-27T13:13:51+09:00`).
- **Action**:
  1. Replaced `"smoke-test-local-ephemeral-secret-key-at-least-32-bytes"` (which contained the `B3`-rejected `"secret-key"` marker) with a 64-hex test secret generated at runtime via `crypto/rand` in `cmd/ringi/smoke_postgres_test.go`.

## 2026-12-27T13:22+09:00 — `B5`: Enable `gosec` in `golangci-lint` and Triage All 22 Findings (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT B5."* (`2026-12-27T13:20:22+09:00`).
- **Action**:
  1. Enabled `gosec` in `.golangci.yml` with zero blanket excludes.
  2. Fixed real hardening items: added `clampUint32` for `c.SignCount` in `internal/auth/passkey.go` (G115); added `math.MaxUint32` bounds check before `uint32(len(expected))` in `internal/auth/password.go` (G115); tightened `testdata` permissions to `0o750`/`0o600` in `internal/mail/renderer_test.go` (G301/G306).
  3. Added concise, justified line-level `//nolint:gosec` annotations for the remaining verified false positives/test fixtures (`cmd/ringi/smoke_postgres_test.go`, `internal/auth/passkey_test.go`, `internal/config/config.go`, `internal/endpoint/auth_passkey_postgres_test.go`, `internal/endpoint/harness_postgres_test.go`, `internal/httpapi/characterize_webauthn_test.go`, `internal/httpapi/csrf.go`, `internal/mail/renderer_test.go`, `internal/org/service_test.go`, `internal/reason/reason.go`, `internal/store/store_departments.go`, `internal/store/store_otp.go`, `internal/testgen/engine.go`).

## 2026-12-27T13:26+09:00 — `B8`: Remove Dead `RememberMe` & Extract Shared Admin List Composable (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"skip to B8, do B6/B7 after docs"* (`2026-12-27T13:25:43+09:00`).
- **Action**:
  1. Removed dead `SessionIssued.RememberMe` field and its unused assignments/discard across `internal/auth/{service_session,service_otp,service_passkey,service_otp_test}.go` and `internal/httpapi/csrf.go`.
  2. Extracted shared `web/src/composables/useAdminList.ts` (`useAdminListState` + `useAdminErrorMessage`) and refactored `useAdminDepartments.ts`, `useAdminRoles.ts`, and `useAdminUsers.ts` to reuse it (preserving identical return shapes and zero behavior change).
  3. Removed now-unused `ApiClientError` imports from `useAdminRoles.ts` and `useAdminUsers.ts`.

## 2026-12-27T13:30+09:00 — `D0`: Screen Design Docs Conventions, Template & Index (JA/EN) (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT D0"* (`2026-12-27T13:28:57+09:00`).
- **Action**:
  1. Added bilingual screen design docs index at `docs/{jp,en}/screens/README.md` cataloging all 12 screens + shared shells (`SYS-01`, `SYS-02`, `AUTH-01`, `AUTH-02`, `ACCT-01`, `ADM-DEP-01`..`03`, `ADM-USR-01`..`02`, `ADM-ROL-01`..`02`).
  2. Added `docs/{jp,en}/screens/CONVENTIONS.md` defining JA-first parity, YAML front-matter schema, shared create/edit `mode` column, `scripts/check_screen_docs.py` contract (enforced from `D1`), and `make docs-screens` screenshot rules.
  3. Added `docs/{jp,en}/screens/TEMPLATE.md` with the required YAML front matter and all 12 standard numbered sections.

## 2026-12-27T13:32+09:00 — `D1`: `AUTH-01` Exemplar Screen Design Doc & `check_screen_docs.py` (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT D1"* (`2026-12-27T13:30:41+09:00`).
- **Action**:
  1. Authored `docs/jp/screens/auth/AUTH-01-login.md` (Japanese source of truth) and mirrored `docs/en/screens/auth/AUTH-01-login.md` with identical front matter and heading structure.
  2. Added stdlib-only `scripts/check_screen_docs.py` validating required front-matter keys, unique routes, component paths, router `meta.permissions`, OpenAPI `operationId`s, `web/src/` `data-testid`s, JA/EN `i18n_prefix`, backend `audit_events`, and JP/EN front-matter + heading parity.
  3. Wired `python3 scripts/check_screen_docs.py .` into `Makefile` (`lint`) and `.github/workflows/ci.yml` (`lint` job), and updated `docs/{jp,en}/screens/README.md`.

## 2026-12-27T13:37+09:00 — `D2`: Auth, Account & Shared Shell Screen Design Docs (JA/EN) (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Run all docs commit and push according"* (`2026-12-27T13:35:14+09:00`).
- **Action**: Added bilingual docs for `AUTH-02`, `ACCT-01`, `SYS-01`, and `SYS-02` under `docs/{jp,en}/screens/` and updated both `README.md` indexes.

## 2026-12-27T13:38+09:00 — `D3`: Department Admin Screen Design Docs (JA/EN) (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Run all docs commit and push according"* (`2026-12-27T13:35:14+09:00`).
- **Action**: Added bilingual docs for `ADM-DEP-01`, `ADM-DEP-02`, and `ADM-DEP-03` under `docs/{jp,en}/screens/admin/` and updated both `README.md` indexes.

## 2026-12-27T13:39+09:00 — `D4`: User Admin Screen Design Docs (JA/EN) (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Run all docs commit and push according"* (`2026-12-27T13:35:14+09:00`).
- **Action**: Added bilingual docs for `ADM-USR-01` and `ADM-USR-02` under `docs/{jp,en}/screens/admin/` and updated both `README.md` indexes.

## 2026-12-27T13:40+09:00 — `D5`: Role Admin Screen Design Docs (JA/EN) (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Run all docs commit and push according"* (`2026-12-27T13:35:14+09:00`).
- **Action**: Added bilingual docs for `ADM-ROL-01` and `ADM-ROL-02` under `docs/{jp,en}/screens/admin/` and updated both `README.md` indexes (all 12/12 screens complete).

## 2026-12-27T13:41+09:00 — `D6`: Playwright Screenshot Automation (`make docs-screens`) (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Run all docs commit and push according"* (`2026-12-27T13:35:14+09:00`).
- **Action**: Added `web/scripts/capture-docs-screens.mjs` (fixed `1280×800`, QA `:8090` guard, default + validation-error states in `ja`/`en`) and wired `make docs-screens` in `Makefile`.

## 2026-12-27T13:42+09:00 — `D7`: Retire Legacy Screen READMEs (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"Run all docs commit and push according"* (`2026-12-27T13:35:14+09:00`).
- **Action**: Replaced legacy `docs/{jp,en}/screens/{user,admin}/README.md` with deprecation pointers to the per-screen design docs (`D0`–`D7` complete).

## 2026-12-27T13:44+09:00 — `B6`: ESLint & Prettier Flat Config Tooling + CI (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"B6/B7 now"* (`2026-12-27T13:41:47+09:00`).
- **Action**: Installed exact mature dev dependencies (`eslint@9.20.1`, `prettier@3.5.2`, `eslint-plugin-vue@9.32.0`, `typescript-eslint@8.25.0`, `eslint-config-prettier@10.0.1`, `globals@15.15.0`), added `web/eslint.config.js`, `web/.prettierrc.json`, `web/.prettierignore`, npm scripts (`lint`, `format`, `format:check`), and CI steps in `.github/workflows/ci.yml` (`frontend` job). No reformat applied in `B6`.

## 2026-12-27T13:45+09:00 — `B7`: Prettier Write & ESLint Fixes (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"B6/B7 now"* (`2026-12-27T13:41:47+09:00`).
- **Action**: Ran `npm run format` across `web/` and resolved the 2 ESLint errors (`no-empty-pattern` on Playwright fixture signature in `web/e2e/fixtures.ts`, redundant `false ? ... : ...` ternary in `web/src/__tests__/tokens-i18n.spec.ts`). Zero behavior change.

## 2026-12-27T14:02+09:00 — `D6.1`: Capture and Embed JA/EN 1280×800 Screenshots (`unit/2-auth-2fa-users-rbac`)
- **User Approval**: *"RUN ONLY: COMMIT D6.1"* (`2026-12-27T13:58:32+09:00`).
- **Action**: Updated `web/scripts/capture-docs-screens.mjs` to explicitly toggle/verify `document.documentElement.lang` (`ja`/`en`) after login, wait for loading indicators and `networkidle`, and restore `admin@qa.local` locale to `ja`; ran `make docs-screens` against rebuilt & seeded QA (`:8090`) to capture 22 PNG screenshots (11 per locale, all `1280×800`, 39–135 KB, QA seed accounts only); embedded screenshots into all 12 JP/EN screen design docs under `docs/{jp,en}/screens/` (including `login-error.png` on `AUTH-01`); extended `scripts/check_screen_docs.py` to assert every referenced markdown image file exists on disk.

## 2026-12-27T14:40+09:00 — `U3 Step 0` & `U3-C1`: Skills Audit + Request Types & Chains Schema (`unit/3-request-types-and-chains`)
- **User Approval**: *"lets proceed with unit 3"* (`2026-12-27T14:40:10+09:00`).
- **Skills Audit**: Verified all governing skills for Unit 3 (`go-migrations-goose`, `go-sqlc-workflow`, `go-interfaces-and-design`, `go-error-handling`, `go-echo`, `go-testing`, `go-postgres-testing`, `design-system`, `ui-styling`, `ui-ux-pro-max`, `vue-components`) are already present in `.agents/skills/`; no manufactured `chore(skills)` commit required.
- **Action**: Branched `unit/3-request-types-and-chains` from merged `main` (`3091444`); added `migrations/00006_request_types_and_chains.sql` (`request_types`, `workflow_steps` with `Q3=A` role targets and `min_amount_yen >= 0` check; numbered `00006` because `00004`/`00005` already exist on `main`) and `internal/store/queries/catalog.sql`; generated `internal/store/dbgen/catalog.sql.go` and updated `models.go`/`querier.go` via `make sqlc` (`vet` + `generate`).

## 2026-12-27T14:43+09:00 — `U3-C2`: OpenAPI 3.1 Contract & TypeScript Schema Sync (`unit/3-request-types-and-chains`)
- **User Approval**: *"lets proceed with unit 3"* (`2026-12-27T14:40:10+09:00`).
- **Action**: Added the `Catalog` tag, `TypeIdParam`, 10 dedicated endpoints (`/api/v1/request-types`, `/{typeId}`, `/{typeId}/preview-chain`, `/api/v1/admin/request-types`, `/{typeId}`, `/{typeId}/steps` — paginated per Rule #9, all carrying `429`), and schemas to `api/openapi.yaml`; regenerated `web/src/api/schema.d.ts` via `npm run gen:api`. Registered `TestRateLimiter_RouteCoverage` (fixed in `U3-C4`) and `TestOpenAPIEndpointChecklistAndQAWorkflow` (fixed in `U3-C5`) in the Known Failures Register.

## 2026-12-27T14:45+09:00 — `U3-C3`: Data-Driven Chain Resolver Domain & Unit Tests (`unit/3-request-types-and-chains`)
- **User Approval**: *"lets proceed with unit 3"* (`2026-12-27T14:40:10+09:00`).
- **Action**: Added `internal/catalog/{types,chain,service}.go` and TDD table-driven `internal/catalog/chain_test.go` (Red→Green verified) covering amount policy validation (`required`/`optional`/`none`, negative Yen), inclusive `min_amount_yen` boundaries (`99_999`/`100_000`/`100_001`), deterministic multi-Department-Head resolution, zero-holder errors, inactive named user rejection, and strict `Q2=B` self-approval ban (`ErrSelfApproval`). `go test -race ./internal/catalog/...` PASS (20 subtests).

## 2026-12-27T14:49+09:00 — `U3-C4`: Catalog Store & Echo v5 Handlers (`unit/3-request-types-and-chains`)
- **User Approval**: *"lets proceed with unit 3"* (`2026-12-27T14:40:10+09:00`).
- **Action**: Added `internal/store/store_catalog.go` (`CatalogStore` over `pgx/v5` + `sqlc` with atomic step replacement and transactional `audit_events`) and `internal/httpapi/catalog_handlers.go`; wired `Catalog` into `handler.go`, `routes.go`, `server.go` (domain error & sentinel mappings), `cmd/ringi/serve.go`, and endpoint/unit test harnesses. `TestRateLimiter_RouteCoverage` now passes (removed from Known Failures Register) and `TestOpenAPI_RateLimit429Coverage` updated to `52` operations. `make lint` green (`0 issues.`).

## 2026-12-27T14:52+09:00 — `U3-C5`: `testcontainers-go` Catalog & Chain-Preview Endpoint Suite (`unit/3-request-types-and-chains`)
- **User Approval**: *"lets proceed with unit 3"* (`2026-12-27T14:40:10+09:00`).
- **Action**: Added `internal/endpoint/catalog_postgres_test.go` and wired it into `TestOpenAPIEndpointChecklistAndQAWorkflow` covering all 10 new Unit 3 OpenAPI operations over real `postgres:17-alpine` (`401`, `403` RBAC, `403` CSRF, `409` duplicate code, `422` invalid sort, atomic step replacement, `99_999` vs `100_000` preview-chain, and `audit_events` rows). `OpenAPI checklist coverage: 55/55 operations covered` — `TestOpenAPIEndpointChecklistAndQAWorkflow` PASS (`-race`) and removed from Known Failures Register.

## 2026-12-27T15:12+09:00 — `U3-C6`: Admin Request Types & Structured Chain Builder UI (`unit/3-request-types-and-chains`)
- **User Approval**: *"lets proceed with unit 3"* (`2026-12-27T14:40:10+09:00`).
- **Action**: Extended `web/src/api/client.ts` with typed catalog methods; added `useAdminRequestTypes.ts`, presentational components (`RequestTypeTable.vue`, `RequestTypeForm.vue`, `ChainStepList.vue`), and thin route views (`RequestTypesView.vue`, `RequestTypeEditView.vue`, `ChainBuilderView.vue`); wired `catalog:manage`-gated routes in `router/index.ts` and sidebar link in `AuthenticatedShell.vue`; added symmetric JA/EN keys in `web/src/i18n/{ja,en}.json`; added `web/src/__tests__/chain-builder.spec.ts` (which caught & fixed Vue `number` coercion on `min_amount_yen` before calling `.trim()`). `lint:tokens` 0 violations, `vue-tsc` clean, Vitest `13/13` (`67/67`), `vite build` clean.

## 2026-12-27T15:14+09:00 — `U3-C7`: Bilingual ER Schema Docs & Close-Out (`unit/3-request-types-and-chains`)
- **User Approval**: *"lets proceed with unit 3"* (`2026-12-27T14:40:10+09:00`).
- **Action**: Documented `migrations/00006_request_types_and_chains.sql` (`request_types`, `workflow_steps`) in both `docs/en/database/schema.md` and `docs/jp/database/schema.md` (preserving strict file parity); updated `aidlc-docs/aidlc-state.md` marking Unit 3 complete (`U3-C1`–`U3-C7`) and ready for PR review/merge.

## 2026-12-27T15:15+09:00 — `U3-C7a`: Catalog Screen Design Docs (`ADM-CAT-01`..`ADM-CAT-03`) & Screenshots (`unit/3-request-types-and-chains`)
- **User Approval**: *"screen design docs (ADM-CAT-*"* (`2026-12-27T15:14:29+09:00`) + *"add iamges to"* (`2026-12-27T15:15:30+09:00`).
- **Action**: Added bilingual screen design docs for `ADM-CAT-01`, `ADM-CAT-02`, and `ADM-CAT-03` under `docs/{jp,en}/screens/admin/`; updated `docs/{jp,en}/screens/README.md` and `docs/{jp,en}/screens/admin/README.md`; extended `scripts/check_screen_docs.py` for `confirm-test-id` and `EventType*` constants (`15/15` validated); fixed CSS custom properties in all 6 Unit 3 Vue files to use `tokens.css` variables (`--card-*`, `--button-*`, `--input-*`, `--badge-*`, `--font-size-*`) and 2-column form grids after visual inspection; extended `web/scripts/capture-docs-screens.mjs` and captured/embedded 6 fresh `1280×800` JA/EN screenshots (`request-types.png`, `request-type-new.png`, `chain-builder.png`, temporary `DOC_EXPENSE` cleaned up).

## 2026-12-27T15:44+09:00 — `U3-C7b`: Unify Request Types UI & Search Bar with Departments/Users/Roles (`unit/3-request-types-and-chains`)
- **User Approval**: *"thje UI and serach bars are not same as users or department make them uniform / if api needs to me modified, fix them to"* (`2026-12-27T15:20:24+09:00`) + *"yes, ad add it as a design rule"*.
- **Action**: Aligned `RequestTypesView.vue`, `RequestTypeTable.vue`, `RequestTypeEditView.vue`, and `ChainBuilderView.vue` verbatim with `DepartmentsView.vue` / `DepartmentTable.vue` / `DepartmentEditView.vue` (labelled debounced search bar with Apply filters + Clear filters, `var(--font-size-xl)` serif heading, uniform table padding/empty-state/buttons, `ConfirmDialog` `tone="danger"`, and uniform breadcrumb styling); verified API already supports identical `search`/`sort`/`limit`/`offset` contract (no API change needed). Codified as Rule 10 (+ checklist item) in `.agents/skills/vue-components/SKILL.md` and `SKILL.ja.md`. Rebuilt QA and recaptured JA/EN `1280×800` screenshots.

## 2026-12-27T15:49+09:00 — `U3-C7c`: Update Bilingual README Roadmap & Status (`unit/3-request-types-and-chains`)
- **User Approval**: *"dont we need to updte main readme"* (`2026-12-27T15:48:48+09:00`).
- **Action**: Updated `README.md` and `README.ja.md` roadmap checkboxes (`U3` marked complete) and Status section to reflect Unit 2 merged (PR #4) and Unit 3 ready for PR review/merge.

## 2026-12-27T15:57+09:00 — `U4 Step 0` & `U4-C1`: Skills Audit + Workflow Lifecycle Schema (`unit/4-lifecycle-core`)
- **User Approval**: *"run unit 4"* (`2026-12-27T15:57:04+09:00`).
- **Skills Audit**: Verified all governing skills for Unit 4 (`go-migrations-goose`, `go-sqlc-workflow`, `go-pgx-deep`, `go-error-handling`, `go-context`, `go-interfaces-and-design`, `go-echo`, `go-security`, `go-testing`, `go-postgres-testing`) are already present in `.agents/skills/`; no manufactured `chore(skills)` commit required.
- **Action**: Branched `unit/4-lifecycle-core` from merged `main` (`0df8d24`, PR #5); added `migrations/00007_workflow_lifecycle.sql` (`requests`, `step_instances` with DB check enforcing `char_length(btrim(comment)) >= 10` on `returned`/`rejected` and `withdraw_reason >= 10` on `withdrawn`, `request_watchers`, `comments`; numbered `00007` because `00004`–`00006` exist on `main`) and `internal/store/queries/workflow.sql`; ran `make sqlc` (`vet` + `generate`).

## 2026-12-27T16:00+09:00 — `U4-C2`: OpenAPI 3.1 Contract & TypeScript Schema Sync (`unit/4-lifecycle-core`)
- **User Approval**: *"run unit 4"* (`2026-12-27T15:57:04+09:00`).
- **Action**: Added `Workflow` tag, `RequestIdParam`/`StepIdParam`, 18 dedicated lifecycle/queue/watcher/comment/print endpoints (paginated per Rule #9, all declaring `429`), and schemas to `api/openapi.yaml`; regenerated `web/src/api/schema.d.ts` via `npm run gen:api`. Registered route/429/checklist tests temporarily until `U4-C5`/`U4-C6`.

## 2026-12-27T16:02+09:00 — `U4-C3`: Workflow State Machine, `Q1=B` Direct-Resume & Withdrawal Domain (`unit/4-lifecycle-core`)
- **User Approval**: *"run unit 4"* (`2026-12-27T15:57:04+09:00`).
- **Action**: Added `internal/workflow/{comment_rule,types,lifecycle}.go` and TDD `internal/workflow/lifecycle_test.go` (Red→Green verified) covering UTF-8 rune comment rule (`9` vs `10` Japanese runes, whitespace trimming), `Q1=B` direct-resume vs changed-chain restart, `ValidateFieldValues` against `catalog.FieldDef`, and Rule #9 pagination normalization. `go test -race ./internal/workflow/...` PASS (14 subtests).

## 2026-12-27T16:03+09:00 — `U4-C4`: Department-Chain, Step-Chain & Watcher IDOR Policy (`unit/4-lifecycle-core`)
- **User Approval**: *"run unit 4"* (`2026-12-27T15:57:04+09:00`).
- **Action**: Added `internal/workflow/visibility.go` (`CanView`, `CanActOnStep`, `CanManageWatchers`, `CanComment`) and `internal/workflow/visibility_test.go` covering the full multi-department IDOR matrix (draft privacy, peer/subordinate/cross-dept/removed-watcher `404`, active watcher read-only, auditor read-only, step assignee cross-dept access). `go test -race ./internal/workflow/...` PASS (27 subtests).

## 2026-12-27T16:06+09:00 — `U4-C5`: Transactional Workflow Store & Echo v5 Handlers (`unit/4-lifecycle-core`)
- **User Approval**: *"run unit 4"* (`2026-12-27T15:57:04+09:00`).
- **Action**: Added `internal/store/store_workflow.go` (`WorkflowStore` with `pgx/v5` transactions, `SELECT ... FOR UPDATE`, `:execrows` double-approve conflict guard, chain snapshot via `CatalogStore`, and transactional `insertAuditEntry`) and `internal/httpapi/workflow_handlers.go` (18 Echo v5 handlers + narrow `WorkflowFlow` interface); wired into `handler.go`, `routes.go`, `server.go`, `cmd/ringi/serve.go`, `handler_test.go`, `ratelimit_test.go`, and `internal/endpoint/harness_postgres_test.go`. Cleared `TestRateLimiter_RouteCoverage` and `TestOpenAPI_RateLimit429Coverage` from the Known Failures Register. `make lint` green (`0 issues.`, Vitest `13/13` `67/67`).

## 2026-12-27T16:09+09:00 — `U4-C6`: `testcontainers-go` Lifecycle, Concurrency & IDOR Endpoint Suite (`unit/4-lifecycle-core`)
- **User Approval**: *"run unit 4"* (`2026-12-27T15:57:04+09:00`).
- **Action**: Added `internal/endpoint/workflow_postgres_test.go` and wired `exerciseWorkflowChecklist` into `TestOpenAPIEndpointChecklistAndQAWorkflow`, exercising all 19 workflow endpoints over real `postgres:17-alpine` with `-race`: draft CRUD & privacy, submit, 50-way parallel double-approve race (`1` OK / `49` Conflict), return comment rune boundary (`< 10` `422` / `>= 10` Japanese runes `200`), `Q1=B` direct-resume, reject, withdraw, decided-only `/print` (`409` on undecided), watcher add/list/remove, comments (auditor `403`, participant `201`), cross-dept/peer/removed-watcher IDOR `404`, and all 14 `audit_events` event types. `OpenAPI checklist coverage: 75/75 operations covered` — Known Failures Register is now empty.

## 2026-12-27T16:11+09:00 — `U4-C7`: QA Journey Definitions `P1`–`P7` & `P10` + Ledger Cleaners (`unit/4-lifecycle-core`)
- **User Approval**: *"run unit 4"* (`2026-12-27T15:57:04+09:00`).
- **Action**: Added `internal/store/queries/testdata.sql` `DeleteRequestsByIDs`/`DeleteRequestTypesByIDs` + `make sqlc` regen; registered children-first `request` (order `50`) and `request_type` (order `80`) cleaners in `internal/store/testdata_store.go` (updated `testdata_store_test.go`); added leaf-friendly `internal/testgen/journeys_lifecycle.go` (`LifecycleJourneySpec`, `LifecycleRunner`, `DefaultLifecycleJourneys`, `RegisterLifecycleJourneys` for `P1`–`P7` and `P10`) and unit tests in `internal/testgen/journeys_lifecycle_test.go`. `go test -short -race ./internal/testgen/... ./internal/store/...` PASS.

## 2026-12-27T16:13+09:00 — `U4-C8`: Bilingual Docs, READMEs & Unit 4 Close-Out (`unit/4-lifecycle-core`)
- **User Approval**: *"run unit 4"* (`2026-12-27T15:57:04+09:00`).
- **Action**: Updated `docs/{en,jp}/database/schema.md` for `migrations/00007_workflow_lifecycle.sql` (`requests`, `step_instances`, `request_watchers`, `comments`), `docs/{en,jp}/architecture/system-architecture.md` (state diagram, IDOR masking, concurrency & audit atomicity), `README.md`, `README.ja.md`, and `aidlc-docs/aidlc-state.md` marking Unit 4 complete (`U4-C1`–`U4-C8`) and ready for PR review/merge.

## 2026-12-27T23:16+09:00 — `U5-C1`: Wait-Time Formatter, Glyph Status Badges & Sidebar Extension (`unit/5-core-screens`)
- **User Approval**: *"lets work on unit 5"* (`2026-12-27T23:13:52+09:00`).
- **Skills Audit**: Verified governing skills (`design-system`, `ui-ux-pro-max`, `ui-styling`, `design`, `brand`, `go-vue-spa-integration`, `vue-components`) present in `.agents/skills/`.
- **Action**: Branched `unit/5-core-screens` from merged `main` (`d235c06`, PR #6); added `web/src/utils/waitTime.ts` (JA/EN wait-time formatting, 72h stale flag, `sortOldestWaitingFirst`, `countTrimmedRunes`), `web/src/components/ui/{StatusBadge,DepartmentBadge}.vue` (non-colour glyph-paired badges using `tokens.css`), optional `workflowItems` section in `web/src/components/layout/AppSidebar.vue`, and symmetric `status` / `titles` / `app.navWorkflow*` keys in `web/src/i18n/{ja,en}.json`.

## 2026-12-27T23:18+09:00 — `U5-C2`: DecisionModal & Wait-Time/Glyph/10-Rune Vitest Specs (`unit/5-core-screens`)
- **User Approval**: *"lets work on unit 5"* (`2026-12-27T23:13:52+09:00`).
- **Action**: Added `web/src/components/ui/DecisionModal.vue` enforcing trimmed UTF-8 rune count (`>= 10`) on return/reject/withdraw with optional approve comments, symmetric `decisionModal` JA/EN i18n keys, and TDD Vitest specs in `web/src/__tests__/{wait-time,decision-modal}.spec.ts`.

## 2026-12-27T23:26+09:00 — `U5-C3`–`U5-C5`: Pending Dashboard, Scoped Lists, Compose/Preview, Detail Timeline & Print View (`unit/5-core-screens`)
- **User Approval**: *"lets work on unit 5"* (`2026-12-27T23:13:52+09:00`).
- **Action**: Extended `web/src/api/client.ts` with typed Unit 4 workflow endpoints; added `web/src/composables/useWorkflow.ts`; built `PendingDashboardView.vue` (oldest-waiting first + quick approve/return/reject modals), `RequestsListView.vue` (`my`/`watched`/`department` scopes with Rule #9 server pagination & uniform search bar), `RequestComposeView.vue` (draft/edit/resubmit with live amount-threshold chain preview), `RequestDetailView.vue` (multi-cycle timeline, withdrawal, watchers, comments), and `RequestPrintView.vue` (A4 `@media print` sheet + undecided `409` guard); wired routes in `web/src/router/index.ts`, permission-gated workflow nav in `AuthenticatedShell.vue`, symmetric JA/EN `workflow` keys, and `web/src/__tests__/print-guard.spec.ts`. `lint:tokens` 0 violations, `vue-tsc` clean, Prettier clean, Vitest `16/16` (`75/75`), `vite build` clean.

## 2026-12-27T23:28+09:00 — `U5-C6`: Playwright E2E Specs for Core Workflow Screens (`unit/5-core-screens`)
- **User Approval**: *"yes go ahead"* (`2026-12-27T23:26:59+09:00`).
- **Action**: Added `web/e2e/pending-dashboard.spec.ts`, `web/e2e/lifecycle-decisions.spec.ts`, and `web/e2e/print-view.spec.ts` covering workflow sidebar navigation, pending dashboard, scoped request lists + search controls, compose view + chain preview panel, unknown request detail handling, and print unavailable guard.

## 2026-12-27T23:33+09:00 — `U5-C7`: Bilingual User Screen Design Docs (`USR-WF-01`..`05`), Screenshots & Close-Out (`unit/5-core-screens`)
- **User Approval**: *"yes go ahead"* (`2026-12-27T23:26:59+09:00`).
- **Action**: Updated `pending-dashboard.spec.ts` and `lifecycle-decisions.spec.ts` to run as `applicant@qa.local` after live QA confirmed `admin` role intentionally excludes applicant/approver permissions; rebuilt `ringi-qa`, ran `make docs-screens` capturing fresh JA/EN `1280×800` screenshots (`requests-list.png`, `request-compose.png`), added bilingual docs `USR-WF-01`–`USR-WF-05` under `docs/{jp,en}/screens/user/`, updated `docs/{jp,en}/screens/README.md`, `README.md`, `README.ja.md`, and `aidlc-docs/aidlc-state.md`. Verified `check_screen_docs.py` (`20/20`) and `make test-e2e` (**`14 passed (11.2s)`**).

## 2026-12-27T23:45+09:00 — `U6-C1`: Delegations, Proxy Attribution & Notifications Schema + `sqlc` (`unit/6-delegation-notifications-reminders`)
- **User Approval**: *"continue"* (`2026-12-27T23:43:55+09:00`).
- **Skills Audit**: Verified governing skills (`go-migrations-goose`, `go-sqlc-workflow`, `go-concurrency`, `go-context`, `go-http-production`, `go-echo`, `go-testing`, `go-postgres-testing`, `design-system`, `ui-styling`, `ui-ux-pro-max`, `vue-components`) present in `.agents/skills/`.
- **Action**: Branched `unit/6-delegation-notifications-reminders` from merged `main` (`0ef61f4`, PR #7); added `migrations/00008_delegations_and_notifications.sql` (`delegations`, `step_instances.acted_on_behalf_of_id`/`reminded_at`, `notifications`) and `internal/store/queries/{delegations,notifications}.sql`; ran `make sqlc` (`vet` + `generate`).

## 2026-12-27T23:46+09:00 — `U6-C3` & `U6-C4`: Delegation Domain & `testing/synctest` Stale-Step Reminder Worker (`unit/6-delegation-notifications-reminders`)
- **User Approval**: *"continue"* (`2026-12-27T23:43:55+09:00`).
- **Action**: Added `internal/notify/{delegation,reminder_worker}.go` and TDD tests (`delegation_test.go`, `reminder_worker_test.go`) covering `[starts_at, ends_at)` window boundaries, self-delegation ban, delegate-is-applicant `ErrForbidden`, expired delegation `ErrNotFound` masking, idempotent `71h59m59s` vs `72h00m00s` stale reminder sweep, and deterministic `testing/synctest` shutdown. `go test -short -race ./internal/notify/...` PASS.

## 2026-12-27T23:51+09:00 — `U6-C2`, `U6-C5` & `U6-C6`: OpenAPI, Store, Handlers, Reminder Worker Wiring & `83/83` Endpoint Suite (`unit/6-delegation-notifications-reminders`)
- **User Approval**: *"continue"* (`2026-12-27T23:47:12+09:00`).
- **Action**: Added 8 `Delegations`/`Notifications` endpoints (paginated per Rule #9, all declaring `429`) to `api/openapi.yaml` and regenerated `web/src/api/schema.d.ts`; added `internal/store/store_notify.go` (`NotifyStore` + `SweepStaleSteps`) and `internal/httpapi/notify_handlers.go` (depguard-clean, zero `internal/store` import); wired `Notify` and `ReminderWorker` goroutine with clean `ctx.Done()` drain in `cmd/ringi/serve.go`; added `internal/endpoint/notify_postgres_test.go` covering self-delegation `422`, delegation CRUD, delegate notification creation, cross-user mark-read IDOR `404`, mark-all-read, and sweeper idempotency. `OpenAPI checklist coverage: 83/83 operations covered` (`-race`, `22.95s`).

## 2026-12-27T23:52+09:00 — `U6-C7`–`U6-C9`: Delegation Settings UI, Notification Drawer, E2E Spec & Bilingual Docs (`unit/6-delegation-notifications-reminders`)
- **User Approval**: *"continue"* (`2026-12-27T23:47:12+09:00`).
- **Action**: Extended `web/src/api/client.ts`; added `web/src/components/ui/NotificationDrawer.vue`, `web/src/views/DelegationSettingsView.vue`, `/account/delegations` route, `nav-delegations` sidebar link, symmetric JA/EN keys, `web/src/__tests__/notification-drawer.spec.ts`, and `web/e2e/delegation-notifications.spec.ts`; updated `docs/{en,jp}/database/schema.md`, `docs/{en,jp}/architecture/system-architecture.md`, `README.md`, `README.ja.md`, and `aidlc-docs/aidlc-state.md`. Verified `prettier`, `eslint` (`0` errors), `lint:tokens` (`0` violations), `vue-tsc`, Vitest (`17/17` / `77/77`), and `vite build` (`669ms`).

## 2026-12-28T08:44+09:00 — `U7-C1` & `U7-C3`: Audit Indexes, CSV Formula Sanitizer & Embedded Docs Reader (`unit/7-audit-and-ops-dashboard`)
- **User Approval**: *"continue"* (`2026-12-28T08:42:08+09:00`).
- **Skills Audit**: Verified governing skills (`go-migrations-goose`, `go-sqlc-workflow`, `go-security`, `go-error-handling`, `go-echo`, `go-testing`, `go-postgres-testing`, `design-system`, `ui-ux-pro-max`, `ui-styling`, `vue-components`) present in `.agents/skills/`.
- **Action**: Branched `unit/7-audit-and-ops-dashboard` from merged `main` (`8d35670`, PR #8); added `migrations/00009_audit_indexes.sql`, `internal/store/queries/{audit_explorer,ops_dashboard}.sql` + `make sqlc` regen; added `docs/embed.go`, `internal/audit/csv.go` (UTF-8 BOM + formula-injection sanitization), `internal/opsdash/docs_reader.go` (strict traversal/lang rejection), and TDD unit tests (`csv_test.go`, `opsdash_test.go`). `go test -short -race ./internal/audit/... ./internal/opsdash/...` PASS.

## 2026-12-28T08:46+09:00 — `U7-C2` & `U7-C4`–`U7-C8`: OpenAPI, Store, Handlers, `89/89` Suite, Admin UI, E2E & Docs (`unit/7-audit-and-ops-dashboard`)
- **User Approval**: *"continue"* (`2026-12-28T08:42:08+09:00`).
- **Action**: Added 6 `Audit`/`Ops` endpoints to `api/openapi.yaml` + regenerated `web/src/api/schema.d.ts`; added `internal/store/store_ops_audit.go`, `internal/httpapi/ops_audit_handlers.go`, and `internal/endpoint/ops_audit_postgres_test.go` (**`89/89` OpenAPI operations**, `-race`, `45.27s`); added `OpsDashboardView.vue`, `AuditExplorerView.vue`, `DesignDocsView.vue`, `admin-ops.spec.ts`, `admin-ops-audit.spec.ts`, JA/EN i18n keys, `docs/{en,jp}/database/schema.md`, `README.md`, `README.ja.md`, and `aidlc-docs/aidlc-state.md`.

## 2026-12-28T09:23+09:00 — `U8-C1`: Strict 3-Layer CSS Token, `tabular-nums`, A4 Print & DRY Composable/Component Sweep (`unit/8-design-and-i18n-polish`)
- **User Approval**: *"continue — start Unit 8 (`unit/8-design-and-i18n-polish`) and enforce a strict, Principal-level frontend engineering bar across every chunk (`U8-C1`–`U8-C5`)."* (`2026-12-28T08:59:13+09:00`).
- **Skills Audit**: Verified all Unit 8 governing skills (`design-system`, `ui-ux-pro-max`, `design`, `brand`, `ui-styling`, `vue-components`) present in `.agents/skills/` (no manufactured `chore(skills)` commit per Hard Rule #5). Branched `unit/8-design-and-i18n-polish` from merged `main` (`eeb35dc`, PR #9).
- **Action**:
  1. Upgraded `web/src/styles/tokens.css` across all 3 layers (preserving the 7 brand primitives mirrored in `internal/mail/palette.go`, adding WCAG 2.1 AA companion primitives `--primitive-moss-deep: #4a5a3a` and `--primitive-vermillion-deep: #9e2d0d` so every text/surface pair achieves `>= 5.42:1`, adding border/tracking/sizing/table/dialog/toast/print Layer 3 tokens, global `tabular-nums` on `table td`, `input[type='number']`, `.mono`, `[data-tabular]`, global `:focus-visible` outlines across `button`, `input`, `select`, `textarea`, `a`, and `@page { size: A4 portrait; margin: 12mm }`).
  2. Extracted composables `useDelegations.ts`, `useAdminOps.ts`, `useAuditExplorer.ts`, and `useDesignDocs.ts` eliminating direct `getActiveApiClient()` calls from all 4 Unit 6/7 views (`vue-components` Rule 2).
  3. Deduplicated `currencyYen` into `useFormatters.ts` (replacing 4 copy-pasted `formatYen` helpers) and replaced raw `locale ===` ternaries across views/components with `useLocalized().pick(...)` (ensuring empty English strings fall back to Japanese).
  4. Decomposed oversized views into focused presentational child components (`ChainPreviewPanel.vue`, `RequestTimelinePanel.vue`, `RequestWatchersPanel.vue`, `RequestCommentsPanel.vue`, `SecurityProfileCard.vue`, `PasskeyManagerCard.vue`, `PasswordChangeCard.vue`) preserving every `data-testid`.
  5. Fixed real defects discovered in audit: `@update:offset` → `@update:page` pagination bindings in `PendingDashboardView.vue`, `RequestsListView.vue`, and `AuditExplorerView.vue`; non-existent `--color-text-secondary` in `TierLabelsForm.vue`; direct prop mutation in `ChainStepList.vue`; mobile single-column responsive rules on 2-column form grids; `@media print` chrome hiding on `App.vue`, `AuthenticatedShell.vue`, `ToastRegion.vue`, and `NotificationDrawer.vue`; and removed avoidable `as` casts and raw CSS unit literals across SFCs.
  6. Added unit tests in `admin-ops.spec.ts` (audit pagination `update:page`) and `locale-and-docs.spec.ts` (`useFormatters.currencyYen`).

## 2026-12-28T09:28+09:00 — `U8-C2`: Complete JA/EN Copy, Uniform States & `{placeholder}` Parity Spec (`unit/8-design-and-i18n-polish`)
- **User Approval**: *"continue — start Unit 8 (`unit/8-design-and-i18n-polish`) and enforce a strict, Principal-level frontend engineering bar across every chunk (`U8-C1`–`U8-C5`)."* (`2026-12-28T08:59:13+09:00`).
- **Action**:
  1. Audited all 620 leaf keys in `web/src/i18n/ja.json` and `web/src/i18n/en.json`: unified corporate Japanese department terminology (`部署` replacing 8 drifted `部門` occurrences across `fields`, `ops`, `titles`, and `errors.reason`), unified filter/retry action verbs (`絞り込む`, `再読み込み`), replaced ASCII `...` with typographic `…` (`admin.requestTypes.loading`, `savingButton`), and refined executive dashboard & modal titles (`Stale steps (≥ 72h)` / `滞留ステップ（72時間以上）`, `Departments missing leaders`, `Delete request type?` / `申請種別を削除しますか？`).
  2. Standardized ARIA `aria-live="polite"` loading and `role="alert"` error states on `RequestTypeEditView.vue` and `ChainBuilderView.vue` to match all other admin edit views.
  3. Added `web/src/__tests__/i18n-placeholder-parity.spec.ts` verifying 100% recursive key parity, non-empty leaves, zero ASCII `...`, exact `{placeholder}` interpolation variable sets, corporate Japanese terminology guard (`部署`), and static `t('...')` call-site resolution across every production `.vue` and `.ts` file.

## 2026-12-28T13:40+09:00 — `U8-C3`: WCAG AA Contrast, Keyboard Focus Traps & Non-Colour Status Audit (`unit/8-design-and-i18n-polish`)
- **User Approval**: *"continue"* (`2026-12-28T13:37:34+09:00`).
- **Action**:
  1. Extracted shared `getFocusableElements` and `trapDialogTabKey` helpers in `web/src/composables/useFocusManagement.ts` and refactored `ConfirmDialog.vue` to reuse them.
  2. Added `Tab`/`Shift+Tab` focus trapping, trigger focus restoration on close, and `aria-describedby` binding to `DecisionModal.vue`; added `Escape` dismiss and focus management/restoration with `onBeforeUnmount` cleanup to `NotificationDrawer.vue`.
  3. Added non-colour glyphs (`aria-hidden="true"`) alongside text on every remaining status/alert indicator: `.status-pill` (`●`/`○`) in `DepartmentTable.vue`, `RequestTypeTable.vue`, and `UserTable.vue`; stale wait chip (`▲`) in `PendingDashboardView.vue`; alert metric cards (`▲`) in `OpsDashboardView.vue`; and accessible `:aria-label` on icon-only reorder buttons in `ChainStepList.vue` with symmetric `ja.json`/`en.json` keys.
  4. Added `web/src/__tests__/a11y-status.spec.ts` proving non-colour glyph + text rendering across all 10 `StatusBadge` statuses, `ToastRegion`, and admin tables; automated WCAG 2.1 AA contrast (`>= 4.5:1`) across all 16 semantic foreground/background pairs in `tokens.css`; and keyboard focus trapping + focus restoration in `DecisionModal` and `NotificationDrawer`.

## 2026-12-28T13:42+09:00 — `U8-C4`: Playwright Locale Persistence, Keyboard Focus & Responsive Viewport Spec (`unit/8-design-and-i18n-polish`)
- **User Approval**: *"continue"* (`2026-12-28T13:37:34+09:00`).
- **Action**:
  1. Added `web/e2e/i18n-a11y.spec.ts` (zero `waitForTimeout`, deterministic `getByTestId` / ARIA assertions) testing live `JA` ↔ `EN` toggle persistence across `page.reload()` + `<html lang>` sync, keyboard `Escape` modal dismiss + trigger focus restoration on `ConfirmDialog`, desktop (`1280×800`) persistent sidebar vs mobile (`375×812`) collapsible drawer (`nav-toggle` `aria-expanded` + `Escape` focus return), and zero horizontal page overflow on mobile.
  2. Updated `web/e2e/smoke.spec.ts` QA banner colour assertion from `#D9481C` (`4.29:1`) to WCAG AA deep vermillion `#9E2D0D` (`rgb(158, 45, 13)`, `7.41:1`).
  3. Rebuilt `ringi-qa` (`make qa-up && make qa-seed`) and verified the full Playwright E2E suite (`make test-e2e`: `18 passed (14.0s)`).

## 2026-12-28T13:42+09:00 — `U8-C5`: Bilingual Screen Conventions, READMEs & Unit 8 Close-Out (`unit/8-design-and-i18n-polish`)
- **User Approval**: *"continue"* (`2026-12-28T13:37:34+09:00`).
- **Action**:
  1. Documented the locked Unit 8 design-token, i18n parity, WCAG 2.1 AA contrast, non-colour status glyph, and modal focus-management standards in both `docs/jp/screens/CONVENTIONS.md` and `docs/en/screens/CONVENTIONS.md` with identical structure and file parity.
  2. Updated `README.md` and `README.ja.md` roadmap (`U8` marked complete) and Status sections to reflect Unit 7 merged (`eeb35dc`, PR #9) and Unit 8 complete on `unit/8-design-and-i18n-polish`.
  3. Finalized `aidlc-docs/aidlc-state.md` and `aidlc-docs/audit.md` for Unit 8 close-out; verified `python3 scripts/check_screen_docs.py .` (`20/20`), `docs/en` ↔ `docs/jp` file parity, `make lint` (`0 issues.`), and full frontend gates before pushing `unit/8-design-and-i18n-polish`.

## 2026-12-28T15:08+09:00 — `U9 Step 0` & `U9-C1`: Full Route Security Hardening & 5-Department IDOR Matrix (`unit/9-hardening-and-demo-seed`)
- **User Approval**: *"continue — start Unit 9 (`unit/9-hardening-and-demo-seed`) and enforce a strict, Principal-level backend, security, testing, and documentation bar across every chunk (`U9-C1`–`U9-C6`)."* (`2026-12-28T14:42:49+09:00`).
- **Skills Audit**: Verified all Unit 9 governing skills (`go-security`, `go-postgres-testing`, `go-testing`, `go-observability`, `go-quality-gates`, `go-http-production`, `go-echo`, `go-logging`, `go-context`, `go-concurrency`, `go-config`) present in `.agents/skills/` (no manufactured `chore(skills)` commit per Hard Rule #5). Branched `unit/9-hardening-and-demo-seed` from merged `main` (`ddf9a2e`, PR #10).
- **Action**:
  1. Hardened `internal/httpapi/security_headers.go` with strict `Content-Security-Policy` (zero `'unsafe-inline'`, zero `'unsafe-eval'`), `Permissions-Policy`, `Cross-Origin-Opener-Policy: same-origin`, `Strict-Transport-Security` (in `production` or behind TLS/`X-Forwarded-Proto: https`), `Cache-Control: no-store` on `/api/v1*`, and `bodyLimitMiddleware` wrapping `http.MaxBytesReader` paired with `bindJSON` across all 26 JSON-binding handlers so chunked (`Content-Length: -1`) oversized bodies consistently return `413 Payload Too Large` (`payload_too_large`).
  2. Unified `registerDevToolsRoutes` in `internal/httpapi/server.go` onto `sessionGuard`, `csrfGuard`, and `requireRoleMiddleware(org.RoleCodeAdmin)` (removing the bespoke `requireAdmin` closure's conditional CSRF check) and eliminated swallowed errors in `ops_audit_handlers.go` and `store_notify.go`.
  3. Hardened `WorkflowStore.DecideStep`, `GetDetail`, and `ListPendingDashboard` (`internal/store/store_workflow.go`, `internal/store/queries/workflow.sql` + `make sqlc`, `internal/workflow/visibility.go`) to enforce IDOR `404` non-enumeration before step status checks (`409`/`403`), wire active proxy delegation routing/attribution (`step_instances.acted_on_behalf_of_id` + `audit_events.on_behalf_of_id`, proxy self-approval `403` ban, and immediate `404` revocation on expiry for untouched requests), and execute all in-transaction helper lookups on `tx` (`CatalogStore.WithTx`, `loadUserContextWith`) eliminating `pgxpool` connection-starvation deadlocks under 50-way concurrency.
  4. Added `TestRouteTable_ExhaustiveSecurityAudit` and `TestBodyLimit_EnforcesOnChunkedAndContentLengthStreams` in `internal/httpapi/security_headers_test.go` (enumerating all 80 authenticated `/api/v1` routes for `401` unauth, `401` `2fa_pending`, and `403` missing/forged CSRF) and `TestCrossDepartmentSecurityAndIDORMatrix` in `internal/endpoint/security_idor_matrix_postgres_test.go` across `Product` (2 Department Heads), `Sales`, `Customer Service`, `Finance & Admin`, and `Internal Audit` over real PostgreSQL (`-race`).

## 2026-12-29T09:50+09:00 — `U9-C2`: Concurrent Step-Transition Race (`SELECT ... FOR UPDATE`) & Go Fuzz Suite (`unit/9-hardening-and-demo-seed`)
- **User Approval**: *"continue"* (`2026-12-29T09:48:32+09:00`).
- **Action**:
  1. Hardened `internal/audit/csv.go` (`SanitizeCSVCell`) against leading `\n`, `\v`, `\f` and whitespace-prefixed formula triggers (`"   =HYPERLINK(...)"`), and added `FuzzSanitizeCSVCell` in `internal/audit/csv_fuzz_test.go` (`124,784` fuzz execs / `3s`, verifying zero unescaped formula prefixes and RFC 4180 + UTF-8 BOM streaming).
  2. Hardened `internal/workflow/comment_rule.go` (`ValidateSubstantiveComment`) to reject invalid UTF-8 and C0/C1 control characters (except `\t`, `\n`, `\r`) and strip/ignore invisible `unicode.Cf` zero-width format characters before enforcing `>= 10` runes, and added `FuzzValidateSubstantiveComment` in `internal/workflow/comment_fuzz_test.go` (`58,654` fuzz execs / `3s`).
  3. Added 25-round real-PostgreSQL concurrent step-transition race suite (`TestConcurrentStepTransitionRace_SelectForUpdateInvariants` in `internal/endpoint/concurrency_race_postgres_test.go`) firing simultaneous direct approve, duplicate approve, direct reject, direct return, applicant withdraw, proxy approve, and delegation revoke on the same active step (`-race`), plus deterministic `pg_stat_activity` row-lock serialization proof (`TestLifecycleTransitions_BlockOnRequestRowLock` in `internal/endpoint/row_lock_postgres_test.go`, proven to pass with `FOR UPDATE` and fail when `FOR UPDATE` is removed).

## 2026-12-29T10:03+09:00 — `U9-C3`: Request-ID Log Correlation, `pgx` Query Tracer & Gated Prometheus RED Metrics (`unit/9-hardening-and-demo-seed`)
- **User Approval**: *"continue"* (`2026-12-29T09:59:47+09:00`).
- **Action**:
  1. Added `internal/reqid/slog.go` (`reqid.AttrKey = "request_id"`, `reqid.NewSlogHandler`) wired in `cmd/ringi/main.go` so every context-aware `slog` call correlates `request_id` at top level without duplication, and hardened `internal/httpapi/request_id.go` to redact sensitive query-string parameters (`token`, `code`, `secret`, `password`, `email`, `csrf`, `session`, etc.) in HTTP access logs.
  2. Added `internal/store/tracer.go` (`store.NewQueryTracer` implementing `pgx.QueryTracer`) wired into `pgxpool` in `cmd/ringi/pool.go`: logs only `sqlc` query identifiers or leading SQL verbs (`db_op`), slow queries (`>= 200ms`) at `WARN`, and 5-character SQLSTATE `pg_code` on errors—never touching `data.Args`, inline SQL literals, or `PgError.Detail`/`Message`.
  3. Added stdlib-only Prometheus `0.0.4` RED `MetricsCollector` and `NewMetricsMux` in `internal/httpapi/observability.go` (strict closed `(method, route, status_class)` labels collapsing wildcards/UUIDs, `blockPublicMetricsMiddleware()` returning `404` on public `/metrics`), gated behind `METRICS_ADDR` in `internal/config/config.go` (`METRICS_ADDR != HTTP_ADDR`) with a dedicated internal `&http.Server` + graceful drain in `cmd/ringi/serve.go`, bilingual config docs + `.env*.example`, unit tests (`slog_test.go`, `tracer_test.go`, `observability_test.go`, `config_test.go`), and real-Postgres entrypoint smoke verification in `cmd/ringi/smoke_postgres_test.go`.

## 2026-12-29T10:20+09:00 — `U9-C4`: Multi-Department `US-23` Demo Seed Preset Over Unified Journey Engine (`unit/9-hardening-and-demo-seed`)
- **User Approval**: *"continue"* (`2026-12-29T09:59:47+09:00`).
- **Action**:
  1. Added `internal/testgen/preset_demo.go` + TDD `internal/testgen/preset_demo_test.go` and extended `internal/testgen/journeys_lifecycle.go` (`P1`–`P10`): defined shared typed constants for `PresetDemo` (`--preset=demo`), `PROD` (2 Department Heads: Ren Tanaka & Yui Watanabe), `SALES`, `CS`, `FIN`, `AUDIT`, all 10 `US-23` corporate personas (+ Product engineer & CS Department Head), 4 request types (`EXPENSE`, `PURCHASE`, `LEAVE`, `GENERAL`) with `>= ¥100,000` Department Head routing, and fail-closed `ValidatePresetExecution` strictly blocking `APP_ENV=production` even if `testdataEnabled` were forced true.
  2. Made `WorkflowStore.WithClock` concurrency-safe (returning a shallow copy instead of mutating `s.clock` in place), added `DeleteDelegationsByIDs` (`CleanerOrderDelegation = 40`) + `GetRequestIDByTitle` in `internal/store/queries/testdata.sql` (`make sqlc`) and `internal/store/testdata_store.go`, and wired real-service `cmd/ringi/demo_adapter.go` into `buildTestdataRegistry`, `cmd/ringi/testdata.go` (`--preset=demo` + concurrency-safe `FOR UPDATE SKIP LOCKED` inline `ProcessNext`), and `Makefile` (`demo-seed` + `qa-seed`).
  3. Verified TDD unit tests (`go test -short -race ./internal/testgen/...`) and full real-PostgreSQL `-race` suite in `cmd/ringi/qa_seed_postgres_test.go` (`TestDemoPreset_SeedsAll10PersonasP1ToP10IdempotentlyAndCleansBatch` + `TestRunGenerateTestDataCLI_StrictlyBlockedInProduction`).

## 2026-12-29T16:37+09:00 — `U9-C5`: Parallel Multi-Persona Playwright E2E Matrix & Hard CI Merge Gates (`unit/9-hardening-and-demo-seed`)
- **User Approval**: *"continue"* (`2026-12-29T16:16:39+09:00`).
- **Action**:
  1. Added `web/e2e/persona-matrix.spec.ts` (strict TypeScript, zero `any`, zero `waitForTimeout`, `retries: 0`) covering all 10 `US-23` personas and `P1`–`P10` lifecycle scenarios in parallel against seeded `ringi-qa` (`:8090`): Sales threshold chain preview (`¥99,999` 2 steps vs `¥100,000` 3 steps), substantive rejection rationale & decided A4 print view (`P3`, `P4`), `Q1=B` Cycle-2 direct-resume (`P6`), Product Co-Head supervisory visibility & cross-department `404` IDOR probes (`P3`, `P9`), CS `> 72h` stale step badge + `step.stale_reminded` notification (`P9`) + withdrawn `P7`, Sales proxy delegation notification + active proxy queue + `P8` proxy attribution + `P10` selective CC watcher, Finance early watcher (`P2`) + `P8` queue + `404` on CS Leave `P9`, Workflow Admin catalog/departments access vs `403`/toast on users & audit, System Manager Ops alerts + bilingual `/admin/docs`, and read-only Internal Auditor cross-department visibility + UTF-8 BOM CSV export.
  2. Fixed a real RBAC permission-code defect caught by the persona matrix in `web/src/components/layout/AuthenticatedShell.vue:51` and `web/src/router/index.ts:91` (plus `docs/{jp,en}/screens/user/USR-WF-02-requests-list.md` and `docs/{jp,en}/screens/README.md` + regression test in `web/src/__tests__/app-shell.spec.ts`): aligned `'requests:read_dept_subordinates'` to the canonical database/OpenAPI permission `'requests:read_department_subordinates'` so managers and department heads can access `/requests/department`.
  3. Set `retries: 0` in `web/playwright.config.ts`, enforced `--fail-on-flaky-tests && test ! -f e2e/.flaky-detected.json` in `Makefile` (`test-e2e`), unified `.github/workflows/ci.yml` (`vulncheck` -> `make vulncheck`), and added the non-bypassable `merge-gate` CI job (`needs: [lint, test, vulncheck, frontend, e2e]`, `if: always()`). Verified `make vulncheck` (`0` vulnerabilities) and consecutive parallel runs of `make test-e2e` (`26 passed` in `22.7s` and `17.9s`, `0` retries).

## 2026-12-29T16:40+09:00 — `U9-C6`: Bilingual Security, Observability & Demo-Seed Docs + Unit 9 Close-Out (`unit/9-hardening-and-demo-seed`)
- **User Approval**: *"continue"* (`2026-12-29T16:16:39+09:00`).
- **Action**:
  1. Documented Unit 9 HTTP security headers/CSP, `1 MiB` `http.MaxBytesReader` body limits, route-wide `2fa_pending`/CSRF isolation, end-to-end `X-Request-Id` `slog` + PII-redacted `pgx.QueryTracer` correlation, and internal `METRICS_ADDR` Prometheus RED metrics (`404` on public `/metrics`) in `docs/jp/architecture/system-architecture.md` and `docs/en/architecture/system-architecture.md`.
  2. Updated `docs/jp/operations/local-setup.md` and `docs/en/operations/local-setup.md` with `make demo-seed` (`--preset=demo`, fail-closed block in `APP_ENV=production`), `make qa-seed` (`--preset=demo`), optional internal `METRICS_ADDR`, WCAG AA QA banner colour (`#9E2D0D`), and the non-bypassable `make test-all` + `make vulncheck` CI merge gates.
  3. Updated `README.md`, `README.ja.md`, `aidlc-docs/aidlc-state.md` (`U9` marked complete), and `aidlc-docs/audit.md`; verified `docs/en` ↔ `docs/jp` file parity, `check_config_docs.py`, `check_screen_docs.py`, `make lint`, `make vulncheck`, and full `make test-all` (`test-unit` + `test-endpoint` `-race` + `test-e2e`).


## 2026-12-29T23:45+09:00 — `U10 Step 0` & `U10-C1`: Final Bilingual `docs/en/` & `docs/jp/` Accuracy Reconciliation (`unit/10-docs-and-closeout`)
- **User Approval**: *"perform unit 10 now"* (`2026-12-29T23:32:47+09:00`).
- **Skills Audit**: Verified all Unit 10 governing skills (`brand`, `design`, `design-system`, `go-quality-gates`) present in `.agents/skills/` (no manufactured `chore(skills)` commit per Hard Rule #5). Pulled merged `main` (`9a23df9`, PR #11) and branched `unit/10-docs-and-closeout`.
- **Action**:
  1. Reconciled `docs/{jp,en}/database/schema.md` against all 9 shipped migrations (`00001_init_system_meta.sql` through `00009_audit_indexes.sql`): added previously omitted `00004_hash_csrf_token.sql` (`sessions.csrf_token_hash BYTEA`) and `00005_auth_throttles.sql` (`auth_throttles`), updated ER diagram 1 (`SESSIONS`, `AUTH_THROTTLES`), and updated ER diagram 2 (`DELEGATIONS`, `NOTIFICATIONS`, `STEP_INSTANCES.acted_on_behalf_of_id` & `reminded_at`).
  2. Reconciled `docs/{jp,en}/architecture/api.md` against all `89` shipped OpenAPI 3.1 operations: expanded the server-side pagination table from 3 Unit 2 endpoints to all 12 paginated list endpoints across Units 2–7 and added §6 summarizing all `89` operations and the 3-tier (`auth` / `mutation` / `read`) rate-limiting model.
  3. Reconciled `docs/{jp,en}/operations/qa-e2e.md` (`--preset=demo` 5-department / 10-persona / `P1`–`P10` seed, `retries: 0` `--fail-on-flaky-tests`, and the complete 13-file / 26-test E2E inventory) and `docs/{jp,en}/operations/admin-recovery.md` (documenting transactional `login_email` `auth_throttles` lockout clearance in `RecoverAdmin`).
  4. Added the 4 remaining bilingual screen design docs (`ACCT-02-delegation-settings.md`, `ADM-OPS-01-ops-dashboard.md`, `ADM-AUD-01-audit-explorer.md`, `ADM-DOC-01-design-docs.md`), updated `SYS-01-authenticated-shell.md` with all Unit 3–7 navigation `data-testid`s, and updated `docs/{jp,en}/screens/README.md` so all 24 design docs (covering 100% of routes in `web/src/router/index.ts`) pass `scripts/check_screen_docs.py`.

## 2026-12-29T23:55+09:00 — `U10-C2`: Evolve Planning READMEs into Bilingual `v1.0.0` Product Docs With Screenshots & Skill Attribution (`unit/10-docs-and-closeout`)
- **User Approval**: *"perform unit 10 now"* (`2026-12-29T23:32:47+09:00`).
- **Action**:
  1. Captured 8 localized `1280×800` QA showcase screenshots (`pending-dashboard.png`, `request-print.png`, `ops-dashboard.png`, `audit-explorer.png` across `docs/assets/en/` and `docs/assets/jp/`, restoring persona locales to `ja` afterward) from the live `US-23` `--preset=demo` QA stack (`:8090`), outside `docs/{en,jp}` so `docs/embed.go` binary size and `docs/en` ↔ `docs/jp` parity remain untouched.
  2. Rewrote `README.md` and `README.ja.md` from planning tense into complete `v1.0.0` product documentation: problem statement, shipped `v1.0.0` capabilities walkthrough, 6-screen localized visual tour, Mermaid system architecture & security/observability summary, explicit **Skill-Governed Engineering Attribution** mapping all 20 Go skills from `spiderb59/go-agent-skills` (`v1.2.1`) and 6 frontend/design-system skills to concrete Ringi subsystems, `US-23` 13-account corporate demo login table, verification gates, living bilingual docs index, and completed `U0`–`U10` roadmap.

## 2026-12-30T00:00+09:00 — `U10-C3`: Author `v1.0.0` `CHANGELOG.md` Covering `U0`–`U10` & `ADR-001`–`ADR-020` (`unit/10-docs-and-closeout`)
- **User Approval**: *"perform unit 10 now"* (`2026-12-29T23:32:47+09:00`).
- **Action**:
  1. Authored `CHANGELOG.md` for `v1.0.0` (`2026-12-29`) documenting every unit milestone (`Bootstrap`, `U0`–`U10`, including `U1-QA`, `U2.1`, and continuous fulfillment of `U4B` via `D0`–`D7` + per-unit bilingual docs), shipped domain/UI/security/observability/QA capabilities, all 9 embedded `goose` migrations (`00001_init_system_meta.sql` – `00009_audit_indexes.sql`), the `89`-operation OpenAPI 3.1 contract & 12 paginated endpoints, and the complete Architectural Decision Record index (`ADR-001`–`ADR-020` + Gate 0 `Q1=B, Q2=B, Q3=A, Q4=B`).

## 2026-12-30T00:10+09:00 — `U10-C4`: Final AIDLC Close-Out Verification Sweep & `v1.0.0` Execution State Completion (`unit/10-docs-and-closeout`)
- **User Approval**: *"perform unit 10 now"* (`2026-12-29T23:32:47+09:00`).
- **Action**:
  1. Rebuilt `ringi-qa` (`make qa-up`) embedding the reconciled `U10-C1` bilingual `docs/{jp,en}` specifications (`24/24` screen design docs) and re-verified idempotent `make qa-seed` (`--preset=demo`, `registered_patterns: 12`, `status: "completed"`).
  2. Executed the full `v1.0.0` close-out verification sweep across all static, vulnerability, unit, PostgreSQL `-race` integration, and parallel browser E2E gates:
     - `make lint` → `0 issues.` (`gofmt`, `check_go_version.py` Go `1.26`, `check_ctx.py`, `check_config_docs.py` + 5 unit tests, `check_screen_docs.py` `24/24` screen docs, `go vet ./...`, `golangci-lint` v2.15.0 incl. `depguard` & `gosec`, `go test -short -race ./...`, `docs/en` ↔ `docs/jp` file parity diff empty, `validate-tokens.cjs` `0` violations, `vue-tsc --noEmit` clean, Vitest `20` files / `93` tests passed).
     - `make vulncheck` (`govulncheck ./...`) → `No vulnerabilities found. Your code is affected by 0 vulnerabilities.`
     - `make test-all` → exit `0`:
       - `make test-unit` (`go test -short -race ./...` + Vitest `20/20` files, `93/93` tests in `3.36s`).
       - `make test-endpoint` (`go test -race ./...` over `testcontainers-go` `postgres:17-alpine`: `cmd/ringi` `36.630s`, `internal/endpoint` `306.854s`, `internal/httpapi` `2.154s`, all domain/store packages green, `89/89` OpenAPI operations, 5-department IDOR matrix, `SELECT ... FOR UPDATE` race suites).
       - `make test-e2e` (`npx playwright test --fail-on-flaky-tests`, `5` parallel workers, `retries: 0`, `! -f e2e/.flaky-detected.json`): **`26 passed (17.8s)`**.
  3. Marked all checklist milestones (`Bootstrap`, `U0`–`U10`, including continuous fulfillment of `U4B`) complete in `aidlc-docs/aidlc-state.md` with empty Known Failures Register, closing out AI-DLC Construction for `v1.0.0` pending Shital's final PR review and merge.

## 2026-12-30T06:15+09:00 — Post-`U10` Fix: Mermaid Syntax in READMEs & Live Markdown + Mermaid Rendering in `/admin/docs` (`fix/docs-markdown-mermaid`)
- **User Approval**: *"lets fix thsi also / md diagram are not dispalyed as md in docs section can we make it work also"* (`2026-12-30T06:07:35+09:00`).
- **Action**:
  1. Fixed GitHub Mermaid parse errors in `README.md` and `README.ja.md` by quoting all flowchart edge labels (`-->|"..."|`) and removing unquoted parentheses inside edge labels.
  2. Added `web/src/utils/markdown.ts` (safe GFM Markdown renderer over `marked` stripping leading YAML front matter, dropping raw HTML blocks/tags, enforcing strict URL scheme allowlists, and splitting fenced `mermaid` blocks into typed segments) and `web/src/components/docs/MermaidDiagram.vue` (lazy-loaded `mermaid` rendering SVG into `data:image/svg+xml` `<img>` tags so diagrams render cleanly under the strict zero-`'unsafe-inline'` `Content-Security-Policy` with zero script execution risk).
  3. Updated `web/src/views/admin/DesignDocsView.vue` to render formatted Markdown prose/tables/code and live Mermaid diagrams using `tokens.css` variables exclusively (`0` token violations), added symmetric `docsViewer.diagramAlt` i18n keys, updated `docs/{jp,en}/screens/admin/ADM-DOC-01-design-docs.md`, added `web/src/__tests__/mermaid-docs-syntax.spec.ts` validating every Mermaid block across `README.md`, `README.ja.md`, and `docs/{en,jp}/**/*.md`, and extended `web/e2e/admin-ops-audit.spec.ts` to assert live `<h1>` + `<img data-testid="mermaid-diagram">` (`naturalWidth > 0`) rendering in Chromium.
