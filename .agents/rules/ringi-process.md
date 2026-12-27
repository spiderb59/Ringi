---
trigger: always_on
---

# Ringi Process & Quality Discipline

Before starting **and** before finishing any unit (`U1`–`U10`), read and verify all 8 Process Discipline Hard Rules in `aidlc-docs/inception/unit-of-work.md`:

1. **Never commit to `main`**: Only `unit/<N>-<slug>` feature branches; one PR per unit; never merge any PR.
2. **Pull `main` before branching**: Always `git checkout main && git pull origin main` before creating the next unit branch.
3. **Contract-First API (`api/openapi.yaml`)**: Update `api/openapi.yaml` with dedicated `GET`/`POST`/`PUT`/`DELETE` endpoints, regenerate `web/src/api/schema.d.ts`, and verify in Docker Swagger UI (`:8081`).
4. **Bilingual Living Design Docs (`docs/en/` & `docs/jp/`)**: Update Architectural Diagrams (local + production), Database Schema (on every `goose` migration), and User + Admin Screen Design Docs in both `docs/en/` and `docs/jp/`.
5. **Strict TDD (`Red → Green → Refactor`)**: Write failing test cases first (`*_test.go`, `*.spec.ts`) covering boundary and adversarial edge cases before implementation.
6. **Skills Compliance**: Follow `.agents/skills/go-*` and `.agents/skills/{design-system,ui-ux-pro-max,design,brand,ui-styling}` throughout.
7. **AIDLC Tracking**: Update `aidlc-docs/aidlc-state.md`, `aidlc-docs/audit.md`, `README.md`, and `README.ja.md` in every unit.
8. **Installment Feeding Order**: Start every unit with the `chore(skills)` audit/vendor step (only missing governing skills), then execute numbered single-concern chunks (`U<N>-C1`, `U<N>-C2`, ...) from `aidlc-docs/inception/unit-of-work.md` in order.

## Lint Gate

- **Mandatory after every installment commit**: Immediately after EVERY installment commit, run `make lint` and record the green result before starting the next chunk.
- **Stop-the-line failure policy**: A failing `make lint` stops the chunk sequence immediately and MUST be fixed in its own dedicated `fix(lint): ...` commit — **never** bundled into the next chunk, **never** skipped, and **never** silenced by weakening a linter rule, threshold, or exclusion.
- **Enforced pre-push hook**: Versioned Git pre-push hook at `scripts/hooks/pre-push` (installed via `make hooks`, setting `git config core.hooksPath scripts/hooks`) runs `make lint` and blocks any push on failure. Never bypass with `--no-verify`.

## AI-DLC Rule Amendments (Approved by Shital, 20 Dec 2026)

1. **Step Report Gate**: Every step report MUST list the `aidlc-docs/audit.md` and `aidlc-docs/aidlc-state.md` entries committed for that step, including the user's approval, with commit SHA. Audit/state entries for a step MUST be committed before the step is pushed; code and docs for one step may land in either order locally, but neither is pushed without the other. A step with no audit/state entry is not done.
2. **Known Failures Register**: Failing tests are listed in `aidlc-docs/aidlc-state.md` with the unit/chunk that fixes them. Definition of Done allows only registered failures; any other failure blocks the step.
3. **Race Detector Scope**: Integration/full-suite runs MUST use `-race`. Per chunk: affected packages with `-race`. At unit end: full suite with `-race` before merge.
4. **Retried Commands**: Non-zero exit codes on retried commands MUST be explained in the step report: what failed, why, and what changed before the retry succeeded.
5. **Import Boundaries in CI**: Import boundaries are enforced in CI (`depguard` in `.golangci.yml`), not just reported. Ringi boundaries: `internal/store` must not import `internal/httpapi`; `internal/auth` and `internal/org` must not import `net/http`, `internal/httpapi`, or `internal/store`; `internal/httpapi` must not import `internal/store`; `internal/**` must not import `cmd/**`; wiring lives only in `cmd/ringi` (and cross-layer integration tests in `internal/endpoint`).
6. **Identifier Naming**: Code identifiers and filenames MUST NOT encode unit, ticket, or refactor-step names (e.g. no `unit2*`, `r1a*`).
7. **Entrypoint Smoke Test**: Entrypoint refactors require a smoke test against a real database (`migrate`, `serve`, `GET /api/v1/meta` returning `200` with expected version/QA fields). CLI help/error-path probes alone are not sufficient.
8. **Confirmed Conventions**: Branch pattern `unit/<n>-<slug>` (one branch/PR per unit; Shital merges the whole unit; agents never merge); frontend is Vue 3 (`vue-tsc` + `vitest` gates).
