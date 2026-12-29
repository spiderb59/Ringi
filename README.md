[English](README.md) | [日本語](README.ja.md)

# Ringi （稟議システム）

**Ringi (`v1.0.0`)** is a self-hosted, auditable corporate approval workflow engine （稟議システム） built for multi-step Japanese organisational decision-making — replacing ad-hoc email chains and shared spreadsheets with deterministic authority routing, mandatory two-factor authentication, strict department-chain IDOR isolation, and an immutable compliance trail.

---

## Why Ringi Exists

In many organisations, multi-step internal approvals — manager → section chief （課長） → department head （部長） → finance （経理） — still run over email threads and shared spreadsheets. Three recurring operational failures follow:

- **The stall**: A request sits unread in an inbox or buried in a spreadsheet tab while an approver is in meetings or on leave. There is no shared queue ordered by how long items have been waiting, and no automatic nudge when a step goes untouched for days.
- **The missing trail**: When an approver sends a request back for revision （差し戻し） rather than rejecting it outright, or approves on a colleague's behalf during leave, the reasoning splinters across side emails and chat messages. Months later, nobody can reconstruct why an exception was granted or who signed off at each step.
- **The unanswerable *"where is my request?"***: Neither the applicant waiting to book a purchase nor finance closing the month can look in one place and see whose desk a request is sitting on right now and how long it has been waiting there.

Ringi replaces ad-hoc routing with a single static Go + Vue 3 binary backed by PostgreSQL 17.

---

## Shipped `v1.0.0` Capabilities

- **Multi-Department Hierarchy & Department-Chain IDOR (`404`)**: Models multi-department organisations (`Product`, `Sales`, `Customer Service`, `Finance & Administration`, `Internal Audit`) across three tiers (`employee`, `manager`, `department_head` — supporting **multiple Department Heads** within a single department and customisable bilingual tier labels). Every by-ID lookup enforces upward department-chain, explicit workflow-step, active proxy-window, and read-only watcher visibility, returning `404 Not Found` against horizontal peer, downward subordinate, or cross-department IDOR probes.
- **Mandatory Two-Factor Authentication & Privileged-Subset RBAC**: Primary `argon2id` password verification issues only an isolated `ringi_2fa_pending` challenge cookie locked out of every non-2FA route. Full `httpOnly`, `SameSite=Lax` sessions with HMAC-derived `X-CSRF-Token` protection are issued only after **Email OTP** (RFC 5322 `multipart/alternative` HTML + plain-text via SMTP / Mailpit) or **WebAuthn Passkey** verification (with monotonic `sign_count` clone detection). Database-managed RBAC (`applicant`, `approver`, `workflow_admin`, `auditor`, `admin`, plus custom roles) enforces actor-vs-target privileged-permission subset rules, PostgreSQL advisory-lock protection on the last active admin, and operator break-glass recovery (`ringi admin:recover`).
- **Admin-Configured Request Types & Data-Driven Amount Thresholds**: Structured catalog for Expense （経費精算）, Purchase （購買稟議）, Leave （休暇・シフト申請）, Generic （汎用稟議）, and custom types with typed JSON field schemas (`text`, `number`, `date`, `select`) and amount policies (`required`, `optional`, `none`). Ordered steps target named users or organisational roles (`applicant_section_chief`, `applicant_department_head`, `finance_approver`) with data-driven `min_amount_yen` rules (e.g., `>= ¥100,000` automatically inserts the Department Head step), live chain preview, and a strict self-approval ban (`422`).
- **Multi-Cycle Lifecycle: Direct-Resume Return (`Q1=B`), Substantive Reject & Applicant Withdrawal (`US-13B`)**: Requests move through `draft` → `in_review` → `approved`, `rejected` （却下）, `returned` （差し戻し）, or applicant-initiated terminal `withdrawn` （取り下げ）. Return, rejection, and withdrawal all enforce substantive written rationales (`>= 10` visible UTF-8 runes after control/zero-width character sanitization, enforced in Vue, Go domain rules, and PostgreSQL `CHECK` constraints). Resubmitting a `returned` request increments the cycle counter while preserving Cycle 1 history and **resumes directly at the returning step** — unless an edited Yen amount alters the resolved chain structure. Concurrent step actions serialize cleanly via `SELECT ... FOR UPDATE`.
- **Time-Bounded Proxy Delegation （代理承認） & 72-Hour Stale Reminders**: Approvers delegate authority over `[starts_at, ends_at)` windows; proxy decisions stamp both the acting delegate and `on_behalf_of` principal across the timeline, formal print sheet, and audit ledger, prohibit proxy self-approval (`403`), and revoke access to untouched requests (`404`) the instant the window expires or is revoked. A `testing/synctest`-verified background worker dispatches idempotent reminders when active steps wait `>= 72h`.
- **Watchers / CC （参考共有） & In-App Workflow Notifications**: Authorised participants copy colleagues read-only on submitted requests, surfaced in **Shared with Me （参考共有）** (`0` decision privileges) alongside in-app workflow notifications for assignments, progression, returns, outcomes, comments, delegations, and stale reminders *(SMTP is reserved strictly for 2FA OTP emails)*.
- **Oldest-First Pending Queue & Decided A4 稟議書 Print Sheet**: Approvers land on `/pending` sorted oldest-waiting first (`activated_at ASC`) with elapsed wait badges (`▲` alert past 72h). Decided (`approved` / `rejected`) requests expose `/requests/:id/print` formatted via `@media print` for A4 filing with a formal **決裁欄** approval stamp grid (`409` guard on undecided requests).
- **Immutable Append-Only Audit Ledger, Safe CSV Export & Operational Command Dashboard**: Every authentication, lifecycle, delegation, watcher, and admin action writes transactionally to `audit_events` protected by a PostgreSQL `BEFORE UPDATE OR DELETE` exception trigger and FK-free UUID snapshots. `/admin/audit` provides filtered inspection and streaming UTF-8 BOM CSV export with formula-injection neutralization (`FuzzSanitizeCSVCell`). `/admin` surfaces live workflow/stale-step/missing-leader health alerts and manual reminder sweeps, while `/admin/docs` serves the embedded `docs/{jp,en}` specifications inside the running binary.

