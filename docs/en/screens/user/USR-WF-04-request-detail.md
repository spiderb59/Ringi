---
screen_id: USR-WF-04
routes:
  - /requests/:id
components:
  - web/src/views/RequestDetailView.vue
  - web/src/components/ui/DecisionModal.vue
  - web/src/components/ui/StatusBadge.vue
  - web/src/composables/useWorkflow.ts
permissions: []
operations:
  - getRequestDetail
  - submitRequest
  - withdrawRequest
  - approveRequestStep
  - returnRequestStep
  - rejectRequestStep
  - listRequestWatchers
  - removeRequestWatcher
  - listRequestComments
  - createRequestComment
testids:
  - request-detail-view
  - detail-timeline
  - detail-watchers
  - detail-comments
  - comment-input
  - comment-submit-btn
i18n_prefix: workflow
audit_events:
  - request.withdrawn
  - comment.created
  - watcher.removed
---

# `USR-WF-04` Request Detail & Multi-Cycle Timeline

## 1. Overview

Displays full request details, multi-cycle approval timeline (preserving Cycle 1 history alongside Cycle 2 direct-resume steps), withdrawal action, watchers/CC list, comments, and decided print link.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/requests/:id` |
| Auth Requirement | Authenticated (IDOR-checked server-side) |
| Required Permissions | Visibility enforced by department chain, step chain, watcher grant, or auditor role |
| Entry From | `USR-WF-01`, `USR-WF-02`, `USR-WF-03` |
| Exits To | `USR-WF-03` (edit/resubmit), `USR-WF-05` (`/print` when decided) |

## 3. Layout

Header with status & action buttons, optional active-step decision bar, details panel, multi-cycle timeline, watchers panel, and comments panel.

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Comment box | `textarea` | both | — | empty | Non-empty trimmed | `comment-input` | `workflow.commentPlaceholder` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Withdraw | `DecisionModal` | both | Applicant, `in_review`/`returned` | `withdrawRequest` (`>= 10` runes) | Toast + updated detail | Error toast |
| Post comment | `comment-submit-btn` | both | Submitted, non-auditor | `createRequestComment` | Appends comment | `403` for auditors |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `getRequestDetail` | `GET /api/v1/requests/{requestId}` | none | `200 OK` | `401`, `404`, `429` |
| `withdrawRequest` | `POST /api/v1/requests/{requestId}/withdraw` | `{ reason }` | `200 OK` | `401`, `403`, `409`, `422`, `429` |
| `createRequestComment` | `POST /api/v1/requests/{requestId}/comments` | `{ body }` | `201 Created` | `401`, `403`, `404`, `422`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Not found / IDOR | Error panel | Back link |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Success toast | `workflow.toastWithdrawn` | Withdrawn |
| Success toast | `workflow.toastCommentAdded` | Comment posted |

## 9. Permissions & Security

- Non-participants receive `404 Not Found` (zero existence leakage).
- Pure auditors can view submitted requests but receive `403` on comments.

## 10. i18n & Accessibility

- Cycle blocks clearly separate history; status badges carry distinct glyphs.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go Endpoint | `internal/endpoint/workflow_postgres_test.go` | Lifecycle, race, IDOR |
| Playwright E2E | `web/e2e/lifecycle-decisions.spec.ts` | Detail view load |
