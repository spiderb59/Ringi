# Admin Screen Designs — Ringi

## 1. Shipped Unit 2 Admin Screens

All admin routes are wrapped with `web/src/views/admin/` thin route views delegating API/state logic to composables (`useAdminDepartments`, `useAdminUsers`, `useAdminRoles`) and rendering presentational child components under `web/src/components/admin/`.

### Departments & Tier Display Labels (`/admin/departments`)
- **Departments CRUD** (`GET/POST /api/v1/admin/departments`, `GET/PUT/DELETE /api/v1/admin/departments/{departmentId}`):
  - Lists active/inactive status, member count, and department head count (multiple department heads per department supported).
  - Create/edit form supports optional primary section chief and primary department head selection from department members.
  - Inline two-step delete confirmation; deleting a department with assigned members returns `409 Conflict` and displays the error banner.
- **Tier Display Labels** (`TierLabelsForm.vue`):
  - **Read**: `GET /api/v1/tier-labels` — available to **any authenticated user** (no permission, no CSRF). Returns `{ employee, manager, department_head }`, each with `{ label, default, overridden }`.
  - **Update**: `PUT /api/v1/admin/tier-labels` — requires `departments:manage` + CSRF. Uses **full REPLACE semantics**: omitted tiers or tiers with both `ja` and `en` empty after trimming are cleared back to built-in defaults; a single empty language falls back per language.
  - Validates `<= 40` runes and rejects Unicode control (`Cc`), format (`Cf`, e.g. `U+202E`, `U+200B`), and line/paragraph separator (`Zl`/`Zp`, `U+2028`, `U+2029`) characters before any DB write or audit event (`422`).
  - Form displays defaults as helper text, a text-only `"Overridden"` badge, and per-tier `"Reset to default"` buttons with distinct `aria-label`s. Save emits only changed non-default languages so defaults are never frozen into overrides.

![Departments & Tier Labels Admin Screen](images/departments.png)

### Users & Security Controls (`/admin/users`)
- Filter bar (`search`, `department_id`, `department_tier`, `is_active`).
- Provision / edit user (`POST /api/v1/admin/users`, `PUT /api/v1/admin/users/{userId}`) with `autocomplete="new-password"` on the create password input and `autocomplete="off"` on text inputs.
- Role assignment checkboxes (`PUT /api/v1/admin/users/{userId}/roles`, guarded by `rbac:manage`).
- Inline two-step confirmations with keyed template-ref focus management (focus moves to confirm on open, returns to trigger on cancel; zero API calls before confirm):
  - **Revoke sessions** (`DELETE /api/v1/admin/users/{userId}/sessions`): signs user out on all devices.
  - **Reset passkeys** (`DELETE /api/v1/admin/users/{userId}/passkeys`, `users:manage_2fa`): removes all registered passkeys.
  - **Deactivate** (`DELETE /api/v1/admin/users/{userId}`): immediately kills live sessions and prevents fresh login (`409` protects the last active admin).

![Users Management Admin Screen](images/users.png)

### Roles & Managed RBAC (`/admin/roles`)
- Lists built-in system roles (`is_system` badge; delete button hidden and backend returns `409`) and custom roles with assigned user counts and permission codes.
- Create / edit custom roles (`POST/PUT /api/v1/admin/rbac/roles`) with permission checkboxes loaded from `GET /api/v1/admin/rbac/permissions`.
- Inline two-step delete confirmation for custom roles (`DELETE /api/v1/admin/rbac/roles/{roleId}`).

![Roles & RBAC Admin Screen](images/roles.png)

## 2. Permission Matrix (`web/src/router/index.ts`)

| Route | Required Permission(s) | Unauthorized Authenticated Behavior |
|---|---|---|
| `/admin/departments` | `departments:manage` | Redirect to `/account/security`; nav link hidden |
| `/admin/users` | `users:manage` \| `rbac:manage` \| `users:manage_2fa` | Redirect to `/account/security`; nav link hidden |
| `/admin/roles` | `rbac:manage` | Redirect to `/account/security`; nav link hidden |

Anonymous visits to any `/admin/*` route redirect to `/login`.

## 3. Gated System Dev Tools API Surface (`QA Foundation` → UI in `U7`)

- `/api/v1/admin/dev-tools/testdata/*` (`POST /generate`, `GET /jobs/{jobId}`, `GET /batches`, `DELETE /batches/{batchId}`) requires both `TESTDATA_ENABLED=on` and the `admin` role.
- When `TESTDATA_ENABLED` is off (default in dev and production), all dev-tools endpoints return `404 Not Found`.

## 4. Known Issues

- **Tier-label lost updates**: `PUT /api/v1/admin/tier-labels` uses full-set REPLACE semantics with no optimistic concurrency / version token. If two admins concurrently edit different tiers, the later write overwrites the earlier change (last write wins).
- **Best-effort audit writes**: Some audit paths are recorded outside larger cross-service transactions rather than strictly coupled to a single distributed transaction boundary.
- **Separate `testdata` audit helper**: `internal/store/testdata_store.go`'s `insertAudit` calls `q.InsertAuditEvent` directly instead of routing through `insertAuditEntry` (`internal/store/store_audit.go`), so `testdata` job events do not inherit HTTP `reqid` context fallback.

## 5. Upcoming Admin Screens (`U3`–`U7`)

- Request Types & Chain Builder (`U3`), Actionable System Manager Operational Dashboard, Audit Explorer, Embedded Bilingual Design Docs Viewer, and Dev Tools Panel (`U7`).
