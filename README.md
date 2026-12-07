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

- **Admin-configured request types**: Expense （経費）, leave （休暇）, purchase （購買）, and a generic request type. Each type defines a title, common fields (title, amount, reason/details), type-specific fields, and an approval chain.
- **Ordered approval chains**: Each step targets either a named user or an organisational role (for example, the applicant's section chief).
- **Data-driven amount rule**: Chains can carry an amount threshold — for example, requests at or above ¥100,000 automatically insert an extra department-head approval step. Threshold routing is stored and evaluated as chain data, not hardcoded inside HTTP handlers.
- **Return vs. reject**: Requests move through `draft` → `submitted` → `in review` (step by step) → `approved`, `rejected` （却下）, or `returned` （差し戻し）. Both rejection and return require a comment, but a return is not a rejection: the applicant revises the request and resubmits to resume the approval chain.
- **Delegation （代理承認）**: An approver going on leave assigns a delegate and an active period. During that window, pending steps route to the delegate, and the audit trail records that the delegate acted on the original approver's behalf.
- **Pending-approvals dashboard**: The home screen after sign-in — every request currently waiting on the user, sorted oldest-waiting first with live elapsed wait times. Applicants get a matching **My Requests** view with a full per-request step timeline, comments, and step wait durations.
- **Stale-step reminders & in-app notifications**: A scheduled background job flags steps waiting longer than a configured threshold (default: 3 days) and notifies the approver in-app alongside lifecycle events (submitted-to-you, approved, rejected, returned, reminder).
- **Append-only audit trail**: Every state transition, step action, delegation event, and admin configuration change is recorded in an append-only audit table whose rows are never updated or deleted (enforced in both database schema and application code), paired with a filterable admin audit view (by request, actor, and date period).
- **Admin & explicit demo seed**: Admin screens for users, roles, request types, and chains, plus an explicit CLI demo seed (never run in production paths) modelling a two-department company with sample requests across states.

**Explicitly out of v1 scope**: drag-and-drop workflow builder (chains use structured admin forms), file attachments / receipt uploads, email or LINE notifications, multi-company tenancy, and native mobile apps (the web SPA is responsive).

## How It Will Be Built

### Stack

- **Backend**: Go (1.25+, current stable) + Echo v5, following stdlib-first idioms (`context`, `errors`, `log/slog`).
- **Database**: PostgreSQL via `pgx` v5 + `sqlc`, with `goose` sequential, append-only SQL migrations embedded into the binary (`//go:embed`). No ORM.
- **Frontend**: Vue 3 + Vite SPA embedded into the Go binary via `//go:embed` so one static binary serves both API and UI. Localised with `vue-i18n` — Japanese (`ja`) as the default locale and English (`en`) as the second locale.
- **Authentication & roles**: Same-origin `httpOnly` session cookies with CSRF protection; passwords hashed with `argon2id`/`bcrypt`; multi-role model (`applicant`, `approver`, `admin`).
- **Delivery**: Multi-stage Docker build + `docker-compose` local stack (`app` + `postgres`).
- **Design system**: Token-driven UI using paper `#F6F2EA`, ink `#1C2321`, pine `#2F4A3C`, moss `#71835C`, vermillion `#D9481C`, and sand `#E4DCC6`, set in `Fraunces` (display), `Plus Jakarta Sans` (UI), and `IBM Plex Mono` (tabular data). No gradients, no glassmorphism, no generic admin template, and status is never communicated by colour alone.

### Method

- **Full AIDLC with an Inception Gate**: Development follows AI-Driven Development Lifecycle (AIDLC) discipline tracked under `aidlc-docs/`. Unit 0 is a dedicated inception phase — user stories and acceptance criteria are drafted from real Japanese corporate personas and reviewed/edited directly by the author before any scaffolding or application code is written.
- **Skill-governed engineering**: All Go and backend work is governed by the author's [go-agent-skills](https://github.com/spiderb59/go-agent-skills) (`go-style-and-naming`, `go-error-handling`, `go-context`, `go-concurrency`, `go-http-production`, `go-echo`, `go-pgx-deep`, `go-sqlc-workflow`, `go-migrations-goose`, `go-postgres-testing`, `go-vue-spa-integration`, `go-docker-delivery`, `go-observability`, `go-quality-gates`, `go-security`, `go-config`, `go-logging`, `go-testing`, `go-project-layout`, `go-interfaces-and-design`). Frontend architecture, token layering, and accessibility reviews follow the author's frontend design-system and UX review skill set.
- **Branch & PR discipline**: After this initial bootstrap on `main`, no work is ever committed directly to `main`. Every unit (`U0`–`U10`) lives on its own feature branch with one pull request per unit, reviewed and merged exclusively by the author.

## Roadmap

- [x] **Bootstrap** — Blank repository, MIT `LICENSE`, `.gitignore`, and planning `README.md` / `README.ja.md` on `main`.
- [ ] **U0** — Inception pack (personas, user stories, acceptance criteria, NFRs, architecture sketch, entity model draft, v1 scope line). Hard stop for author approval.
- [ ] **U1** — Scaffold: progressive Go layout, CI (`go vet` → `golangci-lint` → `go test -race`, `sqlc` drift check, frontend typecheck + build), `docker-compose`, embedded SPA skeleton, `goose` + `sqlc` end-to-end walking skeleton.
- [ ] **U2** — Auth, users, roles, and admin user management.
- [ ] **U3** — Request types + chain configuration (admin), including the amount-threshold rule as data.
- [ ] **U4** — Lifecycle core: submit → step engine → approve / reject / return service with unit tests, plus HTTP API handlers.
- [ ] **U5** — Main screens: pending-approvals dashboard, my-requests list, request detail timeline, and comments.
- [ ] **U6** — Delegation （代理承認）, in-app notifications, and the scheduled stale-step reminder job.
- [ ] **U7** — Audit trail: system-wide transition event coverage review and admin audit view.
- [ ] **U8** — Design + i18n polish pass: design-token audit, UI/UX & accessibility review, full JA/EN coverage, empty / loading / error states, and waiting-time displays.
- [ ] **U9** — Hardening: `go-security` authorisation audit across all handlers, `testcontainers` PostgreSQL integration tests, and end-to-end persona verification against demo seed data.
- [ ] **U10** — Docs + close-out: evolve planning README into product `README.md` + `README.ja.md`, screenshots, architecture & skill attribution, `CHANGELOG.md`, and final AIDLC audit.

## Status

Status: planning. Inception has not started.

## Author

**Shital Mainali** — backend engineer based in Osaka, Japan. Builds and runs [Travel & Transit](https://travel-transit.com).

- GitHub: https://github.com/spiderb59
- LinkedIn: https://www.linkedin.com/in/shitalmainali

## License

[MIT](LICENSE)