**Explicitly outside `v1.0.0` scope**: drag-and-drop canvas builder (chains use structured forms), file attachments, external email/chat workflow notifications, multi-company tenancy, and native mobile binaries (the web SPA is responsive down to `375px`).

---

## Visual Tour (`1280×800` QA Captures)

| Oldest-Waiting-First Pending Approvals (`/pending`) | Decided A4 稟議書 Print View & Stamp Grid (`/requests/:id/print`) |
| --- | --- |
| ![Pending Approvals Dashboard](docs/assets/en/pending-dashboard.png) | ![Decided Request Print View](docs/assets/en/request-print.png) |

| Data-Driven Amount-Threshold Chain Builder (`/admin/request-types/:id/chain`) | Mandatory Two-Factor Verification (`/login/2fa`) |
| --- | --- |
| ![Approval Chain Builder](docs/en/screens/admin/images/chain-builder.png) | ![Two-Factor Authentication](docs/en/screens/user/images/two-factor-email.png) |

| Operational Command Dashboard (`/admin`) | Append-Only Audit Explorer & CSV Export (`/admin/audit`) |
| --- | --- |
| ![Operational Command Dashboard](docs/assets/en/ops-dashboard.png) | ![Audit Explorer](docs/assets/en/audit-explorer.png) |

---

## Architecture & Technical Stack

```mermaid
flowchart LR
    Browser["Browser SPA<br/>Vue 3 + Pinia + vue-i18n (JA/EN)<br/>3-Layer WCAG AA CSS Tokens"] -->|"Same-Origin HTTPS<br/>httpOnly Cookie + X-CSRF-Token"| HTTP["Single Static Go 1.26 Binary (Echo v5)<br/>CSP + 1 MiB MaxBytes + 3-Tier Rate Limiter<br/>//go:embed web/dist + migrations + docs/{jp,en}"]
    HTTP --> Domain["Pure Domain Services<br/>internal/{auth,org,catalog,workflow,notify,audit,opsdash}"]
    Domain --> Store["PostgreSQL Store (pgx/v5 + sqlc)<br/>SELECT ... FOR UPDATE + Advisory Locks<br/>PII-Redacted pgx.QueryTracer"]
    Store --> PG[("PostgreSQL 17<br/>9 goose Migrations<br/>Immutable audit_events Trigger")]
    HTTP -->|"2FA Login OTP Only<br/>TLS 1.2+ / Mailpit"| SMTP["SMTP / Mailpit"]
    Scraper["Internal Prometheus Scraper"] -->|"METRICS_ADDR Only<br/>404 on Public HTTP_ADDR"| Metrics["RED Metrics Mux (/metrics)"]
```

