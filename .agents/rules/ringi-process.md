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
