# API Architecture & List Standard — Ringi

## 1. Contract-First Governance

- The single source of truth is `api/openapi.yaml` (OpenAPI 3.1.0), served live by every running backend binary at `GET /api/openapi.yaml`.
- TypeScript types are generated into `web/src/api/schema.d.ts` via `make gen-api` and verified for zero drift in CI.
- Dev Swagger UI runs at `http://localhost:8081` and serves both Dev (`:8080`) and QA (`:8090`).

## 2. Authentication, CSRF & Request Correlation

| Mechanism | Name | Behaviour |
|---|---|---|
| Session cookie | `ringi_session` | `HttpOnly`, `SameSite=Lax`, `Path=/`, `Secure` outside local dev/QA. |
| Pre-auth 2FA cookie | `ringi_2fa_pending` | Short-lived challenge cookie issued after password verification. |
| CSRF synchronizer | `X-CSRF-Token` | Required on all mutating authenticated requests; delivered in-memory via `GET /api/v1/auth/me` (never stored in `localStorage`/`sessionStorage`). |
| Request correlation | `X-Request-Id` | Canonical lowercase UUID v4 (`internal/reqid`), generated before `Recover()`, echoed on every response, logged by `slog`, and stored in `audit_events.request_id`. |

## 3. Mandatory Server-Side List Standard

Every growing list endpoint (Users, Departments, Roles, and all future units such as Requests, Delegations, Audit Events, and Jobs) implements **server-side pagination, search, and whitelisted sorting** from day one (`internal/org/list_query.go` + SQL `COUNT(*)` + `LIMIT`/`OFFSET`):

### Query Parameters

| Parameter | Type | Default | Constraints |
|---|---|---|---|
| `limit` | integer | `20` | `1..100` (out-of-range or non-integer → `422 Unprocessable Entity`) |
| `offset` | integer | `0` | `>= 0` (negative or non-integer → `422 Unprocessable Entity`) |
| `search` | string | `""` | Trimmed, max `100` Unicode runes; SQL `ILIKE ... ESCAPE '\'` escaping `%`, `_`, `\` |
| `sort` | string | endpoint default | Strict whitelist per resource; prefix `-` for descending (unknown → `422 Unprocessable Entity`) |

### Response Envelope

Each paginated endpoint preserves its resource array key alongside required pagination metadata:

```json
{
  "users": [],
  "total": 25,
  "limit": 20,
  "offset": 0
}
```

| Endpoint | Array Key | Whitelisted `sort` / Filters | Tiebreaker |
|---|---|---|---|
| `GET /api/v1/admin/users` | `users` | `email`, `-email`, `name`, `-name` (default `email`) | `id ASC` |
| `GET /api/v1/admin/departments` | `departments` | `code`, `-code`, `name`, `-name` (default `code`) | `id ASC` |
| `GET /api/v1/admin/rbac/roles` | `roles` | `code`, `-code`, `name`, `-name` (default `is_system DESC, code ASC`) | `id ASC` |
| `GET /api/v1/request-types` | `request_types` | `code`, `-code`, `name`, `-name` (default `code`) | `id ASC` |
| `GET /api/v1/admin/request-types` | `request_types` | `code`, `-code`, `name`, `-name` (default `code`) | `id ASC` |
| `GET /api/v1/dashboard/pending` | `requests` | `activated_at ASC` (oldest waiting first) | `id ASC` |
| `GET /api/v1/requests` | `requests` | `status`, `request_type_id` filters (`created_at DESC`) | `id DESC` |
| `GET /api/v1/requests/watched` | `requests` | `status`, `request_type_id` filters (`created_at DESC`) | `id DESC` |
| `GET /api/v1/requests/department` | `requests` | `status`, `request_type_id` filters (`created_at DESC`) | `id DESC` |
| `GET /api/v1/delegations` | `delegations` | `created_at DESC` | `id DESC` |
| `GET /api/v1/notifications` | `notifications` | `unread_only` filter (`created_at DESC`) | `id DESC` |
| `GET /api/v1/admin/audit-events` | `events` | `event_type`, `entity_type`, `actor_id`, `department_id` (`occurred_at DESC`) | `id DESC` |

### Fixed-Catalog Exemptions

Only bounded, code-defined catalogs are exempt from pagination (explicitly documented in `api/openapi.yaml`):

- `GET /api/v1/tier-labels` (3 fixed hierarchy tiers: `employee`, `manager`, `department_head`).
- `GET /api/v1/admin/rbac/permissions` (16 closed permission codes).

## 4. Audit Integrity Policy

- All store audit writes (including `testdata_store.go`) go through `insertAuditEntry`, propagating `request_id` from `context.Context` into `audit_events.request_id` and returning errors to the caller transaction.
- Authentication ceremony/failure audit writes (`internal/auth/service_helpers.go`) stay **fail-open** only so a transient audit-ledger write outage cannot lock users out or turn invalid-credential responses into `500` errors. They never fail silently: every error emits a structured `slog` error record and increments `auth.Service.AuditFailureCount()`.

## 5. Per-Account Authentication Throttling & Password Change CAS

- `auth_throttles(scope, key_hash, failures, window_start, locked_until)` persists cross-instance throttling in PostgreSQL as the multi-instance backstop for the in-process HTTP rate limiter.
- Scopes: `login_email` (SHA-256 of lowercased trimmed email; unknown emails behave identically) and `password_change_user` (SHA-256 of user ID). Default policy: 10 failures within a 15-minute window trigger a 15-minute lockout (`AUTH_THROTTLE_MAX_FAILURES`, `AUTH_THROTTLE_WINDOW`, `AUTH_THROTTLE_LOCK_DURATION`).
- Locks are checked **before** password verification and return the same `429` `rate_limited` response shape. Failures count wrong passwords and inactive accounts; successes reset the row; lockouts emit `auth.login_throttled` with **no email or secrets**.
- **Lock-DoS trade-off**: an attacker who knows a user's email can trigger a temporary 15-minute lockout; abuse is bounded by the per-IP `auth` rate limiter (`A2`) and automatic expiry.
- Password changes use compare-and-swap (`UPDATE users SET password_hash = $2 ... WHERE id = $1 AND password_hash = $3`). Concurrent changes return `409 Conflict` without revoking sessions.

## 6. Complete OpenAPI 3.1 Surface (89 Operations) & Rate-Limit Tiers

- **All 89 operations** (3 probe/spec endpoints + 86 `/api/v1` endpoints) are enforced for 100% parity between Echo routes and `api/openapi.yaml` by `TestRateLimiter_RouteCoverage`, `TestOpenAPI_RateLimit429Coverage`, and `TestOpenAPIEndpointChecklistAndQAWorkflow`.
- **Three-tier token-bucket rate limiting** (exempting only `/healthz` and `/readyz`):
  - `auth` (default 10 req/min, burst 20, keyed by client IP / IPv6 `/64`): login, Email OTP verify/resend, Passkey begin/finish, and password updates.
  - `mutation` (60 req/min, burst 30, keyed by authenticated user ID): all workflow, account, and admin mutating endpoints (`POST`/`PUT`/`DELETE`).
  - `read` (300 req/min, burst 100, keyed by user ID or client IP): `/api/v1/meta` and all authenticated `GET` endpoints.
