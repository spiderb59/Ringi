[English](README.md) | [日本語](README.ja.md)

# Ringi

Ringi — an approval workflow engine （稟議システム） for the approvals that still run on email and spreadsheets.

## The Problem

In many companies, multi-step internal approvals — manager → section chief （課長） → department head （部長） → finance （経理） — still run over email threads and shared spreadsheets. Three recurring failures follow:

- **The stall**: A request sits unread in an inbox or buried in a tab while an approver is in meetings or on leave. There is no shared queue ordered by how long items have been waiting, and no automatic nudge when a step goes untouched for days.
- **The missing trail**: When an approver sends a request back for revision （差し戻し） rather than rejecting it outright, or approves on a colleague's behalf, the reasoning splinters across side emails and chat messages. Months later, nobody can reconstruct why an exception was granted or who signed off at each step.
- **The unanswerable "where is my request?"**: Neither the applicant waiting to book a purchase nor finance closing the month can look in one place and see whose desk a request is sitting on right now and how long it has been there.

Ringi replaces ad-hoc email and spreadsheet routing with an explicit, auditable approval engine built around Japanese corporate approval flows.

## What Will Be Built (v1)

- **Multi-department organisation & department-chain IDOR**: Users are classified department-wise across multiple departments (Product, Sales, Customer Service, Finance & Admin, Internal Audit) and tiers (`employee`, `manager`, `department_head` — supporting multiple Department Heads across and within departments). Request visibility follows the upward department chain and explicit workflow steps (`404` against peer, subordinate, or cross-department IDOR probes).
- **Mandatory 2FA & managed RBAC**: Two-factor sign-in via **Email OTP** (wired to **Mailpit** locally) or **Passkeys (WebAuthn)** set up from the user's/admin's own account, paired with database-managed Role-Based Access Control (`applicant`, `approver`, `workflow_admin`, `auditor`, `admin`, and custom roles).
- **Admin-configured request types**: Expense （経費）, leave （休暇）, purchase （購買）, and a generic request type. Each type defines a title, common fields (title, amount, reason/details), type-specific fields, and an approval chain.
- **Ordered approval chains**: Each step targets either a named user or an organisational role (`applicant_section_chief`, `applicant_department_head`, `finance_approver`), strictly prohibiting self-approval.
- **Data-driven amount rule**: Chains can carry an amount threshold — for example, requests at or above ¥100,000 automatically insert the applicant's Department Head approval step. Threshold routing is stored and evaluated as chain data, not hardcoded inside HTTP handlers.
- **Return vs. proper-comment reject**: Requests move through `draft` → `submitted` → `in review` (step by step) → `approved`, `rejected` （却下）, or `returned` （差し戻し）. Both rejection and return enforce a proper, substantive written comment (`>= 10` characters). A return is not a rejection: the applicant revises and resubmits, resuming directly at the step that returned it (unless an amount edit changed the chain structure).
- **Delegation （代理承認）**: An approver going on leave assigns a delegate and an active period. During that window, pending steps route to the delegate, and the audit trail records that the delegate acted on the original approver's behalf.
- **Watchers / CC （参考共有）**: Applicants and authorised chain managers/approvers can copy colleagues in read-only mode (for example, Finance watching a purchase early or a teammate copied on a leave request), surfaced in a **"Shared with Me （参考共有）"** view with navbar notifications and full audit logging, without granting approval rights.
- **Pending-approvals dashboard & decided 稟議書 print view**: The home screen after sign-in — every request currently waiting on the user, sorted oldest-waiting first with live elapsed wait times and department badges. Applicants get **My Requests** (plus **Shared with Me** and same-department **Department Requests** for managers) with a full multi-cycle step timeline, plus a clean **Print View (`/requests/:id/print`)** with `@media print` A4 formatting and 決裁欄 approval stamp grid for decided (`approved` / `rejected`) requests.
- **Persistent navbar notification bar & stale reminders**: A persistent top-navbar notification bar displays a live unread count and an entry for **each and every workflow update** (assignment, resubmission, intermediate step progression, final approval, return, rejection, discussion comment, delegation change, and scheduled `> 3 days` stale-step reminders). *(Workflow notifications are in-app only; SMTP/Mailpit is used strictly for 2FA login OTP codes.)*
- **Append-only audit trail & CSV export**: Every auth/2FA event, state transition, step action, watcher change, delegation event, and RBAC/admin change is recorded in an append-only audit table whose rows are never updated or deleted (enforced in both database schema trigger and application code), paired with a filterable Audit Explorer and streaming **Audit CSV export** (UTF-8 BOM + CSV formula-injection protection).
- **Actionable System Manager operational dashboard & explicit demo seed**: `/admin` is an operational command dashboard (stalled/blocked workflow triage with emergency delegation & manual reminder sweeps, department & chain readiness health checks, departmental flow matrix, 2FA/Passkey/session controls, and live governance stream — not a passive metric viewer), paired with an explicit CLI demo seed modelling a multi-department company across all states.

