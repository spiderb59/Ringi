# REST API Design & Docker Swagger UI Specification — Ringi

> **Contract-First Per-Unit Rule**: `api/openapi.yaml` (OpenAPI 3.1) is the single HTTP contract source of truth (`go-http-production`, `go-vue-spa-integration`). Every capability has its own dedicated resource endpoint using standard HTTP methods (`GET`, `POST`, `PUT`, `DELETE`). Each unit (`U1`–`U7`) adds its endpoints to `api/openapi.yaml`, regenerates TypeScript client types (`openapi-typescript api/openapi.yaml -o web/src/api/schema.d.ts`), and exposes them live in the **Docker-hosted Swagger UI** service.

---

## 1. Docker-Hosted Swagger UI & API Conventions

### Docker Compose Hosting (`U1` + `QA Foundation`)
- **Dev Stack (`compose.yaml`)**: `app` (`:8080`), `postgres` (`:5434`), `mailpit` (`:8025` UI / `:1025` SMTP), and one shared **`swagger-ui` (`:8081`)** mounting `./api/openapi.yaml` read-only (`withCredentials: true`, targeting both `http://localhost:8080` Dev and `http://localhost:8090` QA).
- **Isolated QA Stack (`compose.qa.yaml`, project `ringi-qa`, `.env.qa`)**: `app` (`:8090`, `APP_ENV=qa`, `TESTDATA_ENABLED=on`), `postgres` (`:5435`, volume `ringi_qa`), and `mailpit` (`:8026` UI / `:1026` SMTP). Each app binary also serves its embedded OpenAPI contract at `GET /api/openapi.yaml`.

### Global HTTP & Security Conventions
- **Versioned prefix**: All business endpoints live under `/api/v1/...` (health probes live at `/healthz` and `/readyz`).
- **Dedicated endpoints & HTTP verbs**:
  - `GET`: safe, side-effect-free resource reads, lists, and streaming exports.
  - `POST`: resource creation, two-stage auth/WebAuthn challenges, and state-machine transitions (`submit`, `resubmit`, `approve`, `return`, `reject`, operational job triggers).
  - `PUT`: idempotent full/structured updates to mutable resources or state flags (`read`, `roles`, `steps`, `preferences`).
  - `DELETE`: resource removal, session logout/revocation, watcher removal, passkey removal, early delegation revocation, or soft-deactivation where historical foreign keys must remain intact.
- **Authentication & CSRF**: Cookie auth (`httpOnly`, `SameSite=Lax`) documented as an OpenAPI `apiKey` (`in: cookie`) scheme + `X-CSRF-Token` header scheme required on `POST`, `PUT`, and `DELETE`.
- **Error Envelope & IDOR Non-Enumeration**:
  - Central `e.HTTPErrorHandler` (`go-echo`) returns `{ "error": { "code": "...", "message": "...", "details": [...] } }`.
  - Unknown `/api/*` routes always return JSON `404` (never `index.html`).
  - Unauthorized cross-user or cross-department by-ID lookups return **`404 Not Found`** (preventing ID enumeration); missing RBAC role capability on collection/admin routes returns **`403 Forbidden`**; validation failures (such as rejection comments `< 10` characters or self-approving chain resolution) return **`422 Unprocessable Entity`**.

---

## 2. Per-Unit Endpoint Catalog

