---
screen_id: USR-WF-01
routes:
  - /pending
components:
  - web/src/views/PendingDashboardView.vue
  - web/src/components/ui/DecisionModal.vue
  - web/src/components/ui/StatusBadge.vue
  - web/src/composables/useWorkflow.ts
permissions:
  - steps:act_assigned
operations:
  - listPendingDashboard
  - approveRequestStep
  - returnRequestStep
  - rejectRequestStep
testids:
  - pending-dashboard-view
  - pending-new-request-btn
  - pending-error
  - pending-empty
i18n_prefix: workflow
audit_events:
  - step.approved
  - step.returned
  - step.rejected
---

# `USR-WF-01` Pending Approvals Dashboard

## 1. Overview

Displays requests currently waiting on the signed-in approver ordered oldest-waiting first (`activated_at ASC`), with stale wait highlighting (`>= 72h`) and quick approve/return/reject modals.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/pending` |
| Auth Requirement | Authenticated |
| Required Permissions | `steps:act_assigned` |
| Entry From | Sidebar `nav-pending` |
| Exits To | `USR-WF-03` (`/requests/new`), `USR-WF-04` (`/requests/:id`) |

## 3. Layout

Header with primary New Request action, paginated pending queue table, and `DecisionModal`.

> Screenshot pending: requires a seeded QA `approver` account (`steps:act_assigned`).

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| New request button | `button` | both | — | Enabled | Navigates to `/requests/new` | `pending-new-request-btn` | `workflow.newRequest` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Approve / Return / Reject | Row button + `DecisionModal` | both | Active assignee | Calls step decision API | Toast + reload | Error toast |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listPendingDashboard` | `GET /api/v1/dashboard/pending` | query (`limit`, `offset`) | `200 OK` | `401`, `403`, `429` |
| `approveRequestStep` | `POST /api/v1/requests/{requestId}/steps/{stepId}/approve` | optional comment | `200 OK` | `401`, `403`, `409`, `429` |
| `returnRequestStep` | `POST /api/v1/requests/{requestId}/steps/{stepId}/return` | comment (`>= 10` runes) | `200 OK` | `401`, `403`, `409`, `422`, `429` |
| `rejectRequestStep` | `POST /api/v1/requests/{requestId}/steps/{stepId}/reject` | comment (`>= 10` runes) | `200 OK` | `401`, `403`, `409`, `422`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Loading | `aria-busy` message | Disabled |
| Empty | `pending-empty` CTA | Link to `/requests` |
| Error | `pending-error` panel | Retry enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Success toast | `workflow.toastStep_approve` | Step approved |
| Success toast | `workflow.toastStep_return` | Step returned |
| Success toast | `workflow.toastStep_reject` | Step rejected |

## 9. Permissions & Security

- Requires `steps:act_assigned`.
- Return and reject enforce `>= 10` trimmed UTF-8 runes both client- and server-side.

## 10. i18n & Accessibility

- Non-colour glyph-paired `StatusBadge`; elapsed wait time highlighted above `72h`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Vitest | `web/src/__tests__/wait-time.spec.ts` | Wait-time crossover & ordering |
| Vitest | `web/src/__tests__/decision-modal.spec.ts` | 10-rune comment guard |
| Playwright E2E | `web/e2e/pending-dashboard.spec.ts` | Nav & dashboard render |
