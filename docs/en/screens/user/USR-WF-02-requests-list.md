---
screen_id: USR-WF-02
routes:
  - /requests
  - /requests/watched
  - /requests/department
components:
  - web/src/views/RequestsListView.vue
  - web/src/components/ui/StatusBadge.vue
  - web/src/components/ui/PaginationBar.vue
  - web/src/composables/useWorkflow.ts
permissions:
  - requests:read_own
  - requests:read_department_subordinates
operations:
  - listMyRequests
  - listWatchedRequests
  - listDepartmentRequests
testids:
  - requests-new-btn
  - requests-search-input
  - requests-status-filter
  - requests-empty
i18n_prefix: workflow
audit_events: []
---

# `USR-WF-02` Scoped Request Lists

## 1. Overview

Shared list screen serving **My Requests** (`/requests`), **Shared with Me** (`/requests/watched`), and **Department Requests** (`/requests/department`) with Rule #9 server-side pagination and status/search filtering.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Routes | `/requests`, `/requests/watched`, `/requests/department` |
| Auth Requirement | Authenticated |
| Required Permissions | `requests:read_own` (`/requests`), authenticated (`/requests/watched`), `requests:read_department_subordinates` (`/requests/department`) |
| Entry From | Sidebar `nav-requests-my`, `nav-requests-watched`, `nav-requests-department` |
| Exits To | `USR-WF-03` (`/requests/new`), `USR-WF-04` (`/requests/:id`) |

## 3. Layout

Header, uniform labelled search/status bar, paginated table, and empty-state CTA.

![USR-WF-02 Scoped Request Lists](./images/requests-list.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Search input | `search` | both | — | empty | Query param `search` | `requests-search-input` | `workflow.searchLabel` |
| Status select | `select` | both | — | all | Workflow status enum | `requests-status-filter` | `workflow.colStatus` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Apply filters | Form submit | both | — | Resets `offset=0` & reloads | Updates table | Toast error |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listMyRequests` | `GET /api/v1/requests` | query (`search`, `status`, `limit`, `offset`) | `200 OK` | `401`, `403`, `422`, `429` |
| `listWatchedRequests` | `GET /api/v1/requests/watched` | query (`search`, `status`, `limit`, `offset`) | `200 OK` | `401`, `422`, `429` |
| `listDepartmentRequests` | `GET /api/v1/requests/department` | query (`search`, `status`, `limit`, `offset`) | `200 OK` | `401`, `403`, `422`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Empty | `requests-empty` | Clear filters enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Empty text | `workflow.listEmpty` | No rows match |

## 9. Permissions & Security

- Cross-department and draft isolation enforced server-side (`404` IDOR masking).

## 10. i18n & Accessibility

- Labelled inputs and non-colour status glyphs.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Playwright E2E | `web/e2e/pending-dashboard.spec.ts` | All three list scopes |