### Unit 1 (`U1`) & QA Foundation (`U1-QA`) — Probes, Spec, Metadata & Gated Dev-Tools
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/healthz` | Public | Liveness probe (`200 OK`, zero external dependency checks). |
| `GET` | `/readyz` | Public | Readiness probe (`200 OK` / `503 Service Unavailable`, bounded Postgres ping). |
| `GET` | `/api/openapi.yaml` | Public | Embedded OpenAPI 3.1 contract served directly by each app instance (`:8080` / `:8090`). |
| `GET` | `/api/v1/meta` | Public | Build version, default locale (`ja`), `product_name`, and server `environment` (`development \| qa \| production`) driving the QA banner. |
| `POST` | `/api/v1/admin/dev-tools/testdata/generate` | `TESTDATA_ENABLED=on` + `admin` (`404` when off) | Enqueue async journey generation (`{ pattern \| "all", count?, seed?, clean? }`) → `202 Accepted` + `{ job_id, batch_id }`. |
| `GET` | `/api/v1/admin/dev-tools/testdata/jobs/{jobId}` | `TESTDATA_ENABLED=on` + `admin` (`404` when off) | Inspect async job status, progress, and error details. |
| `GET` | `/api/v1/admin/dev-tools/testdata/batches` | `TESTDATA_ENABLED=on` + `admin` (`404` when off) | List generated test-data batches (`pattern`, `seed`, `counts`, `status`). |
| `DELETE` | `/api/v1/admin/dev-tools/testdata/batches/{batchId}` | `TESTDATA_ENABLED=on` + `admin` (`404` when off) | Delete exact domain rows recorded in `testdata_records` for `batchId` (leaving `audit_events` intact) and emit `testdata.batch_cleaned`. |

---

### Unit 2 (`U2`) — Authentication, Mandatory 2FA, Self-Service Passkeys, Departments, Users & Managed RBAC

#### 2.1 Session & Two-Factor Authentication
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/login` | Public | Verify email + `argon2id` password; establish `2fa_pending` challenge (sends Email OTP via SMTP/Mailpit or signals enrolled Passkeys). |
| `POST` | `/api/v1/auth/2fa/email/verify` | `2fa_pending` | Verify 6-digit Email OTP; upgrade to full `httpOnly` session + CSRF token. |
| `POST` | `/api/v1/auth/2fa/email/resend` | `2fa_pending` | Rate-limited resend of Email OTP to Mailpit/SMTP. |
| `POST` | `/api/v1/auth/2fa/passkey/begin` | `2fa_pending` | Issue WebAuthn assertion challenge options for `2fa_pending` user. |
| `POST` | `/api/v1/auth/2fa/passkey/finish` | `2fa_pending` | Verify WebAuthn assertion; upgrade to full `httpOnly` session + CSRF token. |
| `DELETE` | `/api/v1/auth/session` | Authenticated | Sign out, delete current server session, and clear session cookie. |
| `GET` | `/api/v1/auth/me` | Authenticated | Current user profile, classified department + tier, effective RBAC roles/permissions, and CSRF token. |
| `PUT` | `/api/v1/auth/me/preferences` | Authenticated | Update own UI preferences (`locale: ja \| en`). |
| `PUT` | `/api/v1/auth/me/password` | Authenticated | Change own password (verifies current password; revokes other sessions). |

#### 2.2 Self-Service Passkeys (Account Security — Including Admin's Own Account)
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/auth/me/passkeys` | Authenticated | List caller's own registered WebAuthn Passkeys. |
| `POST` | `/api/v1/auth/me/passkeys/begin` | Authenticated | Begin WebAuthn Passkey registration ceremony. |
| `POST` | `/api/v1/auth/me/passkeys/finish` | Authenticated | Complete registration and save Passkey credential + label. |
| `PUT` | `/api/v1/auth/me/passkeys/{passkeyId}` | Authenticated (Owner IDOR) | Update device label on caller's own Passkey (`404` if not owned). |
| `DELETE` | `/api/v1/auth/me/passkeys/{passkeyId}` | Authenticated (Owner IDOR) | Delete caller's own Passkey (`404` if not owned). |

#### 2.3 Multi-Department Hierarchy
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/departments` | Authenticated | List active departments (`Product`, `Sales`, `Customer Service`, etc.) for UI badges and filters. |
| `GET` | `/api/v1/admin/departments` | `departments:manage` | List all departments (active + inactive) with classified managers and multiple Department Heads. |
| `POST` | `/api/v1/admin/departments` | `departments:manage` | Create a new department. |
| `GET` | `/api/v1/admin/departments/{departmentId}` | `departments:manage` | Get department details, leadership assignments, and member counts. |
| `PUT` | `/api/v1/admin/departments/{departmentId}` | `departments:manage` | Update department names, primary section chief / department head, and active flag. |
| `DELETE` | `/api/v1/admin/departments/{departmentId}` | `departments:manage` | Archive/delete unused department (`409` if users or requests still belong to it). |

