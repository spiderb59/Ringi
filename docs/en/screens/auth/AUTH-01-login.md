---
screen_id: AUTH-01
routes:
  - /login
components:
  - web/src/views/LoginView.vue
  - web/src/components/layout/CenteredAuthShell.vue
  - web/src/stores/auth.ts
  - web/src/composables/useRetryCooldown.ts
  - web/src/router/navigation.ts
permissions: []
operations:
  - login
testids:
  - login-shell
  - login-error
  - login-submit
i18n_prefix: login
audit_events:
  - auth.challenge_issued
  - auth.login_failed
  - auth.login_throttled
---

# `AUTH-01` Sign In

## 1. Overview

End-user sign-in screen performing primary email/password authentication before redirecting to mandatory two-factor authentication (`AUTH-02`). It displays generic non-enumerating errors, enforces `429 Retry-After` cooldowns, and preserves safe deep links (`?redirect=...`).

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/login` |
| Auth Requirement | Anonymous only; pre-auth redirects to `/login/2fa`, authenticated redirects to `postLoginLocation` |
| Required Permissions | None |
| Entry From | Initial load, unauthenticated redirect from protected route (with `?redirect=...`), sign-out, "Back to login" from `AUTH-02`, expired session (`401`) |
| Exits To | On success: `AUTH-02` (`/login/2fa`, forwarding validated `redirect` query) |

## 3. Layout

Centered single-column card inside `CenteredAuthShell` (`SYS-02`) containing heading, description, alert region (`role="alert"`), and form fields (email, password, submit button).

- Default state: `docs/en/screens/user/images/login.png`

![AUTH-01 Sign In (default state)](../user/images/login.png)

- Validation-error state: `docs/en/screens/user/images/login-error.png`

![AUTH-01 Sign In (validation-error state)](../user/images/login-error.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Email | `input[type=email]` | both | Yes | empty | `#login-email`, `autocomplete="username"`, trimmed; empty triggers `login.validationRequired` | (`#login-email`) | `login.emailLabel` / `login.emailPlaceholder` |
| Password | `input[type=password]` | both | Yes | empty | `#login-password`, `autocomplete="current-password"`, `maxlength="256"`, cleared from memory after success | (`#login-password`) | `login.passwordLabel` |
| Sign-In Button | `button[type=submit]` | both | — | Enabled | Disabled while `submitting`, `rateLimited`, or cooling down | `login-submit` | `login.submitButton` / `login.submittingButton` |
| Error Region | `div[role=alert]` | both | — | Hidden | `aria-live="assertive"`, `tabindex="-1"`, receives focus on error | `login-error` | `login.validationRequired`, etc. |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Submit primary login | Form submit / `login-submit` click | both | Non-empty email and password | `auth.startLogin(trimmedEmail, password)` (`POST /api/v1/auth/login`) | Clear password, redirect to `/login/2fa` with validated `redirect` | `429` starts cooldown message, `401`/`422` shows generic invalid-credentials message, others show generic error; focus moves to `login-error` |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `login` | `POST /api/v1/auth/login` | `LoginRequest` (`email`, `password`) | `200 OK` `LoginChallengeResponse` (issues `pre_auth` cookie) | `401` (invalid credentials), `422` (validation), `429` (rate limit / throttle with `Retry-After`) |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Default | Empty form (initial focus on email input) | Enabled |
| Submitting | Button text switches to `login.submittingButton` | Disabled |
| Validation Error | Displays `login.validationRequired` and moves focus | Resubmittable |
| Auth Failure (`401` / `422`) | Displays generic `login.invalidCredentials` | Resubmittable |
| Rate Limited (`429`) | Countdown message when `Retry-After` present, else `login.rateLimited` | Disabled during cooldown |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Heading | `login.heading` | Always |
| Description | `login.description` | Always |
| Error | `login.validationRequired` | Email or password is empty |
| Error | `login.invalidCredentials` | API `401` or `422` |
| Error | `login.rateLimitedSeconds` | API `429` (with `Retry-After` header) |
| Error | `login.rateLimited` | API `429` (no header / fallback after cooldown) |
| Error | `login.genericError` | Other errors (network, timeout, etc.) |

## 9. Permissions & Security

- **RBAC**: Public route; no permissions required. Router guard redirects authenticated users away.
- **CSRF**: Pre-auth endpoint does not require CSRF header (also opted out of central `401` redirect hook).
- **Non-enumeration**: Unknown email, wrong password, and inactive account all display the identical `login.invalidCredentials` message.
- **Open-redirect protection**: `sanitizeRedirect(route.query.redirect)` rejects external URLs, `//`, `\`, control chars, `/login`, and `/login/2fa`.
- **Memory hygiene**: Clears `password.value = ''` immediately on success; no credentials stored in `localStorage`/`sessionStorage`.
- **Related audit events**: `auth.challenge_issued`, `auth.login_failed`, `auth.login_throttled` (emitted once when lock begins).

## 10. i18n & Accessibility

- All copy lives symmetrically under `login.*` in `web/src/i18n/{ja,en}.json`.
- Initial focus placed on `#login-email` (`useInitialFocus`).
- Error container uses `role="alert"`, `aria-live="assertive"`, `tabindex="-1"`, and receives focus when an error occurs.
- Inputs declare `autocomplete="username"` and `autocomplete="current-password"`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go unit | `internal/httpapi/auth_login_test.go` | Cookie flags, error shape, validation |
| Go endpoint | `internal/endpoint/auth_throttle_postgres_test.go` | Account lockout and single `auth.login_throttled` audit row |
| Vitest | `web/src/__tests__/auth-flow.spec.ts` | Validation, success/failure navigation |
| Vitest | `web/src/__tests__/retry-after.spec.ts` | `429 Retry-After` countdown and disabled submit |
| Vitest | `web/src/__tests__/navigation-flow.spec.ts` | Deep-link round-trip and open-redirect rejection |
| Playwright E2E | `web/e2e/auth.spec.ts` | Browser primary login to 2FA transition |

## 12. Limitations & History

### Limitations

- Password visibility toggle is not yet implemented (candidate UX enhancement).
- `#login-email` and `#login-password` are targeted by element ID rather than `data-testid`.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D1` | Initial doc (exemplar and automated checker) |
