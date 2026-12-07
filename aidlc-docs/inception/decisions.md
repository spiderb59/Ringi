# Architectural Decisions (Inception) — Ringi

These decisions combine the fixed product stack (Prompt Section 2–4), the author's Gate 0 question answers ([inception-questions.md](inception-questions.md): `Q1=B`, `Q2=B`, `Q3=A`, `Q4=B`), the author's live inception refinements (multi-department classification & department-chain IDOR, mandatory 2FA with Mailpit Email OTP + Passkeys, managed RBAC, proper rejection comments, persistent navbar notification bar, and actionable System Manager Operational Dashboard), and [`spiderb59/go-agent-skills`](https://github.com/spiderb59/go-agent-skills) (`D1`–`D10`).

---

## ADR-001: Echo v5 + Single-Binary Embedded Vue 3 SPA (`:8080` / Postgres `:5434` / Mailpit `:8025`)
- **Status**: Accepted (`Q4=B`)
- **Decision**: Serve `/api/v1/*` and the compiled Vue 3 + Vite SPA from one static Go binary using `github.com/labstack/echo/v5` (`*echo.Context`, `StartConfig` + explicit 4 `http.Server` timeouts) and `//go:embed`. Unknown `/api/*` paths return JSON `404`; non-API paths fall back to `index.html`. Local `compose.yaml` binds App `:8080`, PostgreSQL `:5434`, and Mailpit `:8025` (UI) / `:1025` (SMTP).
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
  3. **Audit CSV Export (`GET /api/v1/admin/audit/export.csv`)**: Stream RFC 4180 CSV honoring all Audit Explorer filters, emit UTF-8 BOM for Japanese Excel compatibility, neutralise leading formula characters (`=`, `+`, `-`, `@`, `\t`, `\r`) per `go-security`, guard via RBAC `audit:read`, and self-audit every export (`audit.exported_csv`).
- **Rationale**: Completes daily Japanese corporate collaboration (参考共有), paper/PDF binder filing of decided 稟議書 sheets, and auditor workpaper handoff with minimal, cohesive surface area.