#### 2.4 Users & Admin 2FA / Session Controls
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/users/directory` | Authenticated | Safe active user directory (ID, name JA/EN, department, tier) for Watcher/CC and Delegation pickers. |
| `GET` | `/api/v1/admin/users` | `users:manage` | List/filter users by `department_id`, `department_tier`, RBAC role, and `is_active`. |
| `POST` | `/api/v1/admin/users` | `users:manage` | Create user with mandatory `department_id`, `department_tier`, optional same-department `reports_to_id`, initial password, and RBAC roles. |
| `GET` | `/api/v1/admin/users/{userId}` | `users:manage` | Inspect user record, department chain position, RBAC roles, and 2FA Passkey enrolment count. |
| `PUT` | `/api/v1/admin/users/{userId}` | `users:manage` | Update user profile, department classification, `reports_to_id`, `is_finance_approver`, and `is_active`. |
| `DELETE` | `/api/v1/admin/users/{userId}` | `users:manage` | Deactivate user and immediately revoke active sessions (preserves audit FK history; `409` on last active admin). |
| `PUT` | `/api/v1/admin/users/{userId}/roles` | `rbac:manage` | Replace user's assigned RBAC role set (`409` if stripping `rbac:manage` from last active admin). |
| `DELETE` | `/api/v1/admin/users/{userId}/sessions` | `users:manage` | Force-revoke all active sessions for a user. |
| `DELETE` | `/api/v1/admin/users/{userId}/passkeys` | `users:manage_2fa` | Audited Passkey reset for a locked-out user (returns account to Password + Email OTP). |

#### 2.5 Managed RBAC Roles & Permissions
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/admin/rbac/permissions` | `rbac:manage` | List all granular permission codes and JA/EN descriptions. |
| `GET` | `/api/v1/admin/rbac/roles` | `rbac:manage` | List all system and custom RBAC roles with permission sets. |
| `POST` | `/api/v1/admin/rbac/roles` | `rbac:manage` | Create a new custom RBAC role with selected permissions. |
| `GET` | `/api/v1/admin/rbac/roles/{roleId}` | `rbac:manage` | Get single RBAC role and assigned user count. |
| `PUT` | `/api/v1/admin/rbac/roles/{roleId}` | `rbac:manage` | Update RBAC role names and mapped permissions. |
| `DELETE` | `/api/v1/admin/rbac/roles/{roleId}` | `rbac:manage` | Delete custom RBAC role (`409` if `is_system = true` or assigned to users). |

---

### Unit 3 (`U3`) — Request Types & Approval Chain Configuration (Amount Rule as Data)

| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/request-types` | Authenticated | List active request types (`経費`, `休暇`, `購買`, `汎用`, etc.) for request creation. |
| `GET` | `/api/v1/request-types/{typeId}` | Authenticated | Get active request type field definitions (`amount_policy`, `field_defs`). |
| `POST` | `/api/v1/request-types/{typeId}/preview-chain` | `requests:create` | Preview resolved approval chain for caller's department + entered `amount_yen` (evaluates `min_amount_yen` and `Q2=B` self-resolution check). |
| `GET` | `/api/v1/admin/request-types` | `catalog:manage` | List all request types (active + inactive) with step counts. |
| `POST` | `/api/v1/admin/request-types` | `catalog:manage` | Create a new request type. |
| `GET` | `/api/v1/admin/request-types/{typeId}` | `catalog:manage` | Get request type details + ordered `workflow_steps`. |
| `PUT` | `/api/v1/admin/request-types/{typeId}` | `catalog:manage` | Update request type metadata, `amount_policy`, `field_defs`, and `is_active`. |
| `DELETE` | `/api/v1/admin/request-types/{typeId}` | `catalog:manage` | Archive/delete unused request type (`409` if referenced by requests). |
| `GET` | `/api/v1/admin/request-types/{typeId}/steps` | `catalog:manage` | Get ordered workflow steps (`position`, `user \| role`, `min_amount_yen`). |
| `PUT` | `/api/v1/admin/request-types/{typeId}/steps` | `catalog:manage` | Atomically replace ordered workflow steps and Yen thresholds for a request type. |

---

### Units 4 & 5 (`U4`–`U5`) — Requests Lifecycle, Step Decisions, Watchers/CC, Comments, Queues & Print View

#### 4.1 Queues & Scoped Request Lists
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/dashboard/pending` | `steps:act_assigned` | Pending-Approvals Dashboard (*"Waiting for you"*, sorted `activated_at ASC` oldest-first, including active delegated steps). |
| `GET` | `/api/v1/requests` | `requests:read_own` | **My Requests** (`applicant_id == caller.id`, filterable by `status`, `request_type_id`). |
| `GET` | `/api/v1/requests/watched` | Authenticated | **Shared with Me / CC （参考共有）** (`status <> 'draft'` where caller is in `request_watchers`). |
| `GET` | `/api/v1/requests/department` | `requests:read_department_subordinates` | **Department Requests** (submitted requests of lower-tier subordinates in `caller.department_id` only). |

