# User Screen Designs — Ringi

## 1. Root Shell & Backend-Truth QA Banner

- **QA Environment Banner (`ADR-016`)**:
  - Driven exclusively by `GET /api/v1/meta` (`environment === "qa"`), never by a frontend build flag.
  - Renders a full-width top vermillion landmark bar (`data-testid="qa-banner"`) with warning glyph and `"QA ENVIRONMENT"` label (never colour alone), and appends `" (QA)"` to `document.title`.
  - Absent when connected to `development` or `production`.
- **Navigation & Locale**:
  - `JA` / `EN` locale switcher (`data-testid="locale-toggle"`) persists preference via `PUT /api/v1/auth/me/preferences` when authenticated.
  - Primary nav shows `Account & Security` to all authenticated users and shows `Departments`, `Users`, and `Roles & RBAC` only when the user holds the matching permission.

## 2. Two-Stage Sign-In (`/login`)

- Collects corporate email (`#login-email`) and password (`#login-password`) and submits `POST /api/v1/auth/login`.
- On success (`200`), transitions the in-memory Pinia auth store to `preauth` (`ringi_2fa_pending` `httpOnly` cookie) and routes strictly to `/login/2fa`. No authenticated content renders before 2FA completes.
- Invalid credentials display a non-enumerating error inside `data-testid="login-error"`.

![Sign-In Screen](images/login.png)

## 3. Mandatory Two-Factor Verification (`/login/2fa`)

- **Email OTP Tab (`data-testid="mode-email-otp"`)**:
  - Accepts a 6-digit numeric code (`data-testid="otp-input"`, `inputmode="numeric"`, `autocomplete="one-time-code"`) and submits `POST /api/v1/auth/2fa/email/verify`.
  - Includes resend button (`data-testid="resend-otp-button"`, `POST /api/v1/auth/2fa/email/resend`) respecting the 60-second cooldown (`429`).
  - Rejected codes surface `data-testid="two-factor-error"` without exposing account details; a valid retry succeeds.
- **Passkey Tab (`data-testid="mode-passkey"`)**:
  - Uses the browser WebAuthn API (`navigator.credentials.get`) via `POST /api/v1/auth/2fa/passkey/begin` and `POST /api/v1/auth/2fa/passkey/finish`.
  - Users can switch freely between Email OTP and Passkey or return to `/login` (`data-testid="back-to-login"`).

![Two-Factor Verification (Email OTP)](images/two-factor-email.png)

## 4. Account & Security (`/account/security`)

- Displays the authenticated profile (`department`, `tier`, `auth_method`, assigned roles) from `GET /api/v1/auth/me` (CSRF token held strictly in memory — never `localStorage` or `sessionStorage`).
- **Self-Service Passkeys**:
  - List enrolled passkeys (`GET /api/v1/auth/me/passkeys`), register a new passkey (`POST .../begin` + `.../finish`), rename (`PUT .../{passkeyId}`), and delete with confirmation (`DELETE .../{passkeyId}`).
- **Password Change**:
  - Submits `PUT /api/v1/auth/me/password`, immediately revoking every other active session while keeping the current session signed in.

![Account & Security Screen](images/account-security.png)

## 5. Unauthorized & Redirect Behaviour

- Anonymous visits to protected routes (including `/admin/*`) redirect to `/login` (`login-shell`).
- Authenticated users in `preauth` state are confined to `/login/2fa`.
- Authenticated users without required admin permissions are redirected away from `/admin/*` to `/account/security`.
