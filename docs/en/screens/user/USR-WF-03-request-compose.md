---
screen_id: USR-WF-03
routes:
  - /requests/new
  - /requests/:id/edit
components:
  - web/src/views/RequestComposeView.vue
  - web/src/composables/useWorkflow.ts
permissions:
  - requests:create
operations:
  - listRequestTypes
  - previewRequestTypeChain
  - createRequestDraft
  - updateRequestDraft
  - submitRequest
  - resubmitRequest
testids:
  - request-compose-view
  - compose-type-select
  - compose-title-input
  - compose-amount-input
  - compose-details-input
  - compose-save-draft-btn
  - compose-submit-btn
  - chain-preview-panel
i18n_prefix: workflow
audit_events:
  - request.draft_created
  - request.draft_updated
  - request.submitted
  - request.resubmitted
---

# `USR-WF-03` Request Compose & Resubmit

## 1. Overview

Structured form for creating drafts, editing drafts, and revising/resubmitting returned requests, paired with a live amount-threshold approval chain preview panel.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Routes | `/requests/new`, `/requests/:id/edit` |
| Auth Requirement | Authenticated |
| Required Permissions | `requests:create` |
| Entry From | Sidebar `nav-requests-new`, `USR-WF-04` edit/resubmit button |
| Exits To | `USR-WF-04` (`/requests/:id`) |

## 3. Layout

Two-column layout on desktop: form panel left, live `chain-preview-panel` right.

![USR-WF-03 Request Compose & Resubmit](./images/request-compose.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Request type | `select` | new | Yes | First active | Locked on edit | `compose-type-select` | `workflow.fieldType` |
| Title | `text` | both | Yes | empty | Trimmed | `compose-title-input` | `workflow.colTitle` |
| Amount (JPY) | `number` | both | Policy-driven | empty | Non-negative integer | `compose-amount-input` | `workflow.colAmount` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Save draft | `compose-save-draft-btn` | new/edit | Valid input | `createRequestDraft`/`updateRequestDraft` | Redirects to detail | Error toast |
| Submit / Resubmit | `compose-submit-btn` | both | Valid input | Calls `submitRequest` or `resubmitRequest` | Toast + redirects to detail | Error toast |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `previewRequestTypeChain` | `POST /api/v1/request-types/{typeId}/preview-chain` | `{ amount_yen }` | `200 OK` | `401`, `422`, `429` |
| `createRequestDraft` | `POST /api/v1/requests` | draft payload | `201 Created` | `401`, `422`, `429` |
| `updateRequestDraft` | `PUT /api/v1/requests/{requestId}` | draft payload | `200 OK` | `401`, `404`, `409`, `422`, `429` |
| `submitRequest` | `POST /api/v1/requests/{requestId}/submit` | none | `200 OK` | `401`, `404`, `409`, `422`, `429` |
| `resubmitRequest` | `POST /api/v1/requests/{requestId}/resubmit` | revised payload | `200 OK` | `401`, `404`, `409`, `422`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Resubmit mode | Type locked, Save Draft hidden | Submit triggers `Q1=B` resubmit |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Success toast | `workflow.toastSubmitted` | Submitted |
| Success toast | `workflow.toastResubmitted` | Resubmitted |

## 9. Permissions & Security

- Requires `requests:create`; server rejects self-approval (`Q2=B`) on submit/preview.

## 10. i18n & Accessibility

- Dynamic field labels render in active locale (`ja`/`en`).

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Playwright E2E | `web/e2e/lifecycle-decisions.spec.ts` | Compose view & preview panel |