- **Backend**: Go `1.26` + `github.com/labstack/echo/v5`, stdlib-first (`context`, `errors`, `log/slog`), strict `depguard` import boundaries enforced in CI (`cmd/ringi` is the sole wiring root; domain packages never import `net/http` or `internal/store`; `internal/mail` and `internal/reason` allow `$gostd` only).
- **Database**: PostgreSQL `17` via `pgx/v5` + `sqlc` v2 (`0` ORM dependencies) across 9 sequential embedded `goose` migrations (`00001_init_system_meta.sql` – `00009_audit_indexes.sql`).
- **Contract-First API**: `89` REST operations in [`api/openapi.yaml`](api/openapi.yaml) (OpenAPI 3.1), interactive Swagger UI on `:8081`, compile-time TypeScript client generation via `openapi-typescript`, and 3-tier token-bucket rate limiting (`auth`, `mutation`, `read`, keying IPv6 clients by `/64` prefix).
- **Security & Observability**: Strict `Content-Security-Policy` (zero `'unsafe-inline'`/`'unsafe-eval'`), `1 MiB` `http.MaxBytesReader` body limits across every JSON endpoint, end-to-end `X-Request-Id` correlation across `slog` JSON logs and PII-redacted `pgx.QueryTracer` hooks, low-cardinality Prometheus RED metrics isolated on `METRICS_ADDR`, and a `CGO_ENABLED=0` multi-stage Docker build targeting `gcr.io/distroless/static-debian12:nonroot`.
- **Editorial Design System**: Three-layer CSS custom properties (`primitive → semantic → component`) built on warm Japanese stationery tones — paper `#F6F2EA`, ink `#1C2321`, pine `#2F4A3C`, moss `#71835C`, WCAG AA deep vermillion `#9E2D0D`, and sand `#E4DCC6` — set in `Fraunces` (display), `Plus Jakarta Sans` (UI), and `IBM Plex Mono` (`tabular-nums` data). Zero gradients, zero hardcoded hex literals in components (`validate-tokens.cjs`), and every status pairs colour with a non-colour glyph (`●`, `◐`, `↩`, `✓`, `✕`, `⊘`, `▲`).

---

## Skill-Governed Engineering Attribution

Ringi was engineered end-to-end under explicit architectural and quality skills rather than ad-hoc code generation:

### Backend — [`spiderb59/go-agent-skills`](https://github.com/spiderb59/go-agent-skills) (`v1.2.1`, 20 Go Skills)

| Skill Group | Governing Skills | Concrete Impact on Ringi |
| --- | --- | --- |
| **Module & Package Architecture** | `go-project-layout`, `go-interfaces-and-design`, `go-style-and-naming` | Progressive `cmd/ringi` + `internal/*` layout (no `pkg/`, no DI frameworks or `init()` globals), 1–2 method consumer-side interfaces, and CI-enforced `.golangci.yml` `depguard` boundaries including `$gostd`-only `internal/mail` and `internal/reason`. |
| **PostgreSQL, Migrations & `sqlc`** | `go-migrations-goose`, `go-sqlc-workflow`, `go-pgx-deep`, `go-postgres-testing` | 9 append-only embedded `goose` migrations feeding `sqlc.yaml` v2 directly, `PgError` translation at the store boundary, `SELECT ... FOR UPDATE` step-decision locking, transaction-scoped advisory locks for last-admin safety, and real `postgres:17-alpine` `testcontainers-go` suites. |
| **HTTP, Echo v5 & SPA Embedding** | `go-http-production`, `go-echo`, `go-vue-spa-integration`, `go-config` | All 4 `http.Server` timeouts + graceful `SIGTERM` drain, `/healthz` & `/readyz` probes, atomic `rl.route(...)` tier registration verified against `api/openapi.yaml`, `//go:embed` SPA fallback (`/api/*` → JSON `404`), same-origin `httpOnly` cookie + CSRF auth, and fail-closed env validation in `internal/config`. |
| **Concurrency, Context, Errors & Logs** | `go-concurrency`, `go-context`, `go-error-handling`, `go-logging` | Bounded semaphores on Argon2id and SMTP, deterministic `testing/synctest` stale-reminder worker lifecycle, `ctx` first parameter check (`check_ctx.py`), stdlib `%w` sentinel mapping into 38 localized `ErrorReason` codes, and structured JSON `log/slog`. |
| **Security, Observability & Gates** | `go-security`, `go-observability`, `go-testing`, `go-quality-gates`, `go-docker-delivery` | `gosec` with zero blanket excludes, `govulncheck` CI merge gate, `http.MaxBytesReader` chunked-stream enforcement, `testing.F` fuzzing (`FuzzSanitizeCSVCell`, `FuzzValidateSubstantiveComment`), `request_id`-correlated `slog` + PII-redacted `pgx` tracer + internal `METRICS_ADDR` RED metrics, and distroless non-root container delivery. |

