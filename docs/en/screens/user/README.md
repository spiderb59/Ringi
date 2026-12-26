# User Screens — Engineering Specification

> **Status**: Shipped (`U2` + `U2.1`) · **Stack**: Vue 3 (`<script setup lang="ts">`), Pinia, Vue Router, `vue-i18n` (`ja` default, `en` secondary), 3-layer CSS design tokens.

## 1. Shell & Route Architecture

| Route | Name | Shell | Auth Phase | Purpose |
|---|---|---|---|---|
| `/login` | `login` | `CenteredAuthShell` (no sidebar) | `anonymous` | Stage 1 email + password verification. |
| `/login/2fa` | `two-factor` | `CenteredAuthShell` (no sidebar) | `preauth` | Stage 2 mandatory 2FA (Email OTP or WebAuthn Passkey). |
| `/account/security` | `account-security` | `AuthenticatedShell` (left sidebar) | `authenticated` | Profile summary, passkey CRUD, password change. |
| `/:pathMatch(.*)*` | `not-found` | `AuthenticatedShell` / redirect | `authenticated` | Proper 404 page for unknown authenticated paths. |

### Route-Guard State Machine

```mermaid
stateDiagram-v2
    [*] --> Anonymous
    Anonymous --> PreAuth: POST /api/v1/auth/login (200)
    PreAuth --> Authenticated: POST /api/v1/auth/2fa/email/verify OR /passkey/finish (200)
    PreAuth --> Anonymous: Sign in with different account / expired challenge
    Authenticated --> Anonymous: POST /api/v1/auth/logout (204) OR 401
```

## 2. Screen Specifications

### 2.1 Sign In (`/login`)

- **Component**: `web/src/views/LoginView.vue` inside `CenteredAuthShell.vue`.
- **API**: `POST /api/v1/auth/login` → sets short-lived `ringi_2fa_pending` `HttpOnly` cookie and transitions Pinia auth store to `preauth`.
- **Security & UX**:
  - Generic error message on `401` (prevents account enumeration).
  - Never renders any authenticated content prior to completing 2FA.
  - Full-width vermillion `QA ENVIRONMENT` banner renders above the shell when `GET /api/v1/meta` reports `environment === "qa"`.
- **Key `data-testid`s**: `login-shell`, `login-email`, `login-password`, `login-submit`, `locale-toggle`, `qa-banner`.

![Sign In Screen](images/login.png)

### 2.2 Mandatory Two-Factor Verification (`/login/2fa`)

- **Component**: `web/src/views/TwoFactorView.vue` inside `CenteredAuthShell.vue`.
- **Modes** (user can switch freely):
  - **Email OTP**: `POST /api/v1/auth/2fa/email/verify` (6-digit numeric code, 5-minute TTL, 5-attempt lockout) and `POST /api/v1/auth/2fa/email/resend` (60-second cooldown).
  - **Passkey (WebAuthn)**: `POST /api/v1/auth/2fa/passkey/begin` → native `navigator.credentials.get` → `POST /api/v1/auth/2fa/passkey/finish`.
- **On success**: Server issues `ringi_session` `HttpOnly` cookie; SPA calls `GET /api/v1/auth/me` to hydrate user profile, permissions, and in-memory `X-CSRF-Token`.
- **Key `data-testid`s**: `two-factor-view`, `mode-email`, `mode-passkey`, `otp-input`, `verify-otp-submit`, `resend-otp-button`, `two-factor-error`, `use-passkey-button`.

![Two-Factor Email OTP Screen](images/two-factor-email.png)

### 2.3 Account & Security (`/account/security`)

- **Component**: `web/src/views/AccountSecurityView.vue` + `useAccountSecurity.ts` inside `AuthenticatedShell.vue`.
- **Shell features**: Left sidebar (`Account` section + permission-gated `Administration` section; non-admins see zero admin links), footer email / language toggle / sign-out / compact status line, skip-to-content link, mobile drawer collapse below `56.25em` (`nav-toggle`).
- **Capabilities**:
  - **Profile summary**: Email, localized display name, department, hierarchy tier, current session 2FA method, assigned roles.
  - **Passkey management**: List (`GET /api/v1/auth/me/passkeys`), register (`POST .../begin` + `.../finish` via WebAuthn), rename (`PUT .../{id}`), delete (`DELETE .../{id}` with two-step confirm).
  - **Change password**: `PUT /api/v1/auth/me/password` (12+ chars; revokes all other active sessions while keeping the current session signed in).
- **Key `data-testid`s**: `account-security-view`, `app-sidebar`, `nav-account-security`, `new-passkey-label`, `register-passkey-button`, `passkey-list`, `passkey-notice`, `signout-button`.

![Account & Security Screen](images/account-security.png)

## 3. Accessibility & Security Invariants

- CSRF token and auth state live strictly in Pinia memory (never `localStorage` or `sessionStorage`).
- All labels bound to inputs; `autocomplete` set explicitly; errors announced in `aria-live` regions.
- All colors, spacing, and typography bind to CSS design tokens (`npm run lint:tokens`: `0` violations).
- Identical `ja`/`en` translation keys enforced by `tokens-i18n.spec.ts`.
