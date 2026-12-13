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
