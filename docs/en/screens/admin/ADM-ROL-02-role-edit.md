---
screen_id: ADM-ROL-02
routes:
  - /admin/roles/new
  - /admin/roles/:id/edit
components:
  - web/src/views/admin/RoleEditView.vue
  - web/src/components/admin/roles/RoleForm.vue
  - web/src/composables/useAdminRoles.ts
permissions:
  - rbac:manage
operations:
  - listPermissions
  - getRole
  - createRole
  - updateRole
testids:
  - admin-role-edit-view
  - role-form
  - role-form-error
  - role-not-found
  - role-input-code
  - role-input-name-ja
  - role-input-name-en
  - role-perm-search
  - role-permission-matrix
  - role-selected-count
  - role-submit
  - role-cancel
i18n_prefix: admin
audit_events:
  - admin.role_saved
  - admin.action_denied
---

# `ADM-ROL-02` Role Create / Edit

## 1. Overview

Shared create (`create`) and edit (`edit`) screen for RBAC roles with a searchable grouped permission matrix.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/roles/new` (`create`), `/admin/roles/:id/edit` (`edit`) |
| Auth Requirement | Authenticated |
| Required Permissions | `rbac:manage` |
| Entry From | `ADM-ROL-01` |
| Exits To | `ADM-ROL-01` on save or cancel |

## 3. Layout

Breadcrumb, basic info form (code, JA/EN names), searchable permission matrix with selected count, save and cancel buttons.

![ADM-ROL-02 Role Create](./images/role-new.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Role code | `input` | create (locked for system roles) | Yes | empty / existing | 1–64 chars | `role-input-code` | `admin.roles.codeLabel` |
| Name (JA) | `input` | both | Yes | empty / existing | Required | `role-input-name-ja` | `admin.roles.nameJaLabel` |
| Name (EN) | `input` | both | Yes | empty / existing | Required | `role-input-name-en` | `admin.roles.nameEnLabel` |
| Permission search | `input` | both | — | empty | Client-side filter | `role-perm-search` | `admin.roles.permissionsLabel` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Save | `role-submit` | create / edit | Valid input | `createRole` / `updateRole` | Toast + list | Shows `role-form-error` |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listPermissions` | `GET /api/v1/admin/rbac/permissions` | none | `200 OK` | `401`, `403`, `429` |
| `getRole` | `GET /api/v1/admin/rbac/roles/{roleId}` | none | `200 OK` | `401`, `403`, `404`, `429` |
| `createRole` | `POST /api/v1/admin/rbac/roles` | `CreateRoleRequest` | `201 Created` | `401`, `403`, `409`, `422`, `429` |
| `updateRole` | `PUT /api/v1/admin/rbac/roles/{roleId}` | `UpdateRoleRequest` | `200 OK` | `401`, `403`, `404`, `409`, `422`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Default | Editable form + permission matrix | Save enabled |
| Not found (`edit`) | `role-not-found` | Back link only |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Toast | `admin.roles.createdToast` | Created |
| Toast | `admin.roles.updatedToast` | Updated |

## 9. Permissions & Security

- Requires `rbac:manage`. Granting privileged permissions the actor lacks returns `403` + `admin.action_denied`.
- Related audit events: `admin.role_saved`, `admin.action_denied`.

## 10. i18n & Accessibility

- Group bulk toggle, selected count (`role-selected-count`), and unsaved-changes guard.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Vitest | `web/src/__tests__/admin-rbac.spec.ts` | Custom role creation & permissions |
| Playwright E2E | `web/e2e/admin-roles.spec.ts` | Create and edit flow |

## 12. Limitations & History

### Limitations

- None.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D5` | Initial doc |