### Frontend & UX — Design-System & Component Skills

- **`design-system`, `brand`, `design`, `ui-styling`**: Established the three-layer CSS token hierarchy (`web/src/styles/tokens.css`) enforced on every commit by `validate-tokens.cjs` (`0` violations across all SFCs), mirrored light/dark email palette verification (`TestPaletteMatchesTokensCSS`), and formal `@media print` A4 稟議書 layout rules.
- **`ui-ux-pro-max` & `vue-components`**: Enforced thin `<script setup lang="ts">` route views over single-responsibility composables (`zero any`), WCAG 2.1 AA contrast (`>= 4.5:1`), modal keyboard focus traps with trigger restoration, non-colour status glyphs (`a11y-status.spec.ts`), and automated JA/EN key + `{placeholder}` parity (`i18n-placeholder-parity.spec.ts`).

---

## Quick Start (Local Dev & Isolated QA)

Full setup, environment configuration, and Docker/VPN troubleshooting live in [docs/en/operations/local-setup.md](docs/en/operations/local-setup.md) and [docs/en/operations/configuration.md](docs/en/operations/configuration.md).

```bash
# 1. Generate .env.local / .env.qa (with 256-bit random SESSION_SECRET) and boot Dev (:8080, Postgres :5434, Mailpit :8025, Swagger UI :8081)
make up

# 2. Seed the 5-department, 10-persona US-23 corporate demo across lifecycle patterns P1-P10 (blocked in APP_ENV=production)
make demo-seed

# 3. Optional: boot & seed the isolated QA stack (:8090, Postgres :5435, Mailpit :8026) alongside Dev
make qa-up
make qa-seed
```

### Seeded `US-23` Corporate Demo Accounts (`make demo-seed` / `make qa-seed`)

All demo accounts share local password **`RingiQA-Local-2026!`** and complete mandatory 2FA via **Mailpit** (`http://localhost:8025` for Dev `:8080`, `http://localhost:8026` for QA `:8090`) or self-enrolled WebAuthn Passkeys:

