---
screen_id: XXX-00
routes:
  - /example
components:
  - web/src/views/ExampleView.vue
permissions: []
operations: []
testids: []
i18n_prefix: example
audit_events: []
---

# `XXX-00` Screen Name

## 1. Overview

Summarize the purpose, target users, and workflow role of this screen.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/example` |
| Auth Requirement | Anonymous / Pre-auth / Authenticated |
| Required Permissions | None or permission codes |
| Entry From | Source screen ID / action |
| Exits To | Destinations on success / cancel / error |

## 3. Layout

Embed screenshots (default and validation-error states) and describe the layout structure.

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| (Example) Email | input[email] | both | Yes | empty | valid email / max length | `example-email` | `example.email` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| (Example) Submit | Button click | both | Valid input | Call API | Navigate / toast | Show error |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `exampleOp` | `GET /api/v1/example` | none | `200 OK` | `401`, `403`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Loading | Loading indicator | Disabled |
| Default | Primary content | Enabled |
| Empty | Empty state guidance | Conditional |
| Validation Error | Inline field error | Resubmittable |
| Rate Limited (`429`) | Remaining-seconds message | Disabled during cooldown |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Error | `errors.unknown` | Unexpected error |

## 9. Permissions & Security

- RBAC checks (client and server)
- CSRF requirement, cookie handling, non-enumeration / privacy notes
- Related audit events (`audit_events`)

## 10. i18n & Accessibility

- Symmetric JA/EN keys
- Keyboard navigation (Tab / Enter / Esc / focus restoration)
- ARIA attributes (`role`, `aria-live`, `aria-expanded`, `aria-label`)

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go unit / endpoint | `internal/...` | API, RBAC, audit |
| Vitest | `web/src/__tests__/...` | Rendering, actions, errors |
| Playwright E2E | `web/e2e/...` | User journey |

## 12. Limitations & History

### Limitations

- Document known constraints and follow-ups planned for later units.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D0` | Initial template |
