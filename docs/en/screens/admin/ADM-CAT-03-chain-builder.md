---
screen_id: ADM-CAT-03
routes:
  - /admin/request-types/:id/chain
components:
  - web/src/views/admin/ChainBuilderView.vue
  - web/src/components/admin/request-types/ChainStepList.vue
  - web/src/composables/useAdminRequestTypes.ts
permissions:
  - catalog:manage
operations:
  - getAdminRequestType
  - listUserDirectory
  - replaceRequestTypeSteps
testids:
  - admin-chain-builder-view
  - chain-builder-error
  - chain-builder-form
  - chain-steps-empty
  - chain-step-list
  - chain-add-step
  - chain-save
i18n_prefix: admin
audit_events:
  - catalog.workflow_steps_replaced
---

# `ADM-CAT-03` Approval Chain Builder

## 1. Overview

Admin screen for configuring ordered approval workflow steps, organisational role targets (`Q3=A`), named user targets, and optional `min_amount_yen` inclusive threshold rules.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/request-types/:id/chain` |
| Auth Requirement | Authenticated |
| Required Permissions | `catalog:manage` |
| Entry From | `ADM-CAT-01` Chain action |
| Exits To | `ADM-CAT-01` on save |

## 3. Layout

Breadcrumb, heading showing request-type code/name, error region, ordered list of step cards (reorder ↑/↓, remove, JA/EN names, target kind/role/user, optional `min_amount_yen`), Add Step and Save buttons.

![ADM-CAT-03 Approval Chain Builder](./images/chain-builder.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add step | `button` | both | — | Enabled | Appends new role-targeted step | `chain-add-step` | `admin.requestTypes.addStep` |
| Save chain | `button[type=submit]` | both | — | Enabled | Atomically replaces all ordered steps | `chain-save` | `admin.requestTypes.saveSteps` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Add / Reorder / Remove | Step card controls | both | — | Mutates local ordered list | Re-indexed `Step {position}` | — |
| Save chain | `chain-save` | both | Valid step definitions | `replaceRequestTypeSteps` | Toast + list | Shows `chain-builder-error` |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `getAdminRequestType` | `GET /api/v1/admin/request-types/{typeId}` | none | `200 OK` | `401`, `403`, `404`, `429` |
| `listUserDirectory` | `GET /api/v1/users/directory` | query (`limit=100`) | `200 OK` | `401`, `422`, `429` |
| `replaceRequestTypeSteps` | `PUT /api/v1/admin/request-types/{typeId}/steps` | `ReplaceWorkflowStepsRequest` | `200 OK` | `401`, `403`, `404`, `422`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Empty | `chain-steps-empty` | Add step enabled |
| Configured | `chain-step-list` | Reorder, edit, remove, save |
| Error | `chain-builder-error` | Retriable |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Success toast | `admin.requestTypes.stepsSavedToast` | Chain saved |

## 9. Permissions & Security

- Requires `catalog:manage` and CSRF header; server verifies named users exist and are active, and stores steps atomically in one transaction.
- Related audit event: `catalog.workflow_steps_replaced`.

## 10. i18n & Accessibility

- Bound labels on every step input and `aria-live="assertive"` error container.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go unit | `internal/catalog/chain_test.go` | Threshold boundaries (`99_999`/`100_000`/`100_001`) and `Q2=B` self-approval |
| Go endpoint | `internal/endpoint/catalog_postgres_test.go` | Atomic replace, get steps, `preview-chain`, audit row |
| Vitest | `web/src/__tests__/chain-builder.spec.ts` | Add threshold step and save chain |

## 12. Limitations & History

### Limitations

- Named user picker fetches at most 100 active directory users.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `U3` | Initial doc (`ADM-CAT-03`) |