| Persona | Email | Department & Tier | RBAC Roles | Key Demo Scenarios |
| --- | --- | --- | --- | --- |
| **Takumi Kobayashi** （小林 拓海） | `takumi.kobayashi@ringi.local` | Product (`PROD`) · Manager | `admin`, `approver`, `applicant` | `/admin` Ops Command Dashboard, `/admin/docs`, users/RBAC, `P3` chain |
| **Ren Tanaka** （田中 蓮） | `ren.tanaka@ringi.local` | Product (`PROD`) · Dept Head #1 | `approver`, `applicant` | Primary Product Department Head (`>= ¥100,000` approvals) |
| **Yui Watanabe** （渡辺 結衣） | `yui.watanabe@ringi.local` | Product (`PROD`) · Dept Head #2 | `approver`, `applicant` | Co-Department Head supervisory visibility & cross-dept `404` isolation |
| **Hiroto Suzuki** （鈴木 大翔） | `hiroto.suzuki@ringi.local` | Product (`PROD`) · Employee | `applicant` | Decided `P3` (`¥240,000` GPU procurement) formal A4 print sheet |
| **Kenta Sato** （佐藤 健太） | `kenta.sato@ringi.local` | Sales (`SALES`) · Employee | `applicant` | `P1`–`P6`, `P8`, `P10` submissions, Cycle-2 `Q1=B` direct resume |
| **Misaki Takahashi** （高橋 美咲） | `misaki.takahashi@ringi.local` | Sales (`SALES`) · Manager | `approver`, `applicant` | Sales Section Chief queue + active delegation to Daichi Mori |
| **Daichi Mori** （森 大地） | `daichi.mori@ringi.local` | Sales (`SALES`) · Manager | `approver`, `applicant` | Active proxy approver (`P8` `acted_on_behalf_of`) & `P10` CC watcher |
| **Seiichi Yamamoto** （山本 誠一） | `seiichi.yamamoto@ringi.local` | Sales (`SALES`) · Dept Head | `approver`, `applicant` | `>= ¥100,000` Sales threshold approvals (`P4` rejection, `P6`, `P10`) |
| **Mei Yoshida** （吉田 芽衣） | `mei.yoshida@ringi.local` | Customer Service (`CS`) · Manager | `approver`, `applicant` | `P9` `> 72h` stale step alert (`▲`) & `step.stale_reminded` notification |
| **Sora Kato** （加藤 宙） | `sora.kato@ringi.local` | Customer Service (`CS`) · Employee | `applicant` | `P7` applicant withdrawal （取り下げ） & `P9` stale leave request |
| **Haruka Ito** （伊藤 遥） | `haruka.ito@ringi.local` | Finance (`FIN`) · Manager | `approver`, `applicant` | `finance_approver` final sign-off & `P2` early purchase CC watcher |
| **Ayaka Nakamura** （中村 彩香） | `ayaka.nakamura@ringi.local` | Finance (`FIN`) · Manager | `workflow_admin`, `applicant` | Request-type & approval-chain builder (`catalog:manage`) |
| **Kenji Fujimoto** （藤本 賢治） | `kenji.fujimoto@ringi.local` | Internal Audit (`AUDIT`) · Dept Head | `auditor` | Strictly read-only cross-dept visibility + `/admin/audit` CSV export |

---

## Verification & Quality Gates

```bash
make lint           # gofmt, Go version sync, ctx check, config/screen doc validators, go vet, golangci-lint (incl. depguard + gosec), go test -short -race, EN/JP parity, CSS tokens, vue-tsc, Vitest (20 files / 93 tests)
make vulncheck      # govulncheck ./... across Go stdlib and module dependencies
make test-unit      # Fast domain + frontend unit suites
make test-endpoint  # Full Go -race integration, concurrency, and 89/89 OpenAPI suite over testcontainers-go (postgres:17-alpine)
make test-e2e       # Parallel 26-test Playwright multi-persona E2E suite against ringi-qa (:8090) with retries: 0 and --fail-on-flaky-tests
make test-all       # Complete non-bypassable CI merge gate (test-unit + test-endpoint + test-e2e)
```

---

## Living Bilingual Documentation (`docs/en/` & `docs/jp/`)

Every specification below is maintained in strict 1:1 EN/JP file parity, verified on every commit, and embedded read-only into `/admin/docs`:

- **System Architecture & Security/Observability Flows**: [English](docs/en/architecture/system-architecture.md) · [日本語](docs/jp/architecture/system-architecture.md)
- **REST API, Pagination & Rate-Limiting Standard (`89` Operations)**: [English](docs/en/architecture/api.md) · [日本語](docs/jp/architecture/api.md)
- **Database Schema & Immutability Triggers (`00001`–`00009`)**: [English](docs/en/database/schema.md) · [日本語](docs/jp/database/schema.md)
- **Screen Design Catalog (`24` Validated Specs)**: [English](docs/en/screens/README.md) · [日本語](docs/jp/screens/README.md)
- **Local Setup, Operations & Configuration Reference**: [Local Setup (EN)](docs/en/operations/local-setup.md) · [環境構築 (JP)](docs/jp/operations/local-setup.md) · [Configuration (EN)](docs/en/operations/configuration.md) · [設定一覧 (JP)](docs/jp/operations/configuration.md)
- **QA E2E Harness, Admin Recovery & Email Templates**: [QA E2E (EN)](docs/en/operations/qa-e2e.md) · [Admin Recovery (EN)](docs/en/operations/admin-recovery.md) · [Email Templates (EN)](docs/en/operations/adding-an-email.md)
- **Architectural Decisions (`ADR-001`–`ADR-020`)**: [aidlc-docs/inception/decisions.md](aidlc-docs/inception/decisions.md)

