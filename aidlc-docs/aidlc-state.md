# AI-DLC Execution State — Ringi

- **Product**: Ringi （稟議システム）
- **Repository**: `spiderb59/Ringi` (`https://github.com/spiderb59/ringi`)
- **Current Phase**: **COMPLETE — `v1.0.0` (`U0`–`U10` complete on `unit/10-docs-and-closeout`, ready for final PR review/merge)**
- **Active Branch**: `unit/10-docs-and-closeout`
- **Active Feeding Plan**: [aidlc-docs/inception/unit-of-work.md](inception/unit-of-work.md) — 66 single-concern installment chunks across `U2`–`U10` (plus post-`U4` bilingual docs pack `U4B`), preceded by per-unit `chore(skills)` audit and gated after every commit by `make lint`
- **Governing Skills**: [`spiderb59/go-agent-skills`](https://github.com/spiderb59/go-agent-skills) `v1.2.1` (20 Go skills) + `spiderb59/kafal-kids` frontend design skills (`design-system`, `ui-ux-pro-max`, `design`, `brand`, `ui-styling`) + local `vue-components` skill (EN/JA)

## Branch & Gate Discipline
- `main` was touched **only** during Bootstrap (`LICENSE`, `.gitignore`, planning `README.md` + `README.ja.md`).
- Every unit (`U0`–`U10`) pulls latest `main`, runs on its own `unit/<N>-<slug>` branch, and opens **one Pull Request**.
- **Standing Design-Docs Rule**: Every unit creates/updates bilingual (`docs/en/` & `docs/jp/`) Architectural Diagrams (local + production), Database Schema (updated per migration), and User + Admin Screen Design Docs, embedded read-only into `/admin/docs`.
- **Standing TDD & Edge-Case UT Rule**: Every unit (`U1`–`U9`) follows **TDD (`Red → Green → Refactor`)** — write failing test cases first and cover boundary/adversarial edge cases in table-driven Go unit tests (`t.Run` + `go-cmp`, `testing/synctest`, `testing.F`) and Vitest frontend unit tests.
- **Never commit to `main`; never merge any PR** — all reviews and merges are performed by Shital.

## Known Failures Register
*Definition of Done allows ONLY failures explicitly registered here; any unregistered failure blocks the step. Listed items block unit merge until cleared by their owning chunk.*

| Test | Package | Symptom / Reason | Fixed By | Blocks Merge |
|---|---|---|---|---|
| *(none)* | — | Known Failures Register is empty. | — | — |

## Gate 0 Decisions Locked by Author (`inception-questions.md`)
- **Q1 (`B`)**: Resubmitting a `returned` （差し戻し） request resumes directly at the step that returned it (unless an edited amount changed the chain structure), preserving Cycle 1 history.
- **Q2 (`B`)**: Strictly forbid resolving any chain step to `applicant_id` (`422`); managers/department heads use an explicit upper-manager assignment or manager-level request type.
- **Q3 (`A`)**: Built-in organisational role targets locked to `applicant_section_chief`, `applicant_department_head`, and `finance_approver` alongside specific named users.
- **Q4 (`B`)**: Local `compose.yaml` default host ports: App `:8080`, PostgreSQL `:5434`, Mailpit `:8025` (Web UI) / `:1025` (SMTP for 2FA Email OTP), Swagger UI `:8081` (mounting `api/openapi.yaml`).

## Stage & Unit Checklist

- [x] **Bootstrap (`main`)** — Public repo verified, MIT `LICENSE`, Go + Node `.gitignore`, bilingual planning `README.md` / `README.ja.md` pushed to `main` (`124ada5`).
- [x] **U0 — Inception Pack (`unit/0-inception`)** — Drafted & refined `personas.md` (10 multi-department personas), `stories.md` (`US-01`–`US-25` + `US-13B` applicant withdrawal 取り下げ), `requirements.md` (`NFR-1`–`NFR-10`), `api-design.md` (per-unit REST API catalog + Docker Swagger UI spec), `components.md`, `decisions.md` (`ADR-001`–`ADR-014`), `unit-of-work.md` (incl. `docs/en` & `docs/jp` diagram rule + per-unit TDD & edge-case UTs), and `inception-questions.md` (answered by author).
- [x] **GATE 0 (HARD STOP)** — Author review and merge of Unit 0 PR before any scaffolding or code.
- [x] **U1 — Scaffold & Walking Skeleton** (`unit/1-scaffold`) — Installed 20 Go + 5 frontend skills, Go layout (`cmd/ringi`, `internal/{config,store,httpapi}`), `goose` + `pgx/v5` + `sqlc` config, `api/openapi.yaml` + `openapi-typescript`, Vue 3 + Vite + `vue-i18n` + CSS tokens, `Dockerfile`, `compose.yaml` (`app`, `postgres :5434`, `mailpit`, `swagger-ui :8081`), CI, and `docs/{en,jp}` foundation.
- [x] **U1-QA — QA Foundation** (`unit/1-scaffold`, separate commit) — Added isolated `ringi-qa` stack (`compose.qa.yaml`, `.env.example` + `.env.qa.example`, `:8090` / PG `:5435` / Mailpit `:8026`+`:1026`), `00002_qa_foundation.sql` (`audit_events` with FK-free UUID snapshot columns + append-only trigger, `jobs`, `testdata_batches`, `testdata_records`), `internal/testgen` (`Clock`-injected journey engine + worker), `/api/openapi.yaml` + `/api/v1/meta.environment` + `/api/v1/admin/dev-tools/testdata/*`, CLI `app:generate-test-data`, backend-driven vermillion `QA ENVIRONMENT` banner + `(QA)` title suffix, `make qa-*`/`fe-*`/`test-*`, and Playwright smoke (`web/e2e/smoke.spec.ts`).
- [x] **U2 — Mandatory 2FA (Mailpit OTP + Passkeys), Multi-Dept Users & Managed RBAC** (`unit/2-auth-2fa-users-rbac` — merged in PR #4 at `3091444`)
- [x] **U2.1 — Admin UX Foundation: Sidebar Shell, Pagination & Separate Pages** (`unit/2-auth-2fa-users-rbac` — merged in PR #4 at `3091444`)
- [x] **U3 — Request Types & Chain Configuration (Amount Rule as Data)** (`unit/3-request-types-and-chains` — merged in PR #5 at `0df8d24`)
- [x] **U4 — Lifecycle Core (Direct-Resume Return, Proper Reject Comments, Withdraw & Dept-Chain IDOR)** (`unit/4-lifecycle-core` — merged in PR #6 at `d235c06`, `75/75` OpenAPI operations)
- [x] **U4B — Post-U4 Bilingual Docs Folder Consolidation Pack** (fulfilled continuously via the `D0`–`D7` validator-enforced screen-docs framework in PR #4 and per-unit bilingual `docs/{jp,en}` commits across `U3`–`U10`, `24/24` validated screen specs)
- [x] **U5 — Main Screens: Pending Dashboard, My/Dept Requests, Timeline & Print View** (`unit/5-core-screens` — merged in PR #7 at `0ef61f4`)
- [x] **U6 — Delegation, Persistent Navbar Notification Bar & Stale-Step Reminder Job** (`unit/6-delegation-notifications-reminders` — merged in PR #8 at `8d35670`)
- [x] **U7 — Append-Only Audit Coverage, Auditor Explorer, Ops Dashboard & `/admin/docs`** (`unit/7-audit-and-ops-dashboard` — merged in PR #9 at `eeb35dc`, `89/89` OpenAPI operations)
- [x] **U8 — Design System & JA/EN i18n Polish Pass** (`unit/8-design-and-i18n-polish` — merged in PR #10 at `ddf9a2e`)
- [x] **U9 — Hardening (2FA/RBAC/Dept-Chain IDOR), Demo Seed Preset & Full E2E CI Gate** (`unit/9-hardening-and-demo-seed` — merged in PR #11 at `9a23df9`)
- [x] **U10 — Product Docs (`README.md` + `README.ja.md`), `CHANGELOG.md` & Final Audit** (`unit/10-docs-and-closeout` — `U10-C1`–`U10-C4` complete, ready for final PR review/merge)
