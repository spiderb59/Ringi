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

## 6. Design Token, i18n & Accessibility Standards (Locked in `U8`)

All screen implementations and specifications must satisfy the following frontend quality gates (enforced automatically in CI / `make lint`):

- **Strict 3-Layer CSS Tokens**: Every colour, spacing, typography, and border value must reference `web/src/styles/tokens.css` with zero hardcoded literals, inline styles, or gradients (`npm run lint:tokens` = `0`). Tabular data, amounts, and numeric inputs use `font-variant-numeric: tabular-nums`, and `@media print` suppresses navigation chrome, toasts, and QA banners on A4 printouts.
- **JA/EN i18n Parity & Terminology**: Corporate Japanese uses `部署` consistently for departments, and `web/src/__tests__/i18n-placeholder-parity.spec.ts` enforces 100% recursive key parity, exact `{placeholder}` variable parity, and static `t('...')` call-site resolution across `web/src/i18n/{ja,en}.json`.
- **WCAG 2.1 AA, Non-Colour Status & Keyboard Focus**: Every semantic foreground/background token pair meets `>= 4.5:1` contrast, and every status badge, alert metric, toast, and table pill pairs colour with an explicit glyph (`aria-hidden="true"`) and text label. Modal dialogs (`ConfirmDialog`, `DecisionModal`) enforce `Tab`/`Shift+Tab` focus traps, `Escape` dismissal, and trigger focus restoration (verified by `web/src/__tests__/a11y-status.spec.ts` and `web/e2e/i18n-a11y.spec.ts`).
