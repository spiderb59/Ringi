# Screen Design Docs Index

This directory maintains the **Screen Design Docs (Japanese source of truth, English mirror)** for all Ringi screens.
See [CONVENTIONS.md](./CONVENTIONS.md) for authoring rules and [TEMPLATE.md](./TEMPLATE.md) for the standard structure.

> [!NOTE]
> The legacy `user/README.md` and `admin/README.md` files will be retired in `D7`. All new specs and updates go into the per-screen documents listed below.

## Screen Catalog (20 Screens + Shared Shells)

| Screen ID | Name | Routes | Required Permissions | Kind | Planned Path | Status |
| --- | --- | --- | --- | --- | --- | --- |
| `SYS-01` | Authenticated Shell | `/*` (authenticated layout) | authenticated | Shell | [system/SYS-01-authenticated-shell.md](./system/SYS-01-authenticated-shell.md) | Complete (`D2`) |
| `SYS-02` | Centered Auth Shell | `/login`, `/login/2fa` | none | Shell | [system/SYS-02-centered-auth-shell.md](./system/SYS-02-centered-auth-shell.md) | Complete (`D2`) |
| `AUTH-01` | Sign In | `/login` | none | User | [auth/AUTH-01-login.md](./auth/AUTH-01-login.md) | Complete (`D1`) |
| `AUTH-02` | Two-Factor Auth (OTP / Passkey) | `/login/2fa` | pre-auth (`preauth`) | User | [auth/AUTH-02-two-factor.md](./auth/AUTH-02-two-factor.md) | Complete (`D2`) |
| `ACCT-01` | Account & Security | `/account/security` | authenticated | User | [account/ACCT-01-account-security.md](./account/ACCT-01-account-security.md) | Complete (`D2`) |
| `ADM-DEP-01` | Departments List | `/admin/departments` | `departments:manage` | Admin | [admin/ADM-DEP-01-departments-list.md](./admin/ADM-DEP-01-departments-list.md) | Complete (`D3`) |
| `ADM-DEP-02` | Department Create / Edit | `/admin/departments/new`, `/admin/departments/:id/edit` | `departments:manage` | Admin (shared, `mode` column) | [admin/ADM-DEP-02-department-edit.md](./admin/ADM-DEP-02-department-edit.md) | Complete (`D3`) |
| `ADM-DEP-03` | Tier Labels | `/admin/departments/tier-labels` | `departments:manage` | Admin | [admin/ADM-DEP-03-tier-labels.md](./admin/ADM-DEP-03-tier-labels.md) | Complete (`D3`) |
| `ADM-USR-01` | Users List | `/admin/users` | `users:manage` / `rbac:manage` / `users:manage_2fa` | Admin | [admin/ADM-USR-01-users-list.md](./admin/ADM-USR-01-users-list.md) | Complete (`D4`) |
| `ADM-USR-02` | User Create / Edit | `/admin/users/new`, `/admin/users/:id/edit` | `users:manage` / `rbac:manage` | Admin (shared, `mode` column) | [admin/ADM-USR-02-user-edit.md](./admin/ADM-USR-02-user-edit.md) | Complete (`D4`) |
| `ADM-ROL-01` | Roles List | `/admin/roles` | `rbac:manage` | Admin | [admin/ADM-ROL-01-roles-list.md](./admin/ADM-ROL-01-roles-list.md) | Complete (`D5`) |
| `ADM-ROL-02` | Role Create / Edit | `/admin/roles/new`, `/admin/roles/:id/edit` | `rbac:manage` | Admin (shared, `mode` column) | [admin/ADM-ROL-02-role-edit.md](./admin/ADM-ROL-02-role-edit.md) | Complete (`D5`) |
| `ADM-CAT-01` | Request Types List | `/admin/request-types` | `catalog:manage` | Admin | [admin/ADM-CAT-01-request-types-list.md](./admin/ADM-CAT-01-request-types-list.md) | Complete (`U3`) |
| `ADM-CAT-02` | Request Type Create / Edit | `/admin/request-types/new`, `/admin/request-types/:id/edit` | `catalog:manage` | Admin (shared, `mode` column) | [admin/ADM-CAT-02-request-type-edit.md](./admin/ADM-CAT-02-request-type-edit.md) | Complete (`U3`) |
| `ADM-CAT-03` | Approval Chain Builder | `/admin/request-types/:id/chain` | `catalog:manage` | Admin | [admin/ADM-CAT-03-chain-builder.md](./admin/ADM-CAT-03-chain-builder.md) | Complete (`U3`) |
| `USR-WF-01` | Pending Approvals Dashboard | `/pending` | `steps:act_assigned` | User | [user/USR-WF-01-pending-dashboard.md](./user/USR-WF-01-pending-dashboard.md) | Complete (`U5`) |
| `USR-WF-02` | Scoped Request Lists | `/requests`, `/requests/watched`, `/requests/department` | `requests:read_own` / `requests:read_department_subordinates` | User | [user/USR-WF-02-requests-list.md](./user/USR-WF-02-requests-list.md) | Complete (`U5`) |
| `USR-WF-03` | Request Compose & Resubmit | `/requests/new`, `/requests/:id/edit` | `requests:create` | User | [user/USR-WF-03-request-compose.md](./user/USR-WF-03-request-compose.md) | Complete (`U5`) |
| `USR-WF-04` | Request Detail & Timeline | `/requests/:id` | authenticated (IDOR) | User | [user/USR-WF-04-request-detail.md](./user/USR-WF-04-request-detail.md) | Complete (`U5`) |
| `USR-WF-05` | Decided Request Print View | `/requests/:id/print` | authenticated (decided) | User | [user/USR-WF-05-request-print.md](./user/USR-WF-05-request-print.md) | Complete (`U5`) |

## Authoring & Review Order

- **`D0`**: Conventions, template, and index (this commit)
- **`D1`**: `AUTH-01` exemplar + `scripts/check_screen_docs.py` (reviewer checkpoint)
- **`D2`**: Auth, account, and shells (`AUTH-02`, `ACCT-01`, `SYS-01`, `SYS-02`)
- **`D3`**: Departments (`ADM-DEP-01`, `ADM-DEP-02`, `ADM-DEP-03`)
- **`D4`**: Users (`ADM-USR-01`, `ADM-USR-02`)
- **`D5`**: Roles (`ADM-ROL-01`, `ADM-ROL-02`)
- **`D6`**: Playwright screenshot automation (`make docs-screens`)
- **`D7`**: Retire legacy screen READMEs
