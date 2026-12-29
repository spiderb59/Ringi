---
screen_id: SYS-01
routes:
  - /* (authenticated-shell)
components:
  - web/src/components/layout/AuthenticatedShell.vue
  - web/src/components/layout/AppSidebar.vue
permissions: []
operations:
  - getMeta
  - updateMyPreferences
  - logout
testids:
  - authenticated-shell
  - app-sidebar
  - nav-toggle
  - nav-backdrop
  - nav-workflow-section
  - nav-pending
  - nav-requests-my
  - nav-requests-watched
  - nav-requests-department
  - nav-requests-new
  - nav-account-security
  - nav-delegations
  - nav-admin-section
  - nav-admin-departments
  - nav-admin-users
  - nav-admin-roles
  - nav-admin-tier-labels
  - nav-admin-request-types
  - nav-admin-ops
  - nav-admin-audit
  - nav-admin-docs
  - sidebar-user-email
  - locale-toggle
  - signout-button
  - sidebar-status-line
i18n_prefix: app
audit_events:
  - user.preferences_updated
  - auth.logout
---

# `SYS-01` Authenticated Shell

## 1. Overview

Application shell wrapping all authenticated views with a left sidebar, permission-gated navigation, locale toggle, sign-out button, compact status line, and responsive mobile drawer.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | All authenticated routes (`meta.layout !== 'auth'`) |
| Auth Requirement | Authenticated |
| Required Permissions | None (admin links gated per permission) |
| Entry From | Post-2FA completion (`AUTH-02`) |
| Exits To | Sidebar destinations, or `/login` on sign-out |

## 3. Layout

Fixed left sidebar (`AppSidebar`) and main content area (`main#main-content`). Below `900px`, collapses to a top bar and slide-over drawer.

![SYS-01 Authenticated Shell (Departments view)](../admin/images/departments.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Skip link | `a` | both | — | Hidden | Visible on focus | — | `app.skipToContent` |
| Mobile toggle | `button` | both | — | Closed | `aria-expanded`, `Esc` closes & restores focus | `nav-toggle` | `app.openMenu` / `app.closeMenu` |
| Locale toggle | `button` | both | — | Current locale | Switches `ja` / `en` | `locale-toggle` | `app.name` |
| Sign out | `button` | both | — | Enabled | Revokes session and goes to `/login` | `signout-button` | `app.signOut` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Toggle locale | `locale-toggle` | both | Authenticated | `updateMyPreferences` | Updates UI locale | Fallback |
| Sign out | `signout-button` | both | Authenticated | `logout` | Clears state to `/login` | Clears state to `/login` |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `getMeta` | `GET /api/v1/meta` | none | `200 OK` | `500` |
| `updateMyPreferences` | `PUT /api/v1/auth/me/preferences` | `UpdatePreferencesRequest` | `200 OK` | `401`, `422`, `429` |
| `logout` | `DELETE /api/v1/auth/session` | none | `204 No Content` | `401`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Desktop | Fixed sidebar + content | Enabled |
| Mobile drawer open | `nav-backdrop` + drawer | Dismiss via `Esc` or backdrop |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Status | `app.skeletonReady` | API ready |
| Status | `app.skeletonOffline` | API offline |

## 9. Permissions & Security

- Admin section (`nav-admin-section`) renders only when user holds admin permissions; router guards also enforce access.
- Related audit events: `user.preferences_updated`, `auth.logout`.

## 10. i18n & Accessibility

- Implements skip link, `aria-current`, and heading focus transfer on route change.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Vitest | `web/src/__tests__/app-shell.spec.ts` | Permission gating, drawer, focus return |
| Playwright E2E | `web/e2e/unauthorized.spec.ts` | Non-admin sees no admin links |

## 12. Limitations & History

### Limitations

- None.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D2` | Initial doc |
