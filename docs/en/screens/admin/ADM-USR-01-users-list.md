---
screen_id: ADM-USR-01
routes:
  - /admin/users
components:
  - web/src/views/admin/UsersView.vue
  - web/src/components/admin/users/UserTable.vue
  - web/src/components/admin/users/UserFilterBar.vue
  - web/src/composables/useAdminUsers.ts
  - web/src/composables/useAdminList.ts
permissions:
  - users:manage
  - rbac:manage
  - users:manage_2fa
operations:
  - listAdminUsers
  - deactivateAdminUser
  - revokeUserSessions
  - resetUserPasskeys
testids:
  - admin-users-view
  - user-new-button
  - users-filter-form
  - users-filter-search
  - users-filter-department
  - users-filter-tier
  - users-filter-status
  - users-filter-clear
  - users-sort-email
  - users-sort-name
  - users-loading
  - users-error
  - users-empty
i18n_prefix: admin
audit_events:
  - admin.user_deactivated
  - security.sessions_revoked
  - security.passkeys_reset
  - admin.action_denied
---

# `ADM-USR-01` Users List

## 1. Overview

Admin screen displaying paginated, searchable, filterable (department/tier/status), and sortable users with overflow-menu destructive actions gated by `manageable`.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/users` |
| Auth Requirement | Authenticated |
| Required Permissions | `users:manage` / `rbac:manage` / `users:manage_2fa` (any) |
| Entry From | Sidebar `nav-admin-users` |
| Exits To | `ADM-USR-02` (new/edit) |

## 3. Layout

Header row, filter bar, data table (Edit button + `⋯` overflow menu), and pagination bar.

![ADM-USR-01 Users List](./images/users.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Search input | `input` | both | — | empty | Max 100 chars | `users-filter-search` | `admin.users.heading` |
| New user | `button` | both | — | Enabled | Visible with `users:manage` | `user-new-button` | `admin.users.newButton` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Revoke sessions | Menu → confirm | both | `manageable` | `revokeUserSessions` | Toast | Error toast |
| Reset passkeys | Menu → confirm | both | `manageable` | `resetUserPasskeys` | Toast | Error toast |
| Deactivate | Menu → confirm | both | `manageable` & active | `deactivateAdminUser` | Toast + reload | `403`/`409` toast |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listAdminUsers` | `GET /api/v1/admin/users` | query | `200 OK` | `401`, `403`, `422`, `429` |
| `deactivateAdminUser` | `DELETE /api/v1/admin/users/{userId}` | none | `204 No Content` | `401`, `403`, `404`, `409`, `429` |
| `revokeUserSessions` | `DELETE /api/v1/admin/users/{userId}/sessions` | none | `200 OK` | `401`, `403`, `404`, `429` |
| `resetUserPasskeys` | `DELETE /api/v1/admin/users/{userId}/passkeys` | none | `200 OK` | `401`, `403`, `404`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Loading | `users-loading` | Disabled |
| Empty | `users-empty` | Clear filters / new |
| Error | `users-error` | Retry enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Toast | `admin.users.deactivatedToast` | Deactivated |

## 9. Permissions & Security

- Privileged-permission subset rule (`B1`) hides destructive overflow actions when `manageable: false` and enforces `403` + `admin.action_denied` server-side.
- Related audit events: `admin.user_deactivated`, `security.sessions_revoked`, `security.passkeys_reset`, `admin.action_denied`.

## 10. i18n & Accessibility

- Overflow menu supports `ArrowUp`/`ArrowDown`/`Home`/`End`/`Esc` and restores focus to trigger.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go endpoint | `internal/endpoint/admin_authz_postgres_test.go` | `manageable`, `403`, `admin.action_denied` |
| Vitest | `web/src/__tests__/tier-labels-and-confirms.spec.ts` | Confirm modals, focus, `manageable: false` |
| Playwright E2E | `web/e2e/admin-users.spec.ts` | Provision, edit, revoke, reset, deactivate |

## 12. Limitations & History

### Limitations

- None.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D4` | Initial doc |
