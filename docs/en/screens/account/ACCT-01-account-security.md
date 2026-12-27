---
screen_id: ACCT-01
routes:
  - /account/security
components:
  - web/src/views/AccountSecurityView.vue
  - web/src/composables/useAccountSecurity.ts
  - web/src/composables/useWebAuthn.ts
  - web/src/composables/useRetryCooldown.ts
permissions: []
operations:
  - listMyPasskeys
  - beginPasskeyRegistration
  - finishPasskeyRegistration
  - updateMyPasskeyLabel
  - deleteMyPasskey
  - updateMyPassword
testids:
  - account-security-view
  - passkey-error
  - passkey-notice
  - new-passkey-label
  - register-passkey-button
  - passkey-unsupported
  - retry-passkeys
  - passkeys-empty
  - passkey-list
  - rename-passkey-button
  - rename-passkey-input
  - save-rename-button
  - delete-passkey-button
  - confirm-delete-passkey
  - password-error
  - password-notice
  - update-password-button
i18n_prefix: security
audit_events:
  - security.passkey_registered
  - security.passkey_updated
  - security.passkey_deleted
  - auth.password_changed
  - auth.password_change_failed
---

# `ACCT-01` Account & Security

## 1. Overview

Self-service screen for authenticated users to view their profile, register/rename/delete WebAuthn passkeys, and change their password.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/account/security` |
| Auth Requirement | Authenticated |
| Required Permissions | None (self-service only) |
| Entry From | Sidebar `nav-account-security`, default landing for non-admin users |
| Exits To | Same view (updated state and notices) |

## 3. Layout

Rendered inside `AuthenticatedShell` (`SYS-01`) with profile summary, passkey management section, and password change form stacked vertically.

![ACCT-01 Account & Security](../user/images/account-security.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| New passkey label | `input` | both | Yes | empty | 1–100 chars | `new-passkey-label` | `security.labelPlaceholder` |
| Register passkey button | `button` | both | — | Enabled | Requires WebAuthn support | `register-passkey-button` | `security.registerButton` |
| Passkey list | `ul` | both | — | Loaded items | Rename and confirmed delete | `passkey-list` | `security.passkeysHeading` |
| Update password button | `button` | both | — | Enabled | >=12 chars, confirm match, `429` cooldown | `update-password-button` | `security.updatePasswordButton` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Register passkey | `register-passkey-button` | both | Label 1–100 chars | `beginPasskeyRegistration` → `finishPasskeyRegistration` | Prepends row and shows notice | Shows `passkey-error` |
| Rename passkey | `save-rename-button` | both | Label 1–100 chars | `updateMyPasskeyLabel` | Updates row and shows notice | Shows `passkey-error` |
| Delete passkey | `confirm-delete-passkey` | both | After confirm | `deleteMyPasskey` | Removes row and shows notice | Shows `passkey-error` |
| Change password | `update-password-button` | both | Current password, >=12 chars, match | `updateMyPassword` | Clears inputs and shows notice | Shows `password-error` (`429` supported) |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listMyPasskeys` | `GET /api/v1/auth/me/passkeys` | none | `200 OK` | `401`, `429` |
| `beginPasskeyRegistration` | `POST /api/v1/auth/me/passkeys/begin` | none | `200 OK` | `401`, `429` |
| `finishPasskeyRegistration` | `POST /api/v1/auth/me/passkeys/finish` | `PasskeyRegistrationFinishRequest` | `201 Created` | `401`, `409`, `422`, `429` |
| `updateMyPasskeyLabel` | `PUT /api/v1/auth/me/passkeys/{passkeyId}` | `UpdatePasskeyLabelRequest` | `200 OK` | `401`, `404`, `422`, `429` |
| `deleteMyPasskey` | `DELETE /api/v1/auth/me/passkeys/{passkeyId}` | none | `204 No Content` | `401`, `404`, `429` |
| `updateMyPassword` | `PUT /api/v1/auth/me/password` | `UpdatePasswordRequest` | `204 No Content` | `401`, `422`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Loading | Loading state | Disabled |
| Empty | `passkeys-empty` | Register enabled |
| WebAuthn unsupported | `passkey-unsupported` | Register disabled |
| Load error | `retry-passkeys` | Retry enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Notice | `security.passkeyRegisteredNotice` | Passkey registered |
| Notice | `security.passwordUpdatedNotice` | Password updated |
| Error | `security.passwordMismatch` | Confirmation mismatch |

## 9. Permissions & Security

- Cross-user passkey operations return `404 Not Found` (IDOR non-enumeration).
- Mutating endpoints require CSRF header; `401` handled centrally (`B4`).
- Related audit events: `security.passkey_registered`, `security.passkey_updated`, `security.passkey_deleted`, `auth.password_changed`, `auth.password_change_failed`.

## 10. i18n & Accessibility

- `security.*` maintained symmetrically in `ja.json` / `en.json`.
- Error and notice regions announce via `role="alert"` / `aria-live`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go endpoint | `internal/endpoint/auth_passkey_postgres_test.go` | Passkey CRUD and IDOR denial |
| Vitest | `web/src/__tests__/auth-flow.spec.ts` | Passkey UI and password change |
| Playwright E2E | `web/e2e/auth.spec.ts` | Virtual authenticator enroll + login |

## 12. Limitations & History

### Limitations

- None.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D2` | Initial doc |
