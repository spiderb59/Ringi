---
screen_id: AUTH-02
routes:
  - /login/2fa
components:
  - web/src/views/TwoFactorView.vue
  - web/src/components/layout/CenteredAuthShell.vue
  - web/src/stores/auth.ts
  - web/src/composables/useWebAuthn.ts
  - web/src/composables/useRetryCooldown.ts
permissions: []
operations:
  - verifyEmailOTP
  - resendEmailOTP
  - beginPasskeyLogin
  - finishPasskeyLogin
  - getMe
testids:
  - two-factor-view
  - mode-email-otp
  - mode-passkey
  - two-factor-error
  - two-factor-notice
  - otp-input
  - verify-otp-submit
  - resend-otp-button
  - passkey-login-panel
  - passkey-verify-button
  - back-to-login
i18n_prefix: twoFactor
audit_events:
  - auth.login_succeeded
  - auth.2fa_failed
  - auth.otp_resent
---

# `AUTH-02` Two-Factor Auth (OTP / Passkey)

## 1. Overview

Mandatory second-factor verification screen for users in `preauth` state after `AUTH-01`, supporting Email OTP and WebAuthn passkeys.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/login/2fa` |
| Auth Requirement | Pre-auth (`preauth`) only; anonymous redirects to `/login`, authenticated to `postLoginLocation` |
| Required Permissions | None |
| Entry From | Successful primary login on `AUTH-01` |
| Exits To | On success: `postLoginLocation`; Back: `AUTH-01` |

## 3. Layout

Rendered inside `CenteredAuthShell` (`SYS-02`) with method switch tabs (Email OTP / Passkey), error/notice regions, verification form, resend button, and back-to-login control.

![AUTH-02 Two-Factor Auth (Email OTP)](../user/images/two-factor-email.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Email OTP tab | `button` | both | — | Selectable | Shows OTP panel | `mode-email-otp` | `twoFactor.emailOtpTab` |
| Passkey tab | `button` | both | — | Enabled when enrolled | Shows passkey panel | `mode-passkey` | `twoFactor.passkeyTab` |
| OTP code | `input` | both | Yes | empty | 6 digits, `autocomplete="one-time-code"` | `otp-input` | `twoFactor.otpLabel` |
| Verify OTP button | `button[type=submit]` | both | — | Enabled | Disabled while submitting or cooling down | `verify-otp-submit` | `twoFactor.verifyButton` |
| Resend OTP button | `button` | both | — | Enabled | Disabled during resend cooldown | `resend-otp-button` | `twoFactor.resendButton` |
| Passkey verify button | `button` | both | — | Enabled | Triggers `navigator.credentials.get` | `passkey-verify-button` | `twoFactor.passkeyButton` |
| Back to login | `button` | both | — | Enabled | Clears `preauth` and returns to `/login` | `back-to-login` | `twoFactor.backToLogin` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Verify OTP | `verify-otp-submit` | both | 6 digits | `verifyEmailOTP` → `getMe` | Establishes session and navigates to `postLoginLocation` | Shows `two-factor-error` (`429` cooldown supported) |
| Resend OTP | `resend-otp-button` | both | Outside cooldown | `resendEmailOTP` | Shows `two-factor-notice` | Shows `two-factor-error` |
| Verify Passkey | `passkey-verify-button` | both | WebAuthn supported | `beginPasskeyLogin` → `finishPasskeyLogin` → `getMe` | Establishes session and navigates to `postLoginLocation` | Shows `two-factor-error` |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `verifyEmailOTP` | `POST /api/v1/auth/2fa/email/verify` | `VerifyEmailOTPRequest` | `200 OK` | `401`, `422`, `429` |
| `resendEmailOTP` | `POST /api/v1/auth/2fa/email/resend` | none | `200 OK` | `401`, `429` |
| `beginPasskeyLogin` | `POST /api/v1/auth/2fa/passkey/begin` | none | `200 OK` | `401`, `409`, `429` |
| `finishPasskeyLogin` | `POST /api/v1/auth/2fa/passkey/finish` | `WebAuthnAssertionRequest` | `200 OK` | `401`, `422`, `429` |
| `getMe` | `GET /api/v1/auth/me` | none | `200 OK` | `401` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| OTP entry | 6-digit input and resend button | Enabled |
| Passkey panel | `passkey-login-panel` | Verify enabled |
| Error | `two-factor-error` | Retriable |
| Rate Limited (`429`) | Countdown message | Disabled during cooldown |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Error | `errors.unknown` | Unexpected error |
| Notice | `twoFactor.resentNotice` | OTP resent |

## 9. Permissions & Security

- `preauth` cookie is rejected on every authenticated API (`HashSessionToken` prefix validation).
- OTP digests stored as SHA-256 with 5-attempt cap and resend cooldown.
- Related audit events: `auth.login_succeeded`, `auth.2fa_failed`, `auth.otp_resent`.

## 10. i18n & Accessibility

- `twoFactor.*` maintained symmetrically in `ja.json` / `en.json`.
- Error and notice regions use `role="alert"` / `aria-live`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go endpoint | `internal/endpoint/otp_lockout_postgres_test.go` | OTP attempt cap, resend cooldown, audit |
| Vitest | `web/src/__tests__/auth-flow.spec.ts` | OTP / passkey switch, success/failure |
| Playwright E2E | `web/e2e/auth.spec.ts` | End-to-end 2FA completion |

## 12. Limitations & History

### Limitations

- Reloading `/login/2fa` resets in-memory `preauth` state and returns to `/login`.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D2` | Initial doc |
