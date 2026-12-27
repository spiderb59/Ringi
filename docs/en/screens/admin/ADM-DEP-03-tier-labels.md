---
screen_id: ADM-DEP-03
routes:
  - /admin/departments/tier-labels
components:
  - web/src/views/admin/TierLabelsView.vue
  - web/src/components/admin/departments/TierLabelsForm.vue
  - web/src/composables/useAdminDepartments.ts
permissions:
  - departments:manage
operations:
  - getTierLabels
  - updateTierLabels
testids:
  - admin-tier-labels-view
  - tier-labels-form
  - tier-labels-error
  - tier-labels-notice
  - tier-labels-submit
i18n_prefix: admin
audit_events:
  - admin.tier_labels_updated
---

# `ADM-DEP-03` Tier Labels

## 1. Overview

Admin screen to override or reset bilingual display labels for department tiers (employee / manager / department head), guarded by optimistic locking (`version`).

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/departments/tier-labels` |
| Auth Requirement | Authenticated |
| Required Permissions | `departments:manage` |
| Entry From | Sidebar `nav-admin-tier-labels`, `ADM-DEP-01` |
| Exits To | Same screen (save / reload) |

## 3. Layout

Breadcrumb, heading, error/notice regions, 3 tier rows (default label, JA/EN inputs, reset button), and save button.

![ADM-DEP-03 Tier Labels](./images/tier-labels.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Save button | `button[type=submit]` | both | — | Disabled (clean) | Disabled while submitting | `tier-labels-submit` | `admin.departments.saveTierLabels` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Save | `tier-labels-submit` | both | Dirty form | `updateTierLabels` | Notice + toast | Reloads latest on `409` |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `getTierLabels` | `GET /api/v1/tier-labels` | none | `200 OK` | `401`, `429` |
| `updateTierLabels` | `PUT /api/v1/admin/tier-labels` | `UpdateTierLabelsRequest` | `200 OK` | `401`, `403`, `409`, `422`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Default | 3-tier form | Save enabled when dirty |
| Saved | `tier-labels-notice` | Enabled |
| Error | `tier-labels-error` | Retriable |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Notice | `admin.departments.tierLabelsSavedNotice` | Saved |

## 9. Permissions & Security

- Requires `departments:manage`; optimistic locking prevents lost updates.
- Related audit event: `admin.tier_labels_updated`.

## 10. i18n & Accessibility

- Distinct `aria-label` per tier reset button including visible text and tier name.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go endpoint | `internal/endpoint/tier_labels_concurrency_postgres_test.go` | Optimistic lock `409` |
| Vitest | `web/src/__tests__/tier-labels-and-confirms.spec.ts` | Reset-to-default and `aria-label` |
| Playwright E2E | `web/e2e/admin-departments.spec.ts` | Override, reload, reset |

## 12. Limitations & History

### Limitations

- None.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `D3` | Initial doc |
