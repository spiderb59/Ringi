---
screen_id: ADM-CAT-02
routes:
  - /admin/request-types/new
  - /admin/request-types/:id/edit
components:
  - web/src/views/admin/RequestTypeEditView.vue
  - web/src/components/admin/request-types/RequestTypeForm.vue
  - web/src/composables/useAdminRequestTypes.ts
permissions:
  - catalog:manage
operations:
  - createRequestType
  - updateRequestType
  - getAdminRequestType
testids:
  - admin-request-type-edit-view
  - request-type-form
  - request-type-form-error
  - request-type-not-found
  - rt-input-code
  - rt-select-amount-policy
  - rt-input-name-ja
  - rt-input-name-en
  - rt-input-desc-ja
  - rt-input-desc-en
  - rt-checkbox-active
  - rt-cancel
  - rt-submit
i18n_prefix: admin
audit_events:
  - catalog.request_type_created
  - catalog.request_type_updated
---

# `ADM-CAT-02` Request Type Create / Edit

## 1. Overview

Shared create (`create`) and edit (`edit`) screen for configuring request type metadata, bilingual names/descriptions, amount policy (`required` / `optional` / `none`), and active availability.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/request-types/new` (`create`), `/admin/request-types/:id/edit` (`edit`) |
| Auth Requirement | Authenticated |
| Required Permissions | `catalog:manage` |
| Entry From | `ADM-CAT-01` |
| Exits To | `ADM-CAT-01` on save or cancel |

## 3. Layout

Breadcrumb, heading, alert region, two-column metadata form (code, amount policy, JA/EN names and descriptions, active toggle), cancel and save buttons.

![ADM-CAT-02 Request Type Create](./images/request-type-new.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Code | `input[type=text]` | create (read-only on edit) | Yes | empty / existing | Trimmed, 1–64 chars, unique (`409`) | `rt-input-code` | `admin.requestTypes.codeLabel` |
| Amount Policy | `select` | both | Yes | `required` | `required` / `optional` / `none` | `rt-select-amount-policy` | `admin.requestTypes.amountPolicyLabel` |
| Name (JA) | `input[type=text]` | both | Yes | empty / existing | Required | `rt-input-name-ja` | `admin.requestTypes.nameJaLabel` |
| Name (EN) | `input[type=text]` | both | Yes | empty / existing | Required | `rt-input-name-en` | `admin.requestTypes.nameEnLabel` |
| Description (JA) | `textarea` | both | — | empty / existing | Optional | `rt-input-desc-ja` | `admin.requestTypes.descJaLabel` |
| Description (EN) | `textarea` | both | — | empty / existing | Optional | `rt-input-desc-en` | `admin.requestTypes.descEnLabel` |
| Active | `input[type=checkbox]` | both | — | `true` | Controls visibility on new-request catalog | `rt-checkbox-active` | `admin.requestTypes.activeLabel` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Save | `rt-submit` | create / edit | Required fields present | `createRequestType` / `updateRequestType` | Toast + list | Shows `request-type-form-error` |
| Cancel | `rt-cancel` | both | — | Navigate to list | `/admin/request-types` | — |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `createRequestType` | `POST /api/v1/admin/request-types` | `CreateRequestTypeRequest` | `201 Created` | `401`, `403`, `409`, `422`, `429` |
| `updateRequestType` | `PUT /api/v1/admin/request-types/{typeId}` | `UpdateRequestTypeRequest` | `200 OK` | `401`, `403`, `404`, `422`, `429` |
| `getAdminRequestType` | `GET /api/v1/admin/request-types/{typeId}` | none | `200 OK` | `401`, `403`, `404`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Default | Editable form | Save enabled |
| Saving | Disabled button text `savingButton` | Disabled |
| Not found (`edit`) | `request-type-not-found` | Back link only |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Error | `admin.requestTypes.validationRequired` | Missing required fields |
| Success toast | `admin.requestTypes.createdToast` | Created |
| Success toast | `admin.requestTypes.updatedToast` | Updated |

## 9. Permissions & Security

- Requires `catalog:manage` and CSRF header.
- Related audit events: `catalog.request_type_created`, `catalog.request_type_updated`.

## 10. i18n & Accessibility

- Bound labels for every field, `role="alert"` + `aria-live="assertive"` error box, localized breadcrumb `aria-label`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go endpoint | `internal/endpoint/catalog_postgres_test.go` | Create, duplicate `409`, get, update, audit rows |

## 12. Limitations & History

### Limitations

- Custom `field_defs` are preserved on edit; interactive field-definition editor is deferred.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `U3` | Initial doc (`ADM-CAT-02`) |
