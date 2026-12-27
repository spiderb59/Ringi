---
screen_id: ADM-DEP-01
routes:
  - /admin/departments
components:
  - web/src/views/admin/DepartmentsView.vue
  - web/src/components/admin/departments/DepartmentTable.vue
  - web/src/composables/useAdminDepartments.ts
  - web/src/composables/useAdminList.ts
permissions:
  - departments:manage
operations:
  - listAdminDepartments
  - deleteDepartment
testids:
  - admin-departments-view
  - dept-new-button
  - tier-labels-button
  - depts-search-form
  - depts-search-input
  - depts-sort-code
  - depts-sort-name
  - departments-loading
  - departments-error
  - departments-empty
i18n_prefix: admin
audit_events:
  - admin.department_deleted
---

# `ADM-DEP-01` Departments List

## 1. Overview

Admin screen displaying paginated, searchable, and sortable departments with navigation to create/edit/tier-labels and modal-confirmed deletion.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/departments` |
| Auth Requirement | Authenticated |
| Required Permissions | `departments:manage` |
| Entry From | Sidebar `nav-admin-departments`, default admin landing |
| Exits To | `ADM-DEP-02` (new/edit), `ADM-DEP-03` (tier labels) |

## 3. Layout

Header row (title, New Department, Tier Labels), search bar, data table, and pagination bar.

![ADM-DEP-01 Departments List](./images/departments.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Search input | `input` | both | — | empty | Max 100 chars | `depts-search-input` | `admin.departments.heading` |
| New button | `button` | both | — | Enabled | Navigates to `/admin/departments/new` | `dept-new-button` | `admin.departments.newButton` |
| Tier Labels button | `button` | both | — | Enabled | Navigates to `/admin/departments/tier-labels` | `tier-labels-button` | `admin.departments.tierLabelsButton` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Search / Sort | `depts-search-form` / headers | both | — | `listAdminDepartments` | Updates table | Shows `departments-error` |
| Delete | Modal confirm | both | No members | `deleteDepartment` | Toast + reload | `409 department_in_use` error toast |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listAdminDepartments` | `GET /api/v1/admin/departments` | query (`search`, `sort`, `limit`, `offset`) | `200 OK` | `401`, `403`, `422`, `429` |
| `deleteDepartment` | `DELETE /api/v1/admin/departments/{departmentId}` | none | `204 No Content` | `401`, `403`, `404`, `409`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Loading | `departments-loading` | Disabled |
| Empty | `departments-empty` | New enabled |
| Error | `departments-error` | Retry enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Success toast | `admin.departments.deletedToast` | Deleted |

## 9. Permissions & Security

- Enforces `departments:manage` on both client and server.
- Related audit event: `admin.department_deleted`.

## 10. i18n & Accessibility

- Supports `aria-sort` and `ConfirmDialog` focus trapping/restoration.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Vitest | `web/src/__tests__/admin-rbac.spec.ts` | List and delete conflict error |
| Playwright E2E | `web/e2e/admin-departments.spec.ts` | Create, search, edit, delete |

## 12. Limitations & History

### Limitations

- None.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D3` | Initial doc |
