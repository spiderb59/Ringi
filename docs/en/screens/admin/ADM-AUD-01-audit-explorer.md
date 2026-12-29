---
screen_id: ADM-AUD-01
routes:
  - /admin/audit
components:
  - web/src/views/admin/AuditExplorerView.vue
  - web/src/composables/useAuditExplorer.ts
  - web/src/components/ui/PaginationBar.vue
permissions:
  - audit:read
operations:
  - listAuditEvents
  - exportAuditEventsCSV
testids:
  - audit-explorer-view
  - audit-export-btn
  - audit-event-filter
  - nav-admin-audit
  - pagination-bar
i18n_prefix: audit
audit_events:
  - audit.exported_csv
---

# `ADM-AUD-01` Audit Explorer

## 1. Overview

Read-only compliance explorer over the append-only, trigger-protected `audit_events` ledger with server-side pagination, event-type filtering, and formula-injection-sanitized UTF-8 BOM CSV streaming export (`US-22` / `ADR-019`).

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/audit` |
| Auth Requirement | Authenticated |
| Required Permissions | `audit:read` (`auditor`, `system_manager`, `admin`) |
| Entry From | Sidebar `nav-admin-audit`, Operational Dashboard `/admin` |
| Exits To | Same view, or streaming CSV download (`/api/v1/admin/audit-events/export.csv`) |

## 3. Layout

Rendered inside `AuthenticatedShell` (`SYS-01`) with a header action (`audit-export-btn`), an event-type filter bar (`audit-event-filter`), a 5-column audit table, and shared `PaginationBar` (`pagination-bar`).

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Export CSV button | `button` | both | — | Enabled | Preserves active `event_type` filter | `audit-export-btn` | `audit.exportCsv` |
| Event type filter | `input[type=search]` | both | — | Empty | Trimmed exact event-type filter; resets to page 1 | `audit-event-filter` | `audit.eventTypeLabel` |
| Audit events table | `table` | both | — | Loaded rows | Timestamp, event type, actor kind, entity type, request ID | — | `audit.colTime` etc. |
| Pagination bar | `PaginationBar` | both | — | `limit=20, offset=0` | Max `limit` `100` | `pagination-bar` | `pagination.*` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| List / filter events | Mount / filter submit / page change | both | Holds `audit:read` | `listAuditEvents` | Updates table rows and total count | Shows error panel and toast |
| Clear filter | Clear button | both | — | Resets filter & `offset=0`, calls `listAuditEvents` | Restores unfiltered list | Shows error panel |
| Export CSV | `audit-export-btn` | both | Holds `audit:read` | `exportAuditEventsCSV` | Downloads UTF-8 BOM CSV and records `audit.exported_csv` | Returns `401` / `403` / `429` |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listAuditEvents` | `GET /api/v1/admin/audit-events` | `event_type`, `limit`, `offset`, etc. | `200 OK` (`AuditEventListResponse`) | `401`, `403`, `422`, `429` |
| `exportAuditEventsCSV` | `GET /api/v1/admin/audit-events/export.csv` | `event_type`, etc. | `200 OK` (`text/csv` stream) | `401`, `403`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Loading | `workflow.loading` (`aria-busy="true"`) | Filter controls interactive |
| Empty | `audit.empty` (with clear-filter button when filtered) | Clear / re-query enabled |
| Load error | `role="alert"` error panel + retry button | Retry enabled |
| Populated | Monospace timestamp/event table + `PaginationBar` | Paging and CSV export enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Empty state | `audit.empty` | Zero audit events match current query |

## 9. Permissions & Security

- The `audit_events` API surface is **strictly `GET`-only**, backed by PostgreSQL trigger `trg_audit_events_immutable` blocking `UPDATE` and `DELETE`.
- CSV cells starting (even after leading whitespace) with `=`, `+`, `-`, `@`, `\t`, `\r`, or `\n` are prefixed with `'` (`FuzzSanitizeCSVCell` fuzz-verified), and every export emits `audit.exported_csv`.

## 10. i18n & Accessibility

- `audit.*` keys are maintained symmetrically across `ja.json` and `en.json`.
- Timestamps and identifiers use `IBM Plex Mono`; errors announce via `role="alert"`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go unit / fuzz | `internal/audit/csv_test.go`, `internal/audit/csv_fuzz_test.go` | UTF-8 BOM, RFC 4180 framing, formula-injection neutralization |
| Go endpoint | `internal/endpoint/ops_audit_postgres_test.go` | Filtering, pagination, CSV export, append-only immutability |
| Playwright E2E | `web/e2e/admin-ops-audit.spec.ts`, `web/e2e/persona-matrix.spec.ts` | Cross-department `auditor` exploration and CSV download |

## 12. Limitations & History

### Limitations

- Audit rows cannot be edited or deleted by any role (immutability requirement).

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-29 | `U10-C1` | Initial doc synchronized with Unit 7 / Unit 9 implementation |