---

## Completed `v1.0.0` Delivery Roadmap (`U0`–`U10`)

- [x] **Bootstrap** — Public repository initialization, MIT `LICENSE`, `.gitignore`, and bilingual planning READMEs on `main`.
- [x] **U0 — Inception Pack** — 10 multi-department personas, `US-01`–`US-25` + `US-13B`, `NFR-1`–`NFR-10`, contract-first API catalog, `ADR-001`–`ADR-020`, and Gate 0 author sign-off.
- [x] **U1 + U1-QA — Walking Skeleton & QA Foundation** — Go 1.26 + Echo v5 + `pgx/v5` + `sqlc` + `goose` (`00001`–`00002`), Vue 3 embedded SPA, isolated `ringi-qa` stack, `Clock`-injected `internal/testgen` journey engine + ledger, and CI gates.
- [x] **U2 + U2.1 — Auth, Mandatory 2FA, Multi-Dept Org, Managed RBAC & Admin UX** — `argon2id`, Mailpit OTP + WebAuthn Passkeys, `httpOnly` cookie + HMAC CSRF, 3-tier rate limiting, SMTP TLS 1.2+, localized `ErrorReason` mapping, and paginated sidebar admin shell.
- [x] **U3 — Request Types & Data-Driven Approval Chains** — Structured request-type catalog, `min_amount_yen` threshold chain builder, live chain preview, and strict `Q2=B` self-approval ban.
- [x] **U4 — Workflow Lifecycle Core & Department-Chain IDOR** — Multi-cycle state machine, `Q1=B` direct-resume return, `>= 10`-rune substantive comments, `US-13B` withdrawal, watchers/CC, comments, decided `/print`, and `P1`–`P7`/`P10` journeys.
- [x] **U5 — Core Workflow Screens & A4 Print Sheet** — Oldest-first `/pending` queue, scoped request lists, compose/resubmit form with live chain preview, multi-cycle timeline, and `@media print` A4 稟議書 view.
- [x] **U6 — Proxy Delegation, Notifications & Stale-Step Reminders** — Half-open `[starts_at, ends_at)` proxy routing, `acted_on_behalf_of` attribution, in-app notification fan-out, `testing/synctest` 72h reminder worker, and `P8`–`P9` journeys.
- [x] **U7 — Audit Explorer, Safe CSV Export, Ops Dashboard & `/admin/docs`** — Composite audit indexes, streaming UTF-8 BOM + formula-safe CSV export, `/admin` Ops Command Dashboard, and embedded `/admin/docs` viewer (`89/89` OpenAPI operations).
- [x] **U8 — Design System & JA/EN i18n Polish** — Strict 3-layer CSS token sweep (`0` violations), WCAG 2.1 AA contrast (`>= 4.5:1`), keyboard focus traps, non-colour status glyphs, and 100% JA/EN `{placeholder}` parity.
- [x] **U9 — Security/Concurrency Hardening, `US-23` Demo Seed & Full CI Merge Gate** — Exhaustive route CSP/`1 MiB` body-limit/`2fa_pending`/CSRF audit, 5-department IDOR & `SELECT ... FOR UPDATE` race suites, `testing.F` fuzzing, `request_id` `slog` + PII-redacted `pgx` tracer + internal `METRICS_ADDR` RED metrics, `--preset=demo`, and 26-test parallel Playwright E2E gate (`retries: 0`).
- [x] **U10 — Product Documentation, `CHANGELOG.md` & `v1.0.0` Close-Out** — Reconciled 24/24 bilingual screen & architecture specs, localized QA product showcase, skill attribution, `CHANGELOG.md`, and final AIDLC verification audit.

---

## Author

**Shital Mainali** — backend engineer based in Osaka, Japan. Builds and runs [Travel & Transit](https://travel-transit.com).

- GitHub: https://github.com/spiderb59
- LinkedIn: https://www.linkedin.com/in/shitalmainali

## License

[MIT](LICENSE)
