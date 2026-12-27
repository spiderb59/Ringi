---
screen_id: ADM-DEP-02
routes:
  - /admin/departments/new
  - /admin/departments/:id/edit
components:
  - web/src/views/admin/DepartmentEditView.vue
  - web/src/components/admin/departments/DepartmentForm.vue
  - web/src/composables/useAdminDepartments.ts
permissions:
  - departments:manage
operations:
  - createDepartment
  - updateDepartment
  - getAdminDepartment
  - listUserDirectory
testids:
  - admin-department-edit-view
  - department-form
  - department-form-error
  - department-not-found
  - dept-input-code
  - dept-input-name-ja
  - dept-input-name-en
  - dept-select-chief
  - dept-select-head
  - dept-submit
  - dept-cancel
i18n_prefix: admin
audit_events:
  - admin.department_created
  - admin.department_updated
---

# `ADM-DEP-02` Department Create / Edit

## 1. Overview

Shared create (`create`) and edit (`edit`) screen for managing department metadata and primary leaders.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/departments/new` (`create`), `/admin/departments/:id/edit` (`edit`) |
| Auth Requirement | Authenticated |
| Required Permissions | `departments:manage` |
| Entry From | `ADM-DEP-01` |
| Exits To | `ADM-DEP-01` on save or cancel |

## 3. Layout

Breadcrumb, heading, error region, form (code, JA/EN names, section chief/department head pickers), save and cancel buttons.

![ADM-DEP-02 Department Create](./images/department-new.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Code | `input` | create (read-only on edit) | Yes | empty / existing | 1–64 chars | `dept-input-code` | `admin.departments.codeLabel` |
| Name (JA) | `input` | both | Yes | empty / existing | Required | `dept-input-name-ja` | `admin.departments.nameJaLabel` |
| Name (EN) | `input` | both | Yes | empty / existing | Required | `dept-input-name-en` | `admin.departments.nameEnLabel` |
| Primary Chief | `select` | both | — | unset | Same department & exact tier | `dept-select-chief` | `admin.departments.chiefLabel` |
| Primary Head | `select` | both | — | unset | Same department & exact tier | `dept-select-head` | `admin.departments.headLabel` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Save | `dept-submit` | create / edit | Valid input | `createDepartment` / `updateDepartment` | Toast + list | Shows `department-form-error` |
| Cancel | `dept-cancel` | both | Unsaved guard | Navigate to list | `/admin/departments` | — |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `createDepartment` | `POST /api/v1/admin/departments` | `CreateDepartmentRequest` | `201 Created` | `401`, `403`, `409`, `422`, `429` |
| `updateDepartment` | `PUT /api/v1/admin/departments/{departmentId}` | `UpdateDepartmentRequest` | `200 OK` | `401`, `403`, `404`, `422`, `429` |
| `getAdminDepartment` | `GET /api/v1/admin/departments/{departmentId}` | none | `200 OK` | `401`, `403`, `404`, `429` |
| `listUserDirectory` | `GET /api/v1/users/directory` | query | `200 OK` | `401`, `422`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Default | Editable form | Save enabled |
| Not found (`edit`) | `department-not-found` | Back link only |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Success toast | `admin.departments.createdToast` | Created |
| Success toast | `admin.departments.updatedToast` | Updated |

## 9. Permissions & Security

- Requires `departments:manage` and CSRF header.
- Related audit events: `admin.department_created`, `admin.department_updated`.

## 10. i18n & Accessibility

- Unsaved-changes guard and localized breadcrumb `aria-label`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Playwright E2E | `web/e2e/admin-departments.spec.ts` | Create and edit flow |

## 12. Limitations & History

### Limitations

- Directory dropdown fetches at most 100 entries.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D3` | Initial doc |