**Explicitly out of v1 scope**: drag-and-drop workflow builder (chains use structured admin forms), file attachments / receipt uploads, email or LINE notifications, multi-company tenancy, and native mobile apps (the web SPA is responsive).

## How It Will Be Built

### Stack

- **Backend**: Go (1.25+, current stable) + Echo v5, following stdlib-first idioms (`context`, `errors`, `log/slog`).
- **Database**: PostgreSQL via `pgx` v5 + `sqlc`, with `goose` sequential, append-only SQL migrations embedded into the binary (`//go:embed`). No ORM.
- **Frontend**: Vue 3 + Vite SPA embedded into the Go binary via `//go:embed` so one static binary serves both API and UI. Localised with `vue-i18n` — Japanese (`ja`) as the default locale and English (`en`) as the second locale.
- **Authentication, 2FA & RBAC**: Same-origin `httpOnly` session cookies with CSRF protection; `argon2id` passwords + mandatory 2FA (**Email OTP** via SMTP/Mailpit locally or **WebAuthn Passkeys**); database-managed RBAC + department-chain IDOR enforcement.
- **Contract-first REST API & Docker Swagger UI**: Every capability exposes its own dedicated RESTful endpoint (`GET`, `POST`, `PUT`, `DELETE` — with `audit_events` strictly `GET`-only), expanded unit by unit in `api/openapi.yaml` (OpenAPI 3.1), hosted interactively in Docker Swagger UI (`:8081`), and compiled into TypeScript client types (`openapi-typescript`).
- **Delivery**: Multi-stage Docker build + `docker-compose` local stack (`app :8080` + `postgres :5434` + `mailpit :8025` + `swagger-ui :8081`).
- **Design system**: Token-driven UI using paper `#F6F2EA`, ink `#1C2321`, pine `#2F4A3C`, moss `#71835C`, vermillion `#D9481C`, and sand `#E4DCC6`, set in `Fraunces` (display), `Plus Jakarta Sans` (UI), and `IBM Plex Mono` (tabular data). No gradients, no glassmorphism, no generic admin template, and status is never communicated by colour alone.

### Method

- **Full AIDLC with an Inception Gate**: Development follows AI-Driven Development Lifecycle (AIDLC) discipline tracked under `aidlc-docs/`. Unit 0 is a dedicated inception phase — user stories and acceptance criteria are drafted from real Japanese corporate personas and reviewed/edited directly by the author before any scaffolding or application code is written.
- **Skill-governed engineering**: All Go and backend work is governed by the author's [go-agent-skills](https://github.com/spiderb59/go-agent-skills) (`go-style-and-naming`, `go-error-handling`, `go-context`, `go-concurrency`, `go-http-production`, `go-echo`, `go-pgx-deep`, `go-sqlc-workflow`, `go-migrations-goose`, `go-postgres-testing`, `go-vue-spa-integration`, `go-docker-delivery`, `go-observability`, `go-quality-gates`, `go-security`, `go-config`, `go-logging`, `go-testing`, `go-project-layout`, `go-interfaces-and-design`). Frontend architecture, token layering, and accessibility reviews follow the author's frontend design-system and UX review skill set.
- **Test-Driven Development (TDD) & edge-case unit tests**: Every construction unit (`U1`–`U9`) follows `Red → Green → Refactor` — failing test cases are written first, with table-driven Go unit tests (`t.Run` + `go-cmp`, `testing/synctest`, `testing.F`) and Vitest frontend unit tests explicitly exercising currency-threshold boundaries, authorization/IDOR edges, concurrency races, and malformed inputs.
- **Branch & PR discipline**: After this initial bootstrap on `main`, no work is ever committed directly to `main`. Every unit (`U0`–`U10`) lives on its own feature branch with one pull request per unit, reviewed and merged exclusively by the author.
- **Living bilingual design docs (`docs/en` & `docs/jp`)**: Every unit updates bilingual Architectural Diagrams (local + production topology & flows), Database Schema Diagrams (updated per migration), and Screen Design Documents (User + Admin sides), embedded into the Go binary (`//go:embed`) and browsable inside the Admin Panel (`/admin/docs`).

## Quick Start (Local Dev & QA)

Full setup, port topology, test commands, and VPN/Docker troubleshooting are documented in [docs/en/operations/local-setup.md](docs/en/operations/local-setup.md).

