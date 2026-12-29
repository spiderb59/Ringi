---
screen_id: ADM-OPS-01
routes:
  - /admin
components:
  - web/src/views/admin/OpsDashboardView.vue
  - web/src/composables/useAdminOps.ts
permissions:
  - admin:dashboard
operations:
  - getOpsSummary
  - triggerReminderSweep
testids:
  - ops-dashboard-view
  - ops-sweep-btn
  - ops-metrics
  - nav-admin-ops
i18n_prefix: ops
audit_events:
  - step.stale_reminded
---

# `ADM-OPS-01` Operational Command Dashboard

## 1. Overview

Operational command center for `system_manager` and `admin` roles displaying in-review workflow volume, stale steps waiting `>= 72h`, departments missing leadership assignments, active users, and total audit events, with an on-demand idempotent stale-reminder sweep action and shortcut to the Audit Explorer.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin` |
| Auth Requirement | Authenticated |
| Required Permissions | `admin:dashboard` |
| Entry From | Sidebar `nav-admin-ops` |
| Exits To | Audit Explorer `/admin/audit` |

## 3. Layout

Rendered inside `AuthenticatedShell` (`SYS-01`) with header action buttons (`ops-sweep-btn` and open-audit button) above a responsive 5-card metric grid (`ops-metrics`).

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Trigger reminder sweep | `button` | both | — | Enabled | Disabled while sweep is running | `ops-sweep-btn` | `ops.sweepReminders` |
| In-review requests | `card` | both | — | Loaded count | Monospace `tabular-nums` | — | `ops.inReview` |
| Stale steps (`>= 72h`) | `card` | both | — | Loaded count | Alert border + `▲` glyph when `> 0` | — | `ops.staleSteps` |
| Depts missing leaders | `card` | both | — | Loaded count | Alert border + `▲` glyph when `> 0` | — | `ops.missingLeaders` |
| Active users / Audit count | `card` | both | — | Loaded count | Monospace `tabular-nums` | — | `ops.activeUsers` / `ops.auditCount` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Load summary | Initial mount / retry | both | Holds `admin:dashboard` | `getOpsSummary` | Populates 5 metric cards | Shows error panel and toast |
| Sweep stale reminders | `ops-sweep-btn` | both | Holds `admin:dashboard` | `triggerReminderSweep` | Shows dispatched-count toast and reloads summary | Shows localized error toast |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `getOpsSummary` | `GET /api/v1/admin/ops/summary` | none | `200 OK` (`OpsSummaryResponse`) | `401`, `403`, `429` |
| `triggerReminderSweep` | `POST /api/v1/admin/ops/reminders/sweep` | none (CSRF required) | `200 OK` (`ReminderSweepResponse`) | `401`, `403`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Initial loading | `workflow.loading` (`aria-busy="true"`) | Header actions interactive |
| Load error | `role="alert"` error panel + retry button | Retry enabled |
| Loaded | `ops-metrics` (cards with count `> 0` render `▲` + alert border) | Sweep and navigation enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Toast (success) | `ops.sweepDone` | Reminder sweep finished (`{count}` dispatched) |

## 9. Permissions & Security

- Users without `admin:dashboard` (applicants, approvers, workflow admins, auditors) are blocked by both router guards and backend RBAC (`403 Forbidden`).
- `triggerReminderSweep` is idempotent via `step_instances.reminded_at IS NULL`, preventing duplicate reminders and recording `step.stale_reminded` audit events.

## 10. i18n & Accessibility

- Alert cards (`stale_steps > 0`, `departments_missing_leaders > 0`) pair border colour with the non-colour `▲` glyph (WCAG 1.4.1).
- `ops.*` keys are maintained symmetrically across `ja.json` and `en.json`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go endpoint | `internal/endpoint/ops_audit_postgres_test.go` | Summary counts, idempotent sweep, RBAC `403` |
| Vitest | `web/src/__tests__/a11y-status.spec.ts` | Non-colour `▲` glyph on alert metrics |
| Playwright E2E | `web/e2e/admin-ops-audit.spec.ts`, `web/e2e/persona-matrix.spec.ts` | System Manager operational triage and reminder sweep |

## 12. Limitations & History

### Limitations

- Does not expose individual request payloads or approval controls, preserving separation of duties.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-29 | `U10-C1` | Initial doc synchronized with Unit 7 / Unit 8 implementation |
