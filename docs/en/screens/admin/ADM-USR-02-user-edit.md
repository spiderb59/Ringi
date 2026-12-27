---
screen_id: ADM-USR-02
routes:
  - /admin/users/new
  - /admin/users/:id/edit
components:
  - web/src/views/admin/UserEditView.vue
  - web/src/components/admin/users/UserForm.vue
  - web/src/components/admin/users/UserCredentialsSection.vue
  - web/src/components/admin/users/UserOrgRolesSection.vue
  - web/src/composables/useAdminUsers.ts
permissions:
  - users:manage
  - rbac:manage
  - users:manage_2fa
operations:
  - createAdminUser
  - updateAdminUser
  - getAdminUser
  - replaceUserRoles
testids:
  - admin-user-edit-view
  - user-form
  - user-form-error
  - user-not-found
  - user-input-email
  - user-input-password
  - user-toggle-password
  - user-input-name-ja
  - user-input-name-en
  - user-select-department
  - user-select-tier
  - user-submit
  - user-cancel
i18n_prefix: admin
audit_events:
  - admin.user_created
  - admin.user_updated
  - admin.user_roles_updated
---

# `ADM-USR-02` User Create / Edit

## 1. Overview

Shared create (`create`) and edit (`edit`) screen for provisioning new users and updating existing attributes and RBAC role assignments.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/users/new` (`create`, `users:manage`), `/admin/users/:id/edit` (`edit`) |
| Auth Requirement | Authenticated |
| Required Permissions | `users:manage` / `rbac:manage` / `users:manage_2fa` |
| Entry From | `ADM-USR-01` |
| Exits To | `ADM-USR-01` on save or cancel |

## 3. Layout

Breadcrumb, credentials section (create mode), profile/org/role section, save and cancel buttons.

![ADM-USR-02 User Create](./images/user-new.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Email | `input[type=email]` | create | Yes | empty | Valid email | `user-input-email` | `admin.users.emailLabel` |
| Initial Password | `input[type=password]` | create | Yes | empty | `autocomplete="new-password"`, >=12 chars | `user-input-password` | `admin.users.passwordLabel` |
| Display Name (JA) | `input` | both | Yes | empty / existing | Required | `user-input-name-ja` | `admin.users.nameJaLabel` |
| Display Name (EN) | `input` | both | Yes | empty / existing | Required | `user-input-name-en` | `admin.users.nameEnLabel` |
| Department | `select` | both | Yes | selected | Active department | `user-select-department` | `admin.users.departmentLabel` |
| Tier | `select` | both | Yes | selected | `employee`/`manager`/`department_head` | `user-select-tier` | `admin.users.tierLabel` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Save | `user-submit` | create / edit | Valid input | `createAdminUser` / `updateAdminUser` (+ `replaceUserRoles`) | Toast + list | Shows `user-form-error` |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `createAdminUser` | `POST /api/v1/admin/users` | `CreateUserRequest` | `201 Created` | `401`, `403`, `409`, `422`, `429` |
| `updateAdminUser` | `PUT /api/v1/admin/users/{userId}` | `UpdateUserRequest` | `200 OK` | `401`, `403`, `404`, `409`, `422`, `429` |
| `getAdminUser` | `GET /api/v1/admin/users/{userId}` | none | `200 OK` | `401`, `403`, `404`, `429` |
| `replaceUserRoles` | `PUT /api/v1/admin/users/{userId}/roles` | `ReplaceUserRolesRequest` | `200 OK` | `401`, `403`, `404`, `409`, `422`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Default | Editable form | Save enabled |
| Not found (`edit`) | `user-not-found` | Back link only |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Toast | `admin.users.createdToast` | Created |
| Toast | `admin.users.updatedToast` | Updated |

## 9. Permissions & Security

- Password field uses `autocomplete="new-password"`.
- Related audit events: `admin.user_created`, `admin.user_updated`, `admin.user_roles_updated`.

## 10. i18n & Accessibility

- Password visibility toggle (`user-toggle-password`) and unsaved-changes guard.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Vitest | `web/src/__tests__/tier-labels-and-confirms.spec.ts` | `autocomplete="new-password"` |
| Playwright E2E | `web/e2e/admin-users.spec.ts` | Provision and edit |

## 12. Limitations & History

### Limitations

- None.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D4` | Initial doc |