#### 4.2 Request CRUD, Lifecycle & Decided Print Sheet
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/requests` | `requests:create` | Create a private `draft` request. |
| `GET` | `/api/v1/requests/{requestId}` | Dept/Workflow/Watcher IDOR | Full request detail, multi-cycle `step_instances` timeline, watchers, comments, and caller permissions (`404` on unauthorized ID). |
| `PUT` | `/api/v1/requests/{requestId}` | Owner IDOR (`applicant_id`) | Update request fields (valid only while `status IN ('draft', 'returned')`). |
| `DELETE` | `/api/v1/requests/{requestId}` | Owner IDOR (`applicant_id`) | Delete unsubmitted `draft` request (`409` once submitted). |
| `POST` | `/api/v1/requests/{requestId}/submit` | Owner IDOR (`applicant_id`) | Submit `draft` → instantiate resolved chain (`min_amount_yen`, `Q2=B`) and activate Step 1. |
| `POST` | `/api/v1/requests/{requestId}/resubmit` | Owner IDOR (`applicant_id`) | Resubmit edited `returned` request → increment cycle and resume directly at returning step (`Q1=B`, unless amount edit changed chain structure). |
| `POST` | `/api/v1/requests/{requestId}/withdraw` | Owner IDOR (`applicant_id`) | Withdraw own `in_review` request (`reason >= 10` trimmed chars required) → terminal `withdrawn` status, cancels queued steps, notifies active approver + watchers. |
| `GET` | `/api/v1/requests/{requestId}/print` | Dept/Workflow/Watcher IDOR | Formal decided 稟議書 print payload (`status IN ('approved', 'rejected')`, 決裁欄 seal grid + proxy attribution). |

#### 4.3 Step Actions
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/requests/{requestId}/steps/{stepId}/approve` | `steps:act_assigned` + Active Assignee/Delegate | Approve active step (optional comment); advance chain or complete request. |
| `POST` | `/api/v1/requests/{requestId}/steps/{stepId}/return` | `steps:act_assigned` + Active Assignee/Delegate | Return （差し戻し） active step to applicant (proper comment `>= 10` trimmed chars required). |
| `POST` | `/api/v1/requests/{requestId}/steps/{stepId}/reject` | `steps:act_assigned` + Active Assignee/Delegate | Reject （却下） active step permanently (proper comment `>= 10` trimmed chars required). |