```bash
# 1. Initialize .env.local and .env.qa with 256-bit SESSION_SECRET keys and start Dev (:8080)
make up

# 1b. Optional (development/QA only, strictly blocked in production): seed all 10 multi-department US-23 demo personas + P1-P10 requests
make demo-seed

# 1c. Optional (development only): seed a single system admin via env vars
DEV_ADMIN_EMAIL=<email> DEV_ADMIN_PASSWORD=<12+-char-password> make dev-seed-admin

# 2. Start the isolated QA environment (:8090, PostgreSQL :5435, Mailpit :8026) alongside Dev
make qa-up
make qa-seed

# 3. Optional: switch local Vite HMR (:5173) between QA (:8090) and Dev (:8080)
make fe-qa   # or: make fe-dev

# 4. Run unit tests, testcontainers PostgreSQL endpoint tests, and Playwright E2E smoke
make test-unit
make test-endpoint
make test-e2e
```

## Roadmap

- [x] **Bootstrap** — Blank repository, MIT `LICENSE`, `.gitignore`, and planning `README.md` / `README.ja.md` on `main`.
- [x] **U0** — Inception pack (personas, user stories, acceptance criteria, NFRs, architecture sketch, entity model draft, v1 scope line). Hard stop for author approval.
- [x] **U1** — Scaffold & QA Foundation (`U1-QA`): progressive Go layout, CI (`go vet` → `golangci-lint` → `go test -race`, `sqlc` drift check, frontend typecheck + build + Playwright smoke), `docker-compose` (Dev + isolated `ringi-qa` stack), embedded SPA skeleton with backend-driven QA banner, `goose` + `sqlc` walking skeleton, and journey test-data engine + ledger.
- [x] **U2** — Auth, mandatory 2FA (Mailpit OTP + WebAuthn passkeys), multi-dept users, managed RBAC, and `U2.1` Admin UX Foundation (sidebar shell, pagination, separate pages, pre-merge hardening).
- [x] **U3** — Request types + chain configuration (admin), including the amount-threshold rule as data (`55/55` OpenAPI operations, `ADM-CAT-01`..`03` docs & screenshots).
- [x] **U4** — Lifecycle core: submit → step engine → approve / reject / return / withdraw service, `Q1=B` direct-resume, watchers/CC, comments, decided-only `/print`, dept-chain IDOR (`404`), and `75/75` OpenAPI endpoint coverage (`-race`).
- [x] **U5** — Main screens: pending-approvals dashboard, scoped request lists (My / Shared CC / Department), compose form with live chain preview, multi-cycle timeline & comments, decided A4 print view, Playwright E2E, and `USR-WF-01`..`05` docs & screenshots.
- [x] **U6** — Delegation （代理承認）, persistent notification drawer, and `testing/synctest`-verified 72h stale-step reminder worker (`83/83` OpenAPI operations).
- [x] **U7** — Audit trail: composite indexes, read-only Audit Explorer, streaming UTF-8 BOM CSV export with formula-injection sanitization, Ops Command Dashboard, manual reminder sweep, and traversal-protected `/admin/docs` viewer (`89/89` OpenAPI operations).
- [x] **U8** — Design + i18n polish pass: strict 3-layer CSS tokens (`lint:tokens` = `0`, `tabular-nums`, A4 `@media print`), WCAG 2.1 AA contrast (`>= 4.5:1`), modal keyboard focus traps, non-colour status glyphs, full JA/EN copy & `{placeholder}` parity, and Playwright locale/a11y/responsive E2E (`18/18` passed).
- [x] **U9** — Hardening: `go-security` route-wide headers/CSP/`1 MiB` body limits/`2fa_pending`/CSRF audit, 5-department `testcontainers` IDOR & `SELECT ... FOR UPDATE` concurrency race suites, `testing.F` CSV/comment fuzzing, `X-Request-Id` `slog` + PII-redacted `pgx` tracer + internal `METRICS_ADDR` RED metrics, `--preset=demo` (`US-23`), parallel 26-spec Playwright persona matrix (`retries: 0`), and `make test-all` + `make vulncheck` CI merge gates.
- [ ] **U10** — Docs + close-out: evolve planning README into product `README.md` + `README.ja.md`, screenshots, architecture & skill attribution, `CHANGELOG.md`, and final AIDLC audit.

## Status

Status: Unit 9 (Security/IDOR Hardening, Observability, Multi-Department Demo Seed & Full E2E CI Gate) complete on `unit/9-hardening-and-demo-seed` — ready for PR review/merge (Unit 8 merged in PR #10 at `ddf9a2e`). Next: Unit 10 (Product Docs, `CHANGELOG.md` & Final Close-Out).

## Author

**Shital Mainali** — backend engineer based in Osaka, Japan. Builds and runs [Travel & Transit](https://travel-transit.com).

- GitHub: https://github.com/spiderb59
- LinkedIn: https://www.linkedin.com/in/shitalmainali

## License

[MIT](LICENSE)
