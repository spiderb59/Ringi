---
screen_id: USR-WF-05
routes:
  - /requests/:id/print
components:
  - web/src/views/RequestPrintView.vue
  - web/src/components/ui/StatusBadge.vue
  - web/src/composables/useWorkflow.ts
permissions: []
operations:
  - getRequestPrint
testids:
  - request-print-view
  - print-undecided-guard
  - print-sheet
  - print-trigger-btn
i18n_prefix: workflow
audit_events: []
---

# `USR-WF-05` Decided Request Print View

## 1. Overview

Formal `@media print` A4 approval sheet displaying request metadata and final-cycle approval stamps. Undecided or inaccessible requests render a clear guard panel (`409` / `404`).

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/requests/:id/print` |
| Auth Requirement | Authenticated |
| Required Permissions | Same visibility rules as `USR-WF-04` + decided status (`approved`/`rejected`) |
| Entry From | `USR-WF-04` Print View button |
| Exits To | `USR-WF-04` Back button |

## 3. Layout

Toolbar (`no-print`), A4 approval sheet with header, metadata grid, details section, and stamp grid.

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Print button | `button` | both | — | Enabled when decided | Calls `window.print()` | `print-trigger-btn` | `workflow.printNow` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Print | `print-trigger-btn` | both | Decided | Browser print dialog | A4 print output | — |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `getRequestPrint` | `GET /api/v1/requests/{requestId}/print` | none | `200 OK` | `401`, `404`, `409`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Undecided (`409`) | `print-undecided-guard` | Back link only |
| Decided (`200`) | `print-sheet` | Print enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Guard heading | `workflow.printUnavailableTitle` | Undecided or not found |

## 9. Permissions & Security

- Backend enforces `approved`/`rejected` only (`409 Conflict` otherwise).

## 10. i18n & Accessibility

- Toolbar hidden under `@media print`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Vitest | `web/src/__tests__/print-guard.spec.ts` | Undecided `409` vs decided `200` |
| Playwright E2E | `web/e2e/print-view.spec.ts` | Undecided guard |
