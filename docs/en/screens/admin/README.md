# Admin Screens — Engineering Specification

> **Status**: Shipped (`U2` + `U2.1`) · **Architecture**: Left sidebar shell (`AuthenticatedShell.vue`), **list-only** landing pages with server-side pagination/search/sort (`URL` query synced), dedicated deep-linkable create/edit routes with breadcrumbs & unsaved-changes guards, queued toasts (`ToastRegion.vue`), and modal destructive confirmations (`ConfirmDialog.vue`).

## 1. Route & RBAC Permission Matrix

All routes render inside `AuthenticatedShell.vue`. Unauthorized authenticated users are redirected to `/account/security`; anonymous users are redirected to `/login`.

| Route | Component | Required Permission (any of) | Mode |
|---|---|---|---|
| `/admin/departments` | `DepartmentsView.vue` | `departments:manage` | List-only (paginated) |
| `/admin/departments/new` | `DepartmentEditView.vue` | `departments:manage` | Create form + breadcrumbs |
| `/admin/departments/:id/edit` | `DepartmentEditView.vue` | `departments:manage` | Edit form + leader pickers |
| `/admin/departments/tier-labels` | `TierLabelsView.vue` | `departments:manage` | Bilingual tier display overrides |
| `/admin/users` | `UsersView.vue` | `users:manage`, `rbac:manage`, `users:manage_2fa` | List-only (paginated) |
| `/admin/users/new` | `UserEditView.vue` | `users:manage` | Provision form + password toggle |
| `/admin/users/:id/edit` | `UserEditView.vue` | `users:manage`, `rbac:manage`, `users:manage_2fa` | Edit profile & role assignments |
| `/admin/roles` | `RolesView.vue` | `rbac:manage` | List-only (paginated + chips) |
| `/admin/roles/new` | `RoleEditView.vue` | `rbac:manage` | Create + grouped permission matrix |
| `/admin/roles/:id/edit` | `RoleEditView.vue` | `rbac:manage` | Edit + system-role code lock |

## 2. Shared Interaction Contracts

- **Server-side pagination & sorting**: `limit` (`10`/`20`/`50`, API max `100`), `offset`, `search` (300ms debounced), and whitelisted `sort` (`aria-sort`). All list state lives in the URL query string and resets to page 1 on filter/search/sort/page-size change. See [API Architecture](../../architecture/api.md).
- **Feedback**: Mutations display top-right queued toasts (`toast-success` `aria-live="polite"`, `toast-error` `aria-live="assertive"`). Destructive actions confirm via `ConfirmDialog.vue` (focus trapped, Esc/backdrop dismiss, focus restored to trigger).
- **Unsaved-changes guard**: All create/edit pages track form dirty state and guard navigation via `onBeforeRouteLeave` + `ConfirmDialog`.
- **Designed states**: Loading skeleton (`aria-busy="true"`), error panel with Retry button, and empty state with contextual CTA (`Clear filters` or `New ...`).

## 3. Departments & Tier Labels

### 3.1 Departments List (`/admin/departments`)

- **API**: `GET /api/v1/admin/departments`, `DELETE /api/v1/admin/departments/{id}`.
- **Sort whitelist**: `code`, `-code`, `name`, `-name` (tiebreaker `id ASC`).
- **Delete safety**: Conflict errors (`409` when department has members) surface as an error toast.
- **Key `data-testid`s**: `admin-departments-view`, `dept-new-button`, `tier-labels-button`, `depts-search-input`, `depts-sort-code`, `depts-sort-name`, `dept-row-<code>`, `dept-edit-<code>`, `dept-delete-<code>`, `pagination-bar`.

![Departments List Screen](images/departments.png)

### 3.2 Create / Edit Department (`/admin/departments/new`, `/admin/departments/:id/edit`)

- **API**: `POST /api/v1/admin/departments`, `PUT /api/v1/admin/departments/{id}`, `GET /api/v1/users/directory`.
- **Validation**: Required markers and inline field errors for `code`, `name_ja`, `name_en`. Leader pickers (`primary_section_chief_id`, `primary_department_head_id`) appear on edit and filter by exact tier within the department.
- **Key `data-testid`s**: `admin-department-edit-view`, `department-form`, `dept-input-code`, `dept-input-name-ja`, `dept-input-name-en`, `dept-select-chief`, `dept-select-head`, `dept-submit`, `dept-cancel`.

![Create Department Screen](images/department-new.png)

### 3.3 Hierarchy Tier Labels (`/admin/departments/tier-labels`)

- **API**: `GET /api/v1/tier-labels` (authenticated read, fixed-catalog exemption), `PUT /api/v1/admin/tier-labels` (requires `departments:manage`, full-set **REPLACE** semantics).
- **Behaviour**: Shows default values and `overridden` indicator; never freezes defaults into overrides on save; distinct `:aria-label` per reset button (`Reset to default: <tier>`); rejects control/format/line-separator characters and strings `> 40` runes (`422`).
- **Key `data-testid`s**: `admin-tier-labels-view`, `tier-labels-form`, `tier-input-<tier>-{ja,en}`, `tier-reset-<tier>`, `tier-overridden-<tier>`, `tier-labels-submit`, `tier-labels-notice`.

