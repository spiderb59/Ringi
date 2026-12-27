---
screen_id: ADM-CAT-01
routes:
  - /admin/request-types
components:
  - web/src/views/admin/RequestTypesView.vue
  - web/src/components/admin/request-types/RequestTypeTable.vue
  - web/src/composables/useAdminRequestTypes.ts
  - web/src/composables/useAdminList.ts
permissions:
  - catalog:manage
operations:
  - listAdminRequestTypes
  - deleteRequestType
testids:
  - admin-request-types-view
  - request-type-new-button
  - request-types-search-form
  - request-types-search-input
  - request-types-sort-code
  - request-types-sort-name
  - request-types-loading
  - request-types-error
  - request-types-empty
  - request-type-confirm-delete
i18n_prefix: admin
audit_events:
  - catalog.request_type_deleted
---

# `ADM-CAT-01` Request Types List

## 1. Overview

Admin screen displaying paginated, searchable, and sortable request types with navigation to create/edit/chain-builder and modal-confirmed deletion.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/request-types` |
| Auth Requirement | Authenticated |
| Required Permissions | `catalog:manage` |
| Entry From | Sidebar `nav-admin-request-types` |
| Exits To | `ADM-CAT-02` (new/edit), `ADM-CAT-03` (chain builder) |

## 3. Layout

Header row (title and New Request Type button), search bar, data table (Edit, Chain, Delete actions), and pagination bar.

![ADM-CAT-01 Request Types List](./images/request-types.png)

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Search input | `input[type=search]` | both | — | empty | Max 100 chars | `request-types-search-input` | `admin.requestTypes.searchPlaceholder` |
| New button | `button` | both | — | Enabled | Navigates to `/admin/request-types/new` | `request-type-new-button` | `admin.requestTypes.newButton` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Search / Sort | `request-types-search-form` / headers | both | — | `listAdminRequestTypes` | Updates table & URL query | Shows `request-types-error` |
| Delete | Modal confirm (`request-type-confirm-delete`) | both | Unused | `deleteRequestType` | Toast + reload | `409` / error toast |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listAdminRequestTypes` | `GET /api/v1/admin/request-types` | query (`search`, `sort`, `limit`, `offset`) | `200 OK` | `401`, `403`, `422`, `429` |
| `deleteRequestType` | `DELETE /api/v1/admin/request-types/{typeId}` | none | `204 No Content` | `401`, `403`, `404`, `409`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Loading | `request-types-loading` | Disabled |
| Empty | `request-types-empty` | New enabled |
| Error | `request-types-error` | Retry enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Success toast | `admin.requestTypes.deletedToast` | Deleted |
| Error toast | `admin.requestTypes.deleteError` | Delete failed |

## 9. Permissions & Security

- Enforces `catalog:manage` on both client and server; mutating calls require CSRF header.
- Related audit event: `catalog.request_type_deleted`.

## 10. i18n & Accessibility

- Supports `aria-sort` on code/name headers and `ConfirmDialog` focus trapping/restoration.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go endpoint | `internal/endpoint/catalog_postgres_test.go` | Pagination, invalid sort `422`, RBAC `403`, CSRF `403`, delete |
| Vitest | `web/src/__tests__/chain-builder.spec.ts` | List and modal-confirmed delete |

## 12. Limitations & History

### Limitations

- None.

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-27 | `U3` | Initial doc (`ADM-CAT-01`) |
