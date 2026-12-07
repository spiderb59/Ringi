# Units of Work & Delivery Plan — Ringi

## Process Discipline (Hard Rules)

1. **Never commit to `main`**: Bootstrap (`LICENSE`, `.gitignore`, planning `README.md` / `README.ja.md`) was the sole direct-to-`main` work.
2. **Pull `main` before branching**: At the start of every unit, fetch and pull the author-merged `main` (`git checkout main && git pull origin main && git checkout -b unit/<N>-<slug>`).
3. **One branch and one Pull Request per unit (`U0`–`U10`)**: Never merge any PR — the author reviews and merges every PR himself.
4. **Hard Stop after `U0`**: No scaffolding or application code begins until the author reviews, edits (if needed), approves, and merges the `U0` Inception PR.
5. **Skills installed before code**:
   - At the start of **U1** (before writing any Go or Vue code): clone and install [`spiderb59/go-agent-skills`](https://github.com/spiderb59/go-agent-skills) (all 20 Go skills) and the 5 applicable frontend skills (`design-system`, `ui-ux-pro-max`, `design`, `brand`, `ui-styling` — excluding `banner-design` and `slides`) from `spiderb59/kafal-kids` (`develop`, `.agents/skills/`) into `.agents/skills/`.

---

## Dependency Graph

```mermaid
flowchart TD
    U0["U0: Inception Pack (HARD STOP for Author Approval)"] --> U1["U1: Scaffold & Walking Skeleton (:8080, PG :5434, Mailpit)"]
    U1 --> U2["U2: Mandatory 2FA (Mailpit OTP + Passkeys), Multi-Dept Users & Managed RBAC"]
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
- **Deliverables**: `aidlc-docs/inception/` (`personas.md` with 10 multi-department personas, `stories.md` with `US-01`–`US-21`, `requirements.md`, `components.md`, `decisions.md`, `unit-of-work.md`, `inception-questions.md` answered `Q1=B, Q2=B, Q3=A, Q4=B`), `aidlc-docs/aidlc-state.md`, `aidlc-docs/audit.md`, and README status update.
- **Gate**: Open PR #1 and stop. Wait for author review and merge.

### U1 — Scaffold & Walking Skeleton
- **Branch**: `unit/1-scaffold`
- **Governing skills**: `go-project-layout`, `go-quality-gates`, `go-config`, `go-logging`, `go-http-production`, `go-echo`, `go-pgx-deep`, `go-migrations-goose`, `go-sqlc-workflow`, `go-vue-spa-integration`, `go-docker-delivery`, `design-system`.
- **Deliverables**:
  - Install Go + frontend skills into `.agents/skills/`.
  - Progressive Go layout (`cmd/ringi/main.go`, `internal/config`, `internal/store`, `internal/httpapi`), `migrations/00001_init_system_meta.sql` (walking skeleton table end-to-end via `sqlc`), `sqlc.yaml` v2 (`pgx/v5`), embedded `goose.NewProvider`.
  - Embedded Vue 3 + Vite + TypeScript + `vue-i18n` (`ja` default, `en` secondary) SPA skeleton with 3-tier CSS token system (`paper`, `ink`, `pine`, `moss`, `vermillion`, `sand`) and `api/openapi.yaml` -> `openapi-typescript` wiring.
  - Multi-stage `Dockerfile`, `.dockerignore`, `compose.yaml` (`app :8080`, `postgres:17-alpine :5434` per `Q4=B`, and `mailpit :8025 / :1025` for local 2FA Email OTP), `.golangci.yml`, `Makefile`, and GitHub Actions CI (`go vet` → `golangci-lint` → `go test -race`, `sqlc` drift check, `vue-tsc` + `vite build`).

### U2 — Mandatory 2FA (Email OTP + Passkeys), Multi-Department Users & Managed RBAC
- **Branch**: `unit/2-auth-2fa-users-rbac`
- **Governing skills**: `go-security`, `go-echo`, `go-vue-spa-integration`, `go-sqlc-workflow`, `go-testing`, `ui-styling`.
- **Deliverables**:
  - Migrations + `sqlc` for `departments` (`Product`, `Sales`, `Customer Service`, `Finance & Admin`, `Internal Audit` + custom), `users` (department-wise classification: `department_id`, `department_tier` supporting multiple managers and **multiple Department Heads**, `reports_to_id`), managed RBAC (`roles`, `permissions`, `role_permissions`, `user_roles`), `webauthn_credentials` (Passkeys), `auth_challenges`, and `sessions`.
  - Two-stage login (`argon2id` password → mandatory 2FA via **Email OTP** over SMTP/Mailpit OR **WebAuthn Passkey**), self-service Account Security Passkey registration/removal (including from the Admin's own account), audited Admin Passkey reset, `httpOnly` + `SameSite=Lax` cookies + CSRF middleware.
  - Admin Departments, Users, and RBAC Roles/Permissions management UI + API.

### U3 — Request Types & Chain Configuration (Amount Rule as Data)
- **Branch**: `unit/3-request-types-and-chains`
- **Governing skills**: `go-interfaces-and-design`, `go-sqlc-workflow`, `go-echo`, `go-testing`, `ui-styling`.
- **Deliverables**:
  - `request_types` (経費 Expense, 休暇 Leave, 購買 Purchase, 汎用 Generic + manager chains) and `workflow_steps` (ordered `position`, `user` or `role IN ('applicant_section_chief', 'applicant_department_head', 'finance_approver')` per `Q3=A`, nullable `min_amount_yen` threshold) migrations + `sqlc` queries.
  - Pure chain-resolution engine + table-driven unit tests verifying `min_amount_yen` insertion, multi-department / multi-head resolution, and strict self-resolution rejection (`Q2=B`).
  - Admin Request Types & Chain Builder form UI + API.

### U4 — Lifecycle Core Service, Direct-Resume Return (`Q1=B`), Proper Rejection Comments & Department-Chain IDOR
- **Branch**: `unit/4-lifecycle-core`
- **Governing skills**: `go-error-handling`, `go-context`, `go-interfaces-and-design`, `go-sqlc-workflow`, `go-echo`, `go-security`, `go-testing`.
- **Deliverables**:
  - `requests`, `step_instances` (with `char_length(btrim(comment)) >= 10` proper comment constraint on `returned`/`rejected`), `request_watchers` （Watchers / CC 参考共有）, `comments`, and foundational `audit_events` migrations + `sqlc` queries.
  - Single `internal/workflow` service implementing `CreateDraft`, `UpdateDraft`, `Submit`, `ApproveStep`, `ReturnStep` （差し戻し with proper comment）, `Resubmit` (resuming directly at the returning step unless amount edit changed chain structure per `Q1=B`), `RejectStep` （却下 with proper comment）, `AddWatcher`, `RemoveWatcher`, `AddComment`, and **Department-Chain + Workflow-Chain + Watcher IDOR enforcement** (`404 Not Found` on cross-department / peer / subordinate / draft probes) — thoroughly unit-tested as pure domain logic before HTTP handlers wrap it.
  - Echo v5 `/api/v1/requests/*` and `/api/v1/dashboard/pending` handlers + `api/openapi.yaml` update.

### U5 — Main Screens: Pending-Approvals Dashboard, My/Department Requests & Timeline
- **Branch**: `unit/5-core-screens`
- **Governing skills**: `design-system`, `ui-ux-pro-max`, `ui-styling`, `design`, `go-vue-spa-integration`.
- **Deliverables**:
  - **Pending-Approvals Dashboard** (`/`): *"Waiting for you"*, oldest-waiting first, live elapsed wait times, department badges, inline/detail approve, return, and proper-comment reject flows.
  - **My Requests**, **Shared with Me / CC （参考共有）**, upward manager/head **Department Requests**, and **Request Compose/Edit/Resubmit** form (with live resolved-chain preview and Watchers/CC selector).
  - **Request Detail & Multi-Cycle Step Timeline** + Watchers panel + scoped discussion comments.
  - **Print View of Decided Requests (`/requests/:id/print`)**: formal Japanese 稟議書 sheet (`approved` / `rejected`) with `@media print` A4 layout, 決裁欄 approval stamp grid (including proxy attribution), structured fields, and full decision/rejection comments.

### U6 — Delegation （代理承認）, Persistent Navbar Notification Bar & Stale-Step Reminder Job
- **Branch**: `unit/6-delegation-notifications-reminders`
- **Governing skills**: `go-concurrency`, `go-context`, `go-http-production`, `go-testing`, `ui-styling`.
- **Deliverables**:
  - `delegations` and `notifications` migrations + `sqlc` queries.
  - Active delegation routing, proxy authorisation, `on_behalf_of` attribution, and Delegation settings UI.
  - **Persistent Top-Navbar Notification Bar / Drawer** with live unread count and entries for **each and every workflow update** (`step_assigned`, `request_resubmitted`, `step_progressed`, `request_approved`, `request_returned`, `request_rejected`, `comment_added`, `watcher_added`, `delegation_updated`, `stale_reminder`).
  - Scheduled stale-step reminder worker (`default 72h`, clean `ctx.Done()` shutdown, deterministic tests).

### U7 — Append-Only Audit Coverage, Auditor Explorer & Actionable System Manager Operational Dashboard
- **Branch**: `unit/7-audit-and-ops-dashboard`
- **Governing skills**: `go-migrations-goose`, `go-sqlc-workflow`, `go-security`, `ui-ux-pro-max`, `ui-styling`.
- **Deliverables**:
  - Full audit-coverage review across all auth/2FA, workflow, comment, delegation, reminder, and RBAC/admin events + PostgreSQL append-only trigger verification.
  - Filterable **Audit Explorer** (`department`, `request`, `actor`, `period`, event type) + **Audit CSV Export (`GET /api/v1/admin/audit/export.csv`)** (UTF-8 BOM, CSV formula-injection sanitised, self-audited `audit.exported_csv`) for `auditor` (read-only) and `admin`.
  - **Actionable System Manager Operational Dashboard (`/admin`)**: live Stalled & Blocked Workflows triage across departments (with inline Emergency Delegation & manual Reminder Sweep triggers), Organisation & Chain Readiness diagnostics (missing department heads/managers, broken chains, roleless users with 1-click fixes), Departmental Flow matrix (`Product`, `Sales`, `Customer Service`, `Finance`), 2FA/Passkey & session controls, and live governance activity stream.

### U8 — Design System & JA/EN i18n Polish Pass
- **Branch**: `unit/8-design-and-i18n-polish`
- **Governing skills**: `design-system`, `ui-ux-pro-max`, `design`, `brand`, `ui-styling`.
- **Deliverables**:
  - Full CSS token audit, non-colour-only status audit, WCAG AA contrast & keyboard navigation review, responsive layout verification.
  - Complete Japanese (`ja`) and English (`en`) translation coverage, empty / loading / error states on every view, and idiomatic waiting-time displays.

### U9 — Hardening, `testcontainers` Integration Tests & Multi-Department Demo Seed E2E
- **Branch**: `unit/9-hardening-and-demo-seed`
- **Governing skills**: `go-security`, `go-postgres-testing`, `go-observability`, `go-quality-gates`.
- **Deliverables**:
  - Exhaustive security pass: 2FA pre-auth isolation, CSRF, RBAC permission matrix, **cross-department / peer / subordinate IDOR matrix (`Product` vs `Sales` vs `Customer Service`)**, body caps, `govulncheck`.
  - `testcontainers-go` PostgreSQL integration suite covering migrations, append-only audit trigger, amount rule, direct-resume return (`Q1=B`), proper rejection comments, delegation, and reminders.
  - Explicit `seed-demo` command (guarded out of production startup) loading Product (2 Department Heads), Sales, Customer Service, Finance & Admin, and Internal Audit + end-to-end verification of all 10 persona flows.

### U10 — Product Documentation & Close-Out
- **Branch**: `unit/10-docs-and-closeout`
- **Governing skills**: `brand`, `design`, `go-quality-gates`.
- **Deliverables**:
  - Evolve planning README into product `README.md` + `README.ja.md` (overview, problem, screenshots, architecture, explicit attribution of which `go-agent-skills` shaped each part, local quickstart, author section).
  - `CHANGELOG.md` and final `aidlc-docs/` close-out audit.