#### 4.4 Watchers / CC （参考共有） & Discussion Comments
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/requests/{requestId}/watchers` | Dept/Workflow/Watcher IDOR | List Watchers / CC on request. |
| `POST` | `/api/v1/requests/{requestId}/watchers` | Applicant or Chain Approver/Manager | Add a Watcher / CC (`user_id`); emits `watcher_added` notification once submitted. |
| `DELETE` | `/api/v1/requests/{requestId}/watchers/{userId}` | Applicant or Chain Approver/Manager | Remove a Watcher / CC (`watcher.removed` audited). |
| `GET` | `/api/v1/requests/{requestId}/comments` | Dept/Workflow/Watcher IDOR | List chronological discussion comments on submitted request. |
| `POST` | `/api/v1/requests/{requestId}/comments` | Participant IDOR (excludes `auditor`) | Post immutable discussion comment; emits `comment_added` notification. |

---

### Unit 6 (`U6`) — Delegation （代理承認） & Persistent Navbar Notification Bar

#### 6.1 Leave Delegation
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/delegations` | `delegations:manage_own` | List caller's outgoing (`principal_id == me`) and incoming (`delegate_id == me`) delegations. |
| `POST` | `/api/v1/delegations` | `delegations:manage_own` | Create delegation (`delegate_id`, `starts_at`, `ends_at`, `reason`). |
| `PUT` | `/api/v1/delegations/{delegationId}` | Principal Owner IDOR | Update delegation window or reason (`404` on cross-user ID). |
| `DELETE` | `/api/v1/delegations/{delegationId}` | Principal Owner IDOR | Revoke delegation early (`revoked_at = now()`). |

#### 6.2 Navbar Notification Bar (Every Update)
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/notifications` | Authenticated | List caller's notifications (`recipient_id == me`, filterable by `unread_only`) + `unread_count`. |
| `GET` | `/api/v1/notifications/unread-count` | Authenticated | Fast unread badge count for persistent top-navbar Notification Bar. |
| `PUT` | `/api/v1/notifications/{notificationId}/read` | Recipient Owner IDOR | Mark a single notification as read (`404` on cross-user ID). |
| `PUT` | `/api/v1/notifications/read-all` | Authenticated | Mark all unread notifications for the caller as read. |

---

### Unit 7 (`U7`) — Append-Only Audit Trail, Audit CSV Export & Actionable System Manager Dashboard

#### 7.1 Append-Only Audit Explorer & CSV Export *(Intentionally `GET`-Only — Immutable Table)*
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/admin/audit-events` | `audit:read` | Paginated audit trail filterable by `department_id`, `request`, `actor_id`, `event_type`, `from`, `to`. |
| `GET` | `/api/v1/admin/audit-events/{eventId}` | `audit:read` | Inspect full structured JSON metadata of a single audit event. |
| `GET` | `/api/v1/admin/audit-events/export.csv` | `audit:read` | Stream filtered audit rows as RFC 4180 CSV (UTF-8 BOM + CSV formula-injection sanitised; writes `audit.exported_csv`). |

#### 7.2 Actionable System Manager Operational Dashboard
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/admin/dashboard` | `admin:dashboard` | Operational command center payload: stalled/blocked steps triage, department & chain readiness health checks, departmental flow matrix, 2FA/security alerts, reminder job status, and live governance feed. |
| `POST` | `/api/v1/admin/delegations` | `delegations:manage_any` | Create emergency proxy delegation for an absent/blocked approver directly from Operational Dashboard. |
| `DELETE` | `/api/v1/admin/delegations/{delegationId}` | `delegations:manage_any` | Admin revoke any active/upcoming delegation. |
| `POST` | `/api/v1/admin/jobs/stale-reminders/run` | `jobs:trigger` | Trigger an immediate idempotent stale-step reminder sweep and return flagged step count. |

#### 7.3 Embedded Bilingual Design Docs Viewer (`docs/en` & `docs/jp` — Intentionally `GET`-Only)
| Method | Endpoint | Auth / RBAC | Purpose |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/admin/docs` | `admin:docs` (`admin`) | List navigation manifest of embedded `docs/jp` and `docs/en` design docs (`architecture`, `database`, `screens/user`, `screens/admin`). |
| `GET` | `/api/v1/admin/docs/{lang}/{category}/{slug}` | `admin:docs` (`admin`) | Return embedded Markdown + Mermaid source (`lang IN ('jp', 'en')`, path-validated against `embed.FS` traversal per `go-security`) for rendering inside `/admin/docs`. |