![Tier Labels Screen](images/tier-labels.png)

## 4. User Management

### 4.1 Users List (`/admin/users`)

- **API**: `GET /api/v1/admin/users`, `DELETE /api/v1/admin/users/{id}/sessions`, `DELETE /api/v1/admin/users/{id}/passkeys`, `DELETE /api/v1/admin/users/{id}`.
- **Filters**: Debounced `search`, `department_id`, `department_tier`, `status` (`active`/`inactive`), plus `Clear filters`.
- **Sort whitelist**: `email`, `-email`, `name`, `-name` (tiebreaker `id ASC`).
- **Modal confirmations**: Revoke sessions, reset passkeys, and deactivate user all open `ConfirmDialog` naming the target email and consequence.
- **Note**: Department and role dropdown option lookups request `limit: 100` (matching `MaxListLimit`).
- **Key `data-testid`s**: `admin-users-view`, `user-new-button`, `users-filter-search`, `users-filter-department`, `users-filter-tier`, `users-filter-status`, `users-filter-clear`, `users-sort-email`, `users-sort-name`, `user-row-<email>`, `user-edit-<email>`, `user-revoke-sessions-<email>`, `user-reset-passkeys-<email>`, `user-deactivate-<email>`, `pagination-bar`.

![Users List Screen](images/users.png)

### 4.2 Provision / Edit User (`/admin/users/new`, `/admin/users/:id/edit`)

- **API**: `POST /api/v1/admin/users`, `PUT /api/v1/admin/users/{id}`, `PUT /api/v1/admin/users/{id}/roles`.
- **UX**: `autocomplete="new-password"` and password visibility toggle (`Show`/`Hide`, `aria-pressed`) on create; role checkboxes gated by `rbac:manage`; `loadFormContext` paginates forward if `total > 100` so deep-link edits always resolve.
- **Key `data-testid`s**: `admin-user-edit-view`, `user-form`, `user-input-email`, `user-input-password`, `user-toggle-password`, `user-input-name-ja`, `user-input-name-en`, `user-select-department`, `user-select-tier`, `user-role-checkbox-<code>`, `user-submit`, `user-cancel`.

![Create User Screen](images/user-new.png)

## 5. Roles & Permissions (RBAC)

### 5.1 Roles List (`/admin/roles`)

- **API**: `GET /api/v1/admin/rbac/roles`, `DELETE /api/v1/admin/rbac/roles/{id}`.
- **Presentation**: Permission codes render as **chips/pills**; built-in system roles display a `System` badge and hide the Delete action; custom roles with assigned users (`user_count > 0`) disable Delete with an explanatory tooltip.
- **Sort whitelist**: `code`, `-code`, `name`, `-name` (default `is_system DESC, code ASC, id ASC`).
- **Key `data-testid`s**: `admin-roles-view`, `role-new-button`, `roles-search-input`, `roles-sort-code`, `roles-sort-name`, `role-row-<code>`, `role-edit-<code>`, `role-delete-<code>`, `pagination-bar`.

![Roles List Screen](images/roles.png)

### 5.2 Create / Edit Role & Grouped Permission Matrix (`/admin/roles/new`, `/admin/roles/:id/edit`)

- **API**: `POST /api/v1/admin/rbac/roles`, `PUT /api/v1/admin/rbac/roles/{id}`, `GET /api/v1/admin/rbac/permissions` (fixed-catalog exemption, 16 permissions).
- **Grouped Permission Matrix**: Permissions are grouped automatically by code prefix (`admin`, `audit`, `catalog`, `delegations`, `departments`, `jobs`, `rbac`, `requests`, `steps`, `users`). Each group has a select-all checkbox with live `indeterminate` state and selected count (`X/Y`). Top header displays total selected count and a live permission search box. System roles lock their `code` input on edit.
- **Key `data-testid`s**: `admin-role-edit-view`, `role-form`, `role-input-code`, `role-input-name-ja`, `role-input-name-en`, `role-permission-matrix`, `role-perm-search`, `role-selected-count`, `role-perm-group-<prefix>`, `role-perm-group-toggle-<prefix>`, `role-perm-<code>`, `role-submit`, `role-cancel`.

![Create Role & Permission Matrix Screen](images/role-new.png)

## 6. Known Issues & Operational Notes

- `PUT /api/v1/admin/tier-labels` uses full-set REPLACE without an optimistic concurrency version token (last write wins if two admins save simultaneously).
- Dev-tools endpoints (`/api/v1/admin/dev-tools/testdata/*`) are registered only when `TESTDATA_ENABLED=on` (QA stack) and return `404` in Dev and Production.
- Some non-critical audit writes remain best-effort; `internal/store/testdata_store.go` uses a dedicated `insertAudit` helper rather than `insertAuditEntry`.
- Screenshots in this document are captured on a fresh `make qa-reset` seed (`QA` department, `admin@qa.local`, `applicant@qa.local`) so zero E2E leftovers appear.
