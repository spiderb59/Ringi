---
screen_id: ADM-ROL-01
routes:
  - /admin/roles
components:
  - web/src/views/admin/RolesView.vue
  - web/src/components/admin/roles/RoleTable.vue
  - web/src/composables/useAdminRoles.ts
  - web/src/composables/useAdminList.ts
permissions:
  - rbac:manage
operations:
  - listRoles
  - deleteRole
testids:
  - admin-roles-view
  - role-new-button
  - roles-search-form
  - roles-search-input
  - roles-sort-code
  - roles-sort-name
  - roles-loading
  - roles-error
  - roles-empty
i18n_prefix: admin
audit_events:
  - admin.role_deleted
  - admin.action_denied
---

# `ADM-ROL-01` Roles List

## 1. Overview

Admin screen displaying paginated, searchable, and sortable system/custom RBAC roles with create/edit navigation and modal-confirmed deletion of custom roles.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/roles` |
| Auth Requirement | Authenticated |
| Required Permissions | `rbac:manage` |
| Entry From | Sidebar `nav-admin-roles` |
| Exits To | `ADM-ROL-02` (new/edit) |

## 3. Layout

Header row, search bar, role table, and pagination bar.

![ADM-ROL-01 Roles List](./images/roles.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Search input | `input` | both | — | empty | Max 100 chars | `roles-search-input` | `admin.roles.heading` |
| New role | `button` | both | — | Enabled | Navigates to `/admin/roles/new` | `role-new-button` | `admin.roles.newButton` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Delete | Modal confirm | both | Custom & unassigned | `deleteRole` | Toast + reload | `409`/`403` toast |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listRoles` | `GET /api/v1/admin/rbac/roles` | query | `200 OK` | `401`, `403`, `422`, `429` |
| `deleteRole` | `DELETE /api/v1/admin/rbac/roles/{roleId}` | none | `204 No Content` | `401`, `403`, `404`, `409`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Loading | `roles-loading` | Disabled |
| Empty | `roles-empty` | New enabled |
| Error | `roles-error` | Retry enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Toast | `admin.roles.deletedToast` | Deleted |

## 9. Permissions & Security

- Requires `rbac:manage`. System roles are protected (`409 system_role_protected`).
- Related audit events: `admin.role_deleted`, `admin.action_denied`.

## 10. i18n & Accessibility

- Supports `aria-sort` and `ConfirmDialog` focus restoration.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Vitest | `web/src/__tests__/admin-rbac.spec.ts` | System role protection & listing |
| Playwright E2E | `web/e2e/admin-roles.spec.ts` | Create, search, edit, delete |

## 12. Limitations & History

### Limitations

- None.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D5` | Initial doc |
