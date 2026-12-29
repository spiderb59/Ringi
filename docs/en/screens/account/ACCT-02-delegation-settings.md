---
screen_id: ACCT-02
routes:
  - /account/delegations
components:
  - web/src/views/DelegationSettingsView.vue
  - web/src/composables/useDelegations.ts
permissions: []
operations:
  - listDelegations
  - createDelegation
  - revokeDelegation
  - listUserDirectory
testids:
  - delegation-settings-view
  - delegation-form
  - nav-delegations
i18n_prefix: delegations
audit_events:
  - delegation.created
  - delegation.revoked
---

# `ACCT-02` Delegation Settings

## 1. Overview

Self-service screen allowing an authenticated user to delegate proxy approval authority to another active user over a half-open window (`[starts_at, ends_at)`, inclusive start, exclusive end), view visible delegations, and revoke active delegations immediately.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/account/delegations` |
| Auth Requirement | Authenticated |
| Required Permissions | None (scoped to principal/delegate visibility) |
| Entry From | Sidebar `nav-delegations` |
| Exits To | Same view (reloaded list and toast notifications) |

## 3. Layout

Rendered inside `AuthenticatedShell` (`SYS-01`) with a page header, a two-column creation form (`delegation-form`), and a card listing existing delegations vertically.

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Delegate user | `select` | both | Yes | Empty | Active user directory (`422` on self-delegation) | — | `delegations.delegateLabel` |
| Start date/time | `input[type=datetime-local]` | both | Yes | Empty | Converted to ISO 8601 (`starts_at < ends_at`) | — | `delegations.startsAtLabel` |
| End date/time | `input[type=datetime-local]` | both | Yes | Empty | `ends_at <= starts_at` rejected with `422` | — | `delegations.endsAtLabel` |
| Reason | `input[type=text]` | both | — | Empty | Max 500 chars (trimmed) | — | `delegations.reasonLabel` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Create delegation | Submit `delegation-form` | both | Delegate, start, and end filled | `createDelegation` | Resets form, reloads list, shows toast | Shows localized error toast |
| Revoke delegation | Row revoke button | both | `revoked_at == null` | `revokeDelegation` | Reloads list and marks row revoked | Shows localized error toast |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listDelegations` | `GET /api/v1/delegations` | `limit`, `offset` | `200 OK` (`DelegationListResponse`) | `401`, `422`, `429` |
| `listUserDirectory` | `GET /api/v1/users/directory` | `limit`, `offset` | `200 OK` (`UserDirectoryListResponse`) | `401`, `422`, `429` |
| `createDelegation` | `POST /api/v1/delegations` | `CreateDelegationRequest` | `201 Created` (`DelegationItem`) | `401`, `403`, `422`, `429` |
| `revokeDelegation` | `DELETE /api/v1/delegations/{delegationId}` | none | `204 No Content` | `401`, `403`, `404`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Loading | `workflow.loading` (`aria-busy="true"`) | Form interactive |
| Empty | `delegations.empty` | Create enabled |
| Load error | `role="alert"` error panel + retry button | Retry enabled |
| Populated | Monospace window, reason, and revoke button or revoked label | Revoke enabled for active rows |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Toast (success) | `delegations.toastCreated` | Delegation created |
| Toast (success) | `delegations.toastRevoked` | Delegation revoked |

## 9. Permissions & Security

- Self-delegation (`principal_id == delegate_id`) and `ends_at <= starts_at` are rejected server-side with `422`.
- Proxy self-approval when the delegate is the request applicant is forbidden (`403`, `Q2=B`); untouched requests immediately return `404` once a delegation expires or is revoked.
- Related audit events: `delegation.created`, `delegation.revoked`.

## 10. i18n & Accessibility

- `delegations.*` keys are maintained symmetrically across `ja.json` and `en.json`; user display names resolve via `useLocalized().pick`.
- Error banners carry `role="alert"` and the list container binds `:aria-busy`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go domain / endpoint | `internal/notify/delegation_test.go`, `internal/endpoint/notify_postgres_test.go` | `[starts_at, ends_at)` boundaries, proxy self-approval ban, post-expiry IDOR `404` |
| Playwright E2E | `web/e2e/delegation-notifications.spec.ts`, `web/e2e/persona-matrix.spec.ts` | Delegation creation, proxy decision, and `acted_on_behalf_of` attribution |

## 12. Limitations & History

### Limitations

- Window adjustments in the UI follow revoke-and-recreate (while `PUT /api/v1/delegations/{delegationId}` is also available in the REST contract).

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-29 | `U10-C1` | Initial doc synchronized with Unit 6 implementation |
