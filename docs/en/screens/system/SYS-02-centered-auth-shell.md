---
screen_id: SYS-02
routes:
  - /* (auth-shell)
components:
  - web/src/components/layout/CenteredAuthShell.vue
permissions: []
operations:
  - getMeta
testids:
  - auth-shell
  - locale-toggle
  - auth-status-line
i18n_prefix: app
audit_events: []
---

# `SYS-02` Centered Auth Shell

## 1. Overview

Centered shell wrapping sign-in (`AUTH-01`) and two-factor verification (`AUTH-02`), displaying brand identity, locale toggle, and a compact system status line.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `meta.layout === 'auth'` (`/login`, `/login/2fa`) |
| Auth Requirement | Anonymous / Pre-auth |
| Required Permissions | None |
| Entry From | Initial load, sign-out, expired session |
| Exits To | `SYS-01` after authentication |

## 3. Layout

Centered card layout without sidebar: header with brand and locale toggle, main slot, and compact footer status line.

![SYS-02 Centered Auth Shell (Sign In view)](../user/images/login.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Locale toggle | `button` | both | — | Current locale | Switches `ja` / `en` | `locale-toggle` | `app.name` |
| Status line | `footer` | both | — | Loading | Environment & version | `auth-status-line` | `app.skeletonReady` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Toggle locale | `locale-toggle` | both | None | Switch local UI locale | Re-render | — |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `getMeta` | `GET /api/v1/meta` | none | `200 OK` | `500` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Default | Centered card + status line | Enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Status | `app.skeletonReady` | API ready |

## 9. Permissions & Security

- Pre-auth shell never renders protected content or admin navigation.

## 10. i18n & Accessibility

- Instant `ja`/`en` switching.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Vitest | `web/src/__tests__/app-shell.spec.ts` | Centered layout rendering |

## 12. Limitations & History

### Limitations

- None.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D2` | Initial doc |
