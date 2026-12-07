# AI-DLC Execution State — Ringi

- **Product**: Ringi （稟議システム）
- **Repository**: `spiderb59/Ringi` (`https://github.com/spiderb59/ringi`)
- **Current Phase**: **INCEPTION — Unit 0 (HARD STOP: Awaiting Author PR Review & Merge)**
- **Active Branch**: `unit/0-inception`
- **Governing Skills**: [`spiderb59/go-agent-skills`](https://github.com/spiderb59/go-agent-skills) (20 Go skills) + `spiderb59/kafal-kids` frontend design skills (`design-system`, `ui-ux-pro-max`, `design`, `brand`, `ui-styling`)

## Branch & Gate Discipline
- `main` was touched **only** during Bootstrap (`LICENSE`, `.gitignore`, planning `README.md` + `README.ja.md`).
- Every unit (`U0`–`U10`) pulls latest `main`, runs on its own `unit/<N>-<slug>` branch, and opens **one Pull Request**.
- **Never commit to `main`; never merge any PR** — all reviews and merges are performed by Shital.

## Gate 0 Decisions Locked by Author (`inception-questions.md`)
- **Q1 (`B`)**: Resubmitting a `returned` （差し戻し） request resumes directly at the step that returned it (unless an edited amount changed the chain structure), preserving Cycle 1 history.
- **Q2 (`B`)**: Strictly forbid resolving any chain step to `applicant_id` (`422`); managers/department heads use an explicit upper-manager assignment or manager-level request type.
- **Q3 (`A`)**: Built-in organisational role targets locked to `applicant_section_chief`, `applicant_department_head`, and `finance_approver` alongside specific named users.
- **Q4 (`B`)**: Local `compose.yaml` default host ports: App `:8080`, PostgreSQL `:5434`, Mailpit `:8025` (Web UI) / `:1025` (SMTP for 2FA Email OTP).

## Stage & Unit Checklist

- [x] **Bootstrap (`main`)** — Public repo verified, MIT `LICENSE`, Go + Node `.gitignore`, bilingual planning `README.md` / `README.ja.md` pushed to `main` (`124ada5`).
- [x] **U0 — Inception Pack (`unit/0-inception`)** — Drafted & refined `personas.md` (10 multi-department personas), `stories.md` (23 stories incl. Watchers/CC 参考共有, Decided 稟議書 Print View, and Audit CSV Export), `requirements.md`, `components.md`, `decisions.md` (`ADR-001`–`ADR-010`), `unit-of-work.md`, and `inception-questions.md` (answered by author).
- [ ] **GATE 0 (HARD STOP)** — Author review and merge of Unit 0 PR before any scaffolding or code.
- [ ] **U1 — Scaffold & Walking Skeleton** (`unit/1-scaffold`)
- [ ] **U2 — Mandatory 2FA (Mailpit OTP + Passkeys), Multi-Dept Users & Managed RBAC** (`unit/2-auth-2fa-users-rbac`)
- [ ] **U3 — Request Types & Chain Configuration (Amount Rule as Data)** (`unit/3-request-types-and-chains`)
- [ ] **U4 — Lifecycle Core (Direct-Resume Return, Proper Reject Comments, Dept-Chain IDOR)** (`unit/4-lifecycle-core`)
- [ ] **U5 — Main Screens: Pending Dashboard, My/Dept Requests & Detail Timeline** (`unit/5-core-screens`)
- [ ] **U6 — Delegation, Persistent Navbar Notification Bar & Stale-Step Reminder Job** (`unit/6-delegation-notifications-reminders`)
- [ ] **U7 — Append-Only Audit Coverage, Auditor Explorer & Actionable System Manager Dashboard** (`unit/7-audit-and-ops-dashboard`)
- [ ] **U8 — Design System & JA/EN i18n Polish Pass** (`unit/8-design-and-i18n-polish`)
- [ ] **U9 — Hardening (2FA/RBAC/Dept-Chain IDOR), `testcontainers` Integration & Demo Seed E2E** (`unit/9-hardening-and-demo-seed`)
- [ ] **U10 — Product Docs (`README.md` + `README.ja.md`), `CHANGELOG.md` & Final Audit** (`unit/10-docs-and-closeout`)
