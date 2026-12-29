# Changelog

All notable changes to **Ringi （稟議システム）** are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [1.0.0] - 2026-12-29

Initial production-grade release of **Ringi**, a self-hosted, single-binary (`Go 1.26` + `Echo v5` + `pgx/v5` + `sqlc` + `goose` + embedded `Vue 3` SPA) corporate approval workflow engine built for multi-step Japanese organisational decision-making (`ja` default, `en` secondary).

### Unit Delivery Milestones (`Bootstrap`, `U0`–`U10`)

| Unit | Branch / Merge | Scope Delivered |
| --- | --- | --- |
| **Bootstrap** | `main` (`7aa7f72`, `124ada5`) | Repository initialization, MIT `LICENSE`, `.gitignore`, and bilingual planning READMEs (`README.md`, `README.ja.md`). |
| **`U0`** | `unit/0-inception` (PR #1, `6cec531`) | AI-DLC Inception Pack: 10 multi-department personas, `US-01`–`US-25` + `US-13B`, `NFR-1`–`NFR-10`, contract-first API design, `ADR-001`–`ADR-020`, Gate 0 decisions (`Q1=B, Q2=B, Q3=A, Q4=B`), and 66-chunk installment feeding plan. |
| **`U1` + `U1-QA`** | `unit/1-scaffold` (PR #2, `dd0e3ae`) | Walking skeleton & QA foundation: vendored 20 Go skills + 5 frontend skills, progressive Go layout (`cmd/ringi`, `internal/*`), `00001`–`00002` `goose` migrations, FK-free immutable `audit_events` + test-data ledger, `Clock`-injected `internal/testgen` journey engine, embedded Vue 3 SPA with backend-driven QA banner, Dev (`:8080`) + isolated `ringi-qa` (`:8090`) Docker stacks, and CI gates. |
| **`U2` + `U2.1`** | `unit/2-auth-2fa-users-rbac` (PR #4, `3091444`) | Two-stage authentication (`argon2id` + mandatory Email OTP / WebAuthn Passkeys), `httpOnly` cookie + HMAC CSRF sessions, multi-department hierarchy & managed RBAC (`00003`–`00005`), 3-tier rate limiting (IPv6 `/64`), advisory-locked last-admin safety & `ringi admin:recover`, RFC 5322 `multipart/alternative` HTML/text emails over TLS 1.2+, 38 localized `ErrorReason` codes, paginated sidebar admin UX, `gosec`, ESLint/Prettier, and `D0`–`D7` validated screen design docs + `1280×800` screenshots. |
| **`U3`** | `unit/3-request-types-and-chains` (PR #5, `0df8d24`) | Admin-configured request-type catalog (`00006_request_types_and_chains.sql`), structured JSON field definitions, data-driven `min_amount_yen` authority thresholds (`>= ¥100,000`), live chain preview, strict `Q2=B` self-approval ban, and `ADM-CAT-01`–`03` UI/docs (`55/55` OpenAPI operations). |
| **`U4`** | `unit/4-lifecycle-core` (PR #6, `d235c06`) | Multi-cycle workflow state machine (`00007_workflow_lifecycle.sql`), `Q1=B` direct-resume resubmission, `>= 10`-rune substantive comment rule (DB `CHECK` + domain), `US-13B` applicant withdrawal （取り下げ）, Watchers/CC （参考共有）, comments, decided `/print` payload, department-chain/step-chain/watcher IDOR (`404`), and `P1`–`P7`/`P10` journeys (`75/75` OpenAPI operations). *(Note: the standalone `U4B` bilingual docs pack milestone was continuously fulfilled via the `D0`–`D7` validator-enforced framework and per-unit bilingual docs commits across `U3`–`U10`.)* |
| **`U5`** | `unit/5-core-screens` (PR #7, `0ef61f4`) | Oldest-waiting-first Pending-Approvals Dashboard (`/pending`), scoped request lists (My / Shared CC / Department), compose/resubmit form with live chain preview & watcher picker, multi-cycle timeline, `@media print` A4 稟議書 view with 決裁欄 stamp grid, Playwright E2E, and `USR-WF-01`–`05` specs. |
| **`U6`** | `unit/6-delegation-notifications-reminders` (PR #8, `8d35670`) | Half-open `[starts_at, ends_at)` proxy delegation (`00008_delegations_and_notifications.sql`), `acted_on_behalf_of` attribution, in-app notification fan-out & drawer, `testing/synctest`-verified 72-hour stale-step reminder worker, and `P8`–`P9` journeys (`83/83` OpenAPI operations). |
| **`U7`** | `unit/7-audit-and-ops-dashboard` (PR #9, `eeb35dc`) | Composite audit indexes (`00009_audit_indexes.sql`), read-only Audit Explorer (`/admin/audit`), streaming UTF-8 BOM CSV export with formula-injection neutralization (`US-22`), Operational Command Dashboard (`/admin`) with idempotent reminder sweep, and traversal-protected `/admin/docs` viewer (`89/89` OpenAPI operations). |
| **`U8`** | `unit/8-design-and-i18n-polish` (PR #10, `ddf9a2e`) | Strict 3-layer CSS token enforcement (`0` violations, `tabular-nums`, `@media print` A4), WCAG 2.1 AA contrast (`>= 4.5:1`), modal keyboard focus traps, non-colour status glyphs (`a11y-status.spec.ts`), 100% JA/EN copy & `{placeholder}` parity (`i18n-placeholder-parity.spec.ts`), and responsive/locale E2E. |
| **`U9`** | `unit/9-hardening-and-demo-seed` (PR #11, `9a23df9`) | Exhaustive 89-operation security audit (`CSP`, `1 MiB` `http.MaxBytesReader`, `2fa_pending` isolation, CSRF), 5-department IDOR & `SELECT ... FOR UPDATE` concurrency race suites, `testing.F` fuzzing (`FuzzSanitizeCSVCell`, `FuzzValidateSubstantiveComment`), `request_id`-correlated `slog` + PII-redacted `pgx.QueryTracer` + internal `METRICS_ADDR` Prometheus RED metrics, `--preset=demo` (`US-23`), 26-test parallel Playwright E2E (`retries: 0`), and `make test-all` + `make vulncheck` CI merge gates. |
| **`U10`** | `unit/10-docs-and-closeout` | Final reconciliation of all `24/24` bilingual screen design docs, `00001`–`00009` ER schema, and `89`-operation API specs; `v1.0.0` product `README.md` & `README.ja.md` with localized QA screenshots and skill attribution; `CHANGELOG.md`; and final AIDLC close-out verification sweep. |

---

### Added Capabilities

#### Authentication, Mandatory 2FA & Managed RBAC
- Two-stage login requiring `argon2id` primary password verification (bounded concurrency semaphore) followed by either a 6-digit **Email OTP** (`5m` TTL, attempt lockout, resend cooldown) or a **WebAuthn / FIDO2 Passkey** (`sign_count` clone protection, self-service enrollment/rename/delete on `/account/security`).
- Isolated `ringi_2fa_pending` pre-auth cookie denied on all 80 non-2FA `/api/v1` endpoints; post-2FA `httpOnly`, `SameSite=Lax` `ringi_session` cookie paired with HMAC-SHA256 CSRF tokens (`sessions.csrf_token_hash`).
- Database-backed RBAC across 16 closed permissions (partitioned into 10 privileged administrative permissions and 6 workflow permissions) with actor-vs-target privileged-subset enforcement (`B1`), transaction-scoped PostgreSQL advisory-lock protection against removing/deactivating the last active `admin`, persistent `auth_throttles` lockout tracking, and idempotent CLI recovery (`RECOVER_ADMIN_CONFIRM=yes ringi admin:recover --email ...`).

#### Multi-Department Hierarchy & Department-Chain IDOR Isolation
- Multi-department directory (`departments`, `users`) supporting three tiers (`employee`, `manager`, `department_head`), multiple Department Heads within a single department, upward same-department `reports_to_id` cycle/tier validation (`422`), and optimistic-concurrency customisable bilingual tier labels (`GET`/`PUT /api/v1/tier-labels`).
- Strict by-ID visibility (`internal/workflow/visibility.go`): unsubmitted `draft` requests are visible only to `applicant_id`; submitted requests are visible only to `applicant_id`, upward managers/department heads strictly higher in `request.department_id`, instantiated `step_instances` assignees/actors, active `[starts_at, ends_at)` delegates for the active step, read-only Watchers (`request_watchers`), or holders of `requests:read_all_submitted` (`auditor`). All unauthorized probes return `404 Not Found`.

#### Request-Type Catalog & Data-Driven Approval Chains
- Structured request-type administration (`/admin/request-types`, `/admin/request-types/:id/chain`) with typed JSON `field_defs`, Yen `amount_policy` (`required`, `optional`, `none`), and atomic step-chain replacement.
- Pure data-driven chain resolver (`internal/catalog`) evaluating inclusive `min_amount_yen` thresholds (e.g., `>= ¥100,000` inserting `applicant_department_head`), built-in role targets (`applicant_section_chief`, `applicant_department_head`, `finance_approver`, `Q3=A`), live preview (`POST /api/v1/request-types/{typeId}/preview-chain`), and strict self-approval prohibition (`422`, `Q2=B`).

#### Multi-Cycle Workflow Lifecycle, Proxy Delegation & Notifications
- Complete request lifecycle (`draft` → `in_review` → `approved` / `rejected` / `returned` / `withdrawn`) serialized per request row via `SELECT ... FOR UPDATE`.
- Substantive rationale enforcement (`>= 10` visible UTF-8 runes after C0/C1 and `unicode.Cf` sanitization) on `return`, `reject`, and applicant `withdraw` (`US-13B`), enforced across Vue modals, Go domain validation, and PostgreSQL `CHECK` constraints.
- Multi-cycle direct-step resubmission (`Q1=B`): editing and resubmitting a `returned` request increments `current_cycle`, preserves Cycle 1 history, and resumes directly at the returning step unless an edited `amount_yen` alters the resolved step chain.
- Half-open `[starts_at, ends_at)` proxy approval delegations (`/account/delegations`) recording `acted_by_id` + `acted_on_behalf_of_id`, blocking proxy self-approval (`403`), and revoking access to untouched requests upon expiry/revocation.
- Read-only Watchers / CC (`request_watchers`), discussion comments (`comments`), transactional in-app `notifications`, and a deterministic `testing/synctest`-verified 72-hour stale-step reminder worker (`step_instances.reminded_at`).

#### User Interface, Formal Print Sheet, Audit & Operations
- Bilingual Vue 3 SPA (`ja` default, `en` secondary; `ringi.locale` resolution, dynamic `<html lang>` and document titles) styled strictly through 3-layer WCAG 2.1 AA CSS custom properties (`tokens.css`, `0` violations) and non-colour status glyphs.
- Oldest-first Pending Approvals Dashboard (`/pending`), scoped request lists (`/requests`, `/requests/watched`, `/requests/department`), multi-cycle detail timeline (`/requests/:id`), and decided-only `@media print` A4 稟議書 print view (`/requests/:id/print` with **決裁欄** stamp grid).
- Append-only `audit_events` protected by `trg_audit_events_immutable` (`BEFORE UPDATE OR DELETE`), filterable Audit Explorer (`/admin/audit`), streaming UTF-8 BOM CSV export with whitespace-aware formula-injection sanitization (`GET /api/v1/admin/audit-events/export.csv`), Operational Command Dashboard (`/admin`), and compile-time embedded Bilingual Design Docs Viewer (`/admin/docs`).

#### Security, Observability & QA Verification Harness
- Route-wide security headers (`Content-Security-Policy` without `'unsafe-inline'`/`'unsafe-eval'`, `Permissions-Policy`, `Cross-Origin-Opener-Policy`, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, conditional `Strict-Transport-Security`, and `Cache-Control: no-store` on `/api/v1*`) plus `1 MiB` `http.MaxBytesReader` body limits across all 26 JSON-binding handlers.
- End-to-end `X-Request-Id` correlation across structured `log/slog` JSON logs (with sensitive query-parameter redaction) and PII-redacted `pgx.QueryTracer` hooks, plus low-cardinality Prometheus `0.0.4` RED metrics isolated exclusively on `METRICS_ADDR` (`404` on public `/metrics`).
- Unified `Clock`-injected `internal/testgen` journey engine (`P1`–`P10` + `--preset=demo` 5-department / 13-account `US-23` corporate preset, fail-closed block in `APP_ENV=production`) with FK-free `testdata_records` batch cleanup, `20`-file / `93`-test Vitest suite, `testcontainers-go` (`postgres:17-alpine`) `-race` + `testing.F` fuzz suites, and a parallel `13`-file / `26`-test Playwright E2E merge gate (`retries: 0`, `--fail-on-flaky-tests`).

---

### Embedded Database Migrations (`migrations/00001`–`00009`)

| Migration | Tables / Objects Introduced |
| --- | --- |
| `00001_init_system_meta.sql` | `system_meta` key/value metadata table (`schema_baseline`, `default_locale`). |
| `00002_qa_foundation.sql` | Append-only `audit_events` + `trg_audit_events_immutable` (`prevent_audit_events_mutation()`), async `jobs`, `testdata_batches`, and `testdata_records` cleanup ledger. |
| `00003_auth_org_rbac.sql` | `departments`, `users` (`department_tier`, `reports_to_id`, `is_finance_approver`), `roles`, `permissions`, `role_permissions`, `user_roles`, `webauthn_credentials`, `auth_challenges`, `sessions`. |
| `00004_hash_csrf_token.sql` | Replaces plaintext session CSRF storage with `sessions.csrf_token_hash BYTEA` (`32`-byte SHA-256). |
| `00005_auth_throttles.sql` | `auth_throttles` (`scope`, `key_hash`) persistent failed-login & password-change lockout state. |
| `00006_request_types_and_chains.sql` | `request_types` (`amount_policy`, `field_defs JSONB`) and `workflow_steps` (`position`, `target_kind`, `target_role`, `min_amount_yen`). |
| `00007_workflow_lifecycle.sql` | `requests` (`current_cycle`, `returned_from_position`, `withdrawn` status), `step_instances` (10-char comment `CHECK`), `request_watchers`, and `comments`. |
| `00008_delegations_and_notifications.sql` | `delegations` (`[starts_at, ends_at)`, `revoked_at`), `step_instances.acted_on_behalf_of_id` & `reminded_at`, and `notifications`. |
| `00009_audit_indexes.sql` | Composite filter/pagination indexes on `audit_events` (`event_type`, `entity_type`, `actor_id`, `department_id`, `occurred_at DESC, id DESC`). |

---

### Contract-First OpenAPI 3.1 Surface (`89` Operations)

- **3 Operational / Spec Endpoints** (exempt from `/api/v1` tier limiter): `GET /healthz`, `GET /readyz`, `GET /api/openapi.yaml`.
- **86 Rate-Limited `/api/v1/*` Operations** enforced atomically at route registration (`TestRateLimiter_RouteCoverage` + `TestOpenAPI_RateLimit429Coverage`) across **`auth`**, **`mutation`**, and **`read`** token-bucket tiers, including **12 server-side paginated list endpoints** (`limit`/`offset`/`total`, escaped `ILIKE` search, whitelisted sort) and strictly `GET`-only compliance surfaces for `/api/v1/admin/audit-events*` and `/api/v1/admin/docs*`.

---

### Architectural Decision Record Summary (`ADR-001`–`ADR-020`)

| ADR | Decision Summary |
| --- | --- |
| **`ADR-001`** | Echo v5 + single static Go binary embedding Vue 3 SPA (`:8080`, Postgres `:5434`, Mailpit `:8025`, Swagger UI `:8081`, `Q4=B`). |
| **`ADR-002`** | `pgx/v5` + `sqlc` v2 + embedded sequential `goose` migrations (`0` ORM dependencies). |
| **`ADR-003`** | Mandatory two-factor authentication (Mailpit/SMTP Email OTP + WebAuthn Passkeys), `2fa_pending` isolation, and `httpOnly` `SameSite=Lax` cookie + CSRF sessions. |
| **`ADR-004`** | Multi-department hierarchy (including multiple Department Heads), database-managed RBAC, and department-chain/step-chain/watcher `404` IDOR isolation. |
| **`ADR-005`** | Data-driven `min_amount_yen` authority thresholds, locked organisational role targets (`Q3=A`), and strict `422` self-approval ban (`Q2=B`). |
| **`ADR-006`** | Substantive `>= 10`-rune return/reject comments and `Q1=B` direct-step resubmission preserving multi-cycle history. |
| **`ADR-007`** | Dynamic `[starts_at, ends_at)` proxy delegation evaluation with `on_behalf_of` attribution and post-expiry `404` revocation. |
| **`ADR-008`** | Transactional in-app notification fan-out for every workflow event and actionable `/admin` Operational Command Dashboard. |
| **`ADR-009`** | Dual-enforced append-only `audit_events` (PostgreSQL trigger + zero update/delete queries) and 3-layer JA/EN CSS token design system. |
| **`ADR-010`** | Read-only Watchers / CC （参考共有）, decided-only `@media print` A4 稟議書 print view, and formula-safe UTF-8 BOM Audit CSV export. |
| **`ADR-011`** | Contract-first per-unit OpenAPI 3.1 (`api/openapi.yaml`), Docker Swagger UI (`:8081`), and CI `openapi-typescript` drift gate. |
| **`ADR-012`** | Bilingual living design docs (`docs/jp/` & `docs/en/` in 1:1 parity) embedded via `//go:embed` and served read-only at `/admin/docs`. |
| **`ADR-013`** | Strict TDD (`Red → Green → Refactor`) over narrow consumer-side interfaces, table-driven `go-cmp`/`synctest`/`testing.F` tests, and Vitest specs. |
| **`ADR-014`** | Applicant withdrawal （取り下げ, `US-13B`） as a dedicated `>= 10`-rune terminal exit from `in_review`, distinct from approver `rejected`. |
| **`ADR-015`** | Dedicated `testdata_batches` + `testdata_records` cleanup ledger and FK-free `audit_events` UUID snapshots (zero test columns on business tables). |
| **`ADR-016`** | Same-origin relative `/api/v1/*` SPA calls with Vite proxy target switching (`make fe-qa` / `make fe-dev`) and `/api/v1/meta`-driven QA banner. |
| **`ADR-017`** | `TESTDATA_ENABLED`-gated async generation worker, injected domain `Clock` (zero timestamp-spoofing headers), and wait-by-default CLI. |
| **`ADR-018`** | Versioned `/api/v1/admin/dev-tools/testdata/*` (`404` when disabled) and lean `ringi-qa` stack (`:8090` / `:5435` / `:8026`) sharing Dev Swagger UI. |
| **`ADR-019`** | Streaming Audit CSV Export (`US-22`) retained in `v1.0.0` REST API and verified in Go/Playwright API tests without brittle browser file-dialog dependencies. |
| **`ADR-020`** | Unified journey generation engine (`ringi app:generate-test-data`) shared by QA E2E batches and the `--preset=demo` (`US-23`) multi-department seed. |
