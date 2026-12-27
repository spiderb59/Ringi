# Screen Design Doc Conventions

## 1. Language & Source-of-Truth Rule

- Write the **Japanese specification first (`docs/jp/screens/`)**, then mirror it in English (`docs/en/screens/`).
- Relative file paths, YAML front matter, and heading hierarchies must stay identical across `docs/jp/screens/` and `docs/en/screens/` (verified by `make lint` parity check and `scripts/check_screen_docs.py`).

## 2. File Layout & Naming

- **One document per screen** (2 shared shells + 10 application screens = 12 total).
- Create and edit flows (`ADM-DEP-02`, `ADM-USR-02`, `ADM-ROL-02`) **share one document**, using a `mode` column (`create` / `edit` / `both`) in item definitions and actions tables to capture differences.
- Filename format: `<screen_id>-<kebab-name>.md` (e.g. `auth/AUTH-01-login.md`).

## 3. YAML Front Matter Schema

Every screen design doc starts with YAML front matter containing all required keys:

```yaml
---
screen_id: AUTH-01
routes:
  - /login
components:
  - web/src/views/LoginView.vue
permissions: []
operations:
  - login
testids:
  - login-shell
  - login-submit
i18n_prefix: auth
audit_events:
  - auth.challenge_issued
  - auth.login_failed
---
```

- `screen_id`: unique screen ID (e.g. `SYS-01`)
- `routes`: routes owned by this screen (unique across all docs)
- `components`: relative paths to primary Vue views, components, and composables
- `permissions`: permission codes matching Vue Router `meta.permissions` (`[]` when none)
- `operations`: `operationId` values defined in `api/openapi.yaml`
- `testids`: `data-testid` values present in `web/src/`
- `i18n_prefix`: key prefix present in `web/src/i18n/{ja,en}.json`
- `audit_events`: audit event names emitted by the backend

## 4. Automated Checker (Enforced in lint / CI from `D1`)

`scripts/check_screen_docs.py` (Python stdlib-only) validates and fails on any mismatch:

1. `routes` are unique across all screen design docs.
2. `permissions` match Vue Router `meta.permissions`.
3. Every `operationId` in `operations` exists in `api/openapi.yaml`.
4. Every `data-testid` in `testids` exists in `web/src/`.
5. `i18n_prefix` and referenced i18n keys exist in `web/src/i18n/{ja,en}.json`.
6. Every event in `audit_events` exists in backend source code.
7. Front matter and heading structures match between `docs/jp/screens/` and `docs/en/screens/`.

## 5. Screenshot Rules (Automated in `D6`)

- **Command**: `make docs-screens` (Playwright)
- **Viewport**: fixed (`1280×800`)
- **Data**: seeded QA stack (`make qa-seed`)
- **States**: **default** and **validation-error** states only
- **Locales**: capture both `ja` and `en` under each locale's `images/` directory
