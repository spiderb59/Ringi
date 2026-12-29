---
screen_id: ADM-DOC-01
routes:
  - /admin/docs
components:
  - web/src/views/admin/DesignDocsView.vue
  - web/src/components/docs/MermaidDiagram.vue
  - web/src/composables/useDesignDocs.ts
  - web/src/utils/markdown.ts
permissions:
  - admin:docs
operations:
  - listAdminDocs
  - getAdminDocContent
testids:
  - design-docs-view
  - docs-lang-jp
  - docs-lang-en
  - docs-content
  - mermaid-diagram
  - nav-admin-docs
i18n_prefix: docsViewer
audit_events: []
---

# `ADM-DOC-01` Design Docs Viewer

## 1. Overview

Read-only administrative viewer serving the bilingual living design documentation (`docs/jp/` and `docs/en/` — architecture diagrams, database schema, operations runbooks, and screen design docs) embedded directly into the Go binary via `//go:embed`, with live `JP` / `EN` tree switching.

## 2. Access & Navigation

| Item | Value |
| --- | --- |
| Route | `/admin/docs` |
| Auth Requirement | Authenticated |
| Required Permissions | `admin:docs` |
| Entry From | Sidebar `nav-admin-docs` |
| Exits To | Same view (document selection and `JP` / `EN` language switch) |

## 3. Layout

Rendered inside `AuthenticatedShell` (`SYS-01`) with a header `JP` / `EN` toggle group (`docs-lang-jp`, `docs-lang-en`) above a two-column split layout: document tree navigation on the left and Markdown source reader (`docs-content`) on the right (stacking to one column below `900px`).

## 4. Item Definitions

| Field | Type | `mode` | Required | Default | Constraints / Validation | `data-testid` | i18n Key |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Japanese tree toggle | `button` | both | — | Synced to UI locale | Requests `lang=jp`, sets `aria-pressed` | `docs-lang-jp` | — (`JP`) |
| English tree toggle | `button` | both | — | Synced to UI locale | Requests `lang=en`, sets `aria-pressed` | `docs-lang-en` | — (`EN`) |
| Document navigation list | `nav` | both | — | Auto-opens first file | Embedded `.md` paths with `aria-current` | — | `docsViewer.title` |
| Document content pane | `pre` | both | — | First file content | Read-only Markdown text | `docs-content` | `docsViewer.empty` |

## 5. Actions

| Action | Trigger | `mode` | Preconditions | Behavior | On Success | On Failure |
| --- | --- | --- | --- | --- | --- | --- |
| Load document tree | Initial mount / language switch | both | Holds `admin:docs` | `listAdminDocs` → `getAdminDocContent` on first file | Renders file list and first document | Shows error panel and toast |
| Open document | Left-nav path button | both | Holds `admin:docs` | `getAdminDocContent` | Updates `docs-content` | Shows localized error toast |
| Switch tree (`JP` / `EN`) | `docs-lang-jp` / `docs-lang-en` | both | Holds `admin:docs` | Updates `lang` and reloads tree | Renders selected language tree | Shows error panel |

## 6. API Mapping

| `operationId` | Method / Path | Request | Response | Key Error Codes |
| --- | --- | --- | --- | --- |
| `listAdminDocs` | `GET /api/v1/admin/docs` | `lang` (`jp` \| `en`) | `200 OK` (`DocListResponse`) | `400`, `401`, `403`, `429` |
| `getAdminDocContent` | `GET /api/v1/admin/docs/content` | `lang`, `path` | `200 OK` (`DocContentResponse`) | `400`, `401`, `403`, `404`, `429` |

## 7. States

| State | Visual Behavior | Interactive |
| --- | --- | --- |
| Loading | `workflow.loading` (`aria-busy="true"`) | Language switch enabled |
| Empty / unselected | `docsViewer.empty` | File list interactive |
| Load error | `role="alert"` error panel + retry button | Retry enabled |
| Viewing document | Active path highlighted in nav; content rendered in `docs-content` | File and language switching enabled |

## 8. Messages

| Kind | i18n Key | Condition |
| --- | --- | --- |
| Empty state | `docsViewer.empty` | No document selected or empty tree |

## 9. Permissions & Security

- Restricted to holders of `admin:docs` over strictly `GET`-only endpoints.
- The backend `docs.FS` reader enforces a strict `lang` allowlist (`en`, `jp`), rejects path traversal (`..`, backslashes, leading `/`), and serves `.md` files only.

## 10. i18n & Accessibility

- Language switch buttons expose `role="group"` + `:aria-pressed`, and the active document button exposes `:aria-current`.
- `docsViewer.*` keys are maintained symmetrically across `ja.json` and `en.json`.

## 11. Test Traceability

| Test Layer | File | Coverage |
| --- | --- | --- |
| Go endpoint | `internal/endpoint/ops_audit_postgres_test.go` | `en`/`jp` listing, content read, traversal rejection, RBAC `403` |
| Playwright E2E | `web/e2e/admin-ops-audit.spec.ts`, `web/e2e/persona-matrix.spec.ts` | Live `JP` ↔ `EN` switching and content rendering in `/admin/docs` |

## 12. Limitations & History

### Limitations

- Serves compile-time embedded documentation read-only (no runtime editing).

### History

| Date | Commit | Summary |
| --- | --- | --- |
| 2026-12-29 | `U10-C1` | Initial doc synchronized with Unit 7 implementation |
