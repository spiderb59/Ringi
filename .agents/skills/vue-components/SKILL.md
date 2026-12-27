---
name: vue-components
description: Enforces Vue 3 component structure for the Ringi SPA: script setup with TypeScript, thin route views, composables for data and side effects, presentational child components with typed props and emits, keyed lists, token-only styling, accessibility and size limits.
---

# Vue 3 Component Structure

Baseline: **Vue 3 (Composition API)**, **TypeScript strict**, **Pinia**, **Vue Router**, **vue-i18n**, **Vite**.

## Rules

### 1. Use `<script setup lang="ts">`, one PascalCase multi-word component per file
*Why:* One syntax and one convention keep components readable and typed; single-word names can clash with HTML elements.

### 2. Layers: views compose, components present, composables fetch
Route views (`views/`) call composables and arrange child components. Child components (`components/<feature>/`) render and emit. Composables (`composables/useXxx.ts`) own loading, error and notice state and every API call. Stores hold cross-view state only.
*Why:* Logic that lives in templates and views cannot be reused or tested in isolation.

### 3. Presentational components have typed props and emits and no side effects
Use `defineProps<...>()` and `defineEmits<...>()`; props down, events up; never mutate a prop; use `defineModel` for two-way binding. No API client, router or store imports.
*Why:* A fixed interface makes a component predictable, and mistakes show up at compile time.

### 4. Composables return refs and functions, and clean up after themselves
Named `useXxx`; return `ref`, `computed` and functions; release listeners and timers with `onScopeDispose`/`onUnmounted`; no DOM access except focus helpers.
*Why:* Leaked listeners and timers outlive the view that created them.

### 5. Templates stay declarative
Stable `:key` on every `v-for` (an id, not the index); never `v-if` and `v-for` on the same element; derived values are `computed`, not inline expressions; no `v-html`.
*Why:* Wrong keys cause stale DOM, and inline logic hides bugs from the type checker.

### 6. State: `ref` and `computed` by default
Use `reactive` only for form objects; use `watch` only for side effects, never for derived state; do not destructure reactive objects without `toRefs`.
*Why:* Destructuring a reactive object silently drops reactivity.

### 7. Styling and accessibility
`<style scoped>` with design tokens only (`lint:tokens` must pass); semantic elements; every input has a bound label and the right `autocomplete`; errors in `aria-live` regions; state shown with text, not colour alone; destructive actions need a two-step confirmation; all text through `t()` with identical ja/en keys.
*Why:* Tokens keep the visual language consistent, and these accessibility basics are the ones most often missed.

### 8. Size and tests
An SFC over about 250 lines (template plus script), or script over about 120 lines, is a split candidate. Keep `data-testid` values stable. Test behaviour with small focused tests that mock at the `fetch` layer.
*Why:* Small, stable units are cheaper to review and to keep correct.

### 9. Admin page pattern (binding on every unit from U2.1 onward)
1. **Sidebar shell**: Authenticated pages live inside the left sidebar shell with permission-gated nav items (no fake/dead links, no future-unit placeholders) and a compact footer status line; mobile collapses to a top bar (`nav-toggle`); login/2FA keep the centered no-sidebar layout.
2. **List-only landing pages**: A list page contains title + primary `New ...` action + filters + table only — never stack create/edit forms under the table.
3. **Dedicated create/edit routes**: Create and edit live on separate deep-linkable routes (`/new`, `/:id/edit`). Success redirects to the list with a toast; cancel returns to the list with no API call.
4. **Mandatory server-side pagination**: Every list endpoint/page whose rows can grow (users, departments, roles, and every future list — requests, audit, delegations, jobs, etc.) paginates server-side from day one: `limit`/`offset` params (default `limit` `20`, max `100`), required `total`/`limit`/`offset` in the response, deterministic ordering, and SQL `LIMIT`/`OFFSET` + `COUNT(*)` (never fetch-all-then-slice or client-side pagination of an unbounded response). Page state lives in the URL query; filters compose and reset to page 1. Only fixed-size catalogs are exempt (permission catalog, tier labels), stated explicitly in the endpoint summary. A new list endpoint without pagination fails review.
5. **Compact single-line rows & modal confirms**: Row actions stay on one line; destructive/irreversible actions confirm in a modal dialog naming the entity and consequence (cancel + Esc + backdrop dismiss, focus trapped and returned to trigger).
6. **Fresh-seed screenshots**: Documentation screenshots are captured on a fresh `qa-reset` seed so no E2E leftovers appear in proof images.
7. **List standard**: Shared `Pagination` component (`Showing X-Y of Z`, page size `10`/`20`/`50`, prev/next + page numbers), debounced search + filters + whitelisted server sort + page state in URL query, sticky table header, horizontal scroll on narrow screens, and designed empty (CTA), loading (skeleton, `aria-busy`), and error (Retry) states.
8. **Feedback standard**: Queued, dismissible top-right toasts for success/error (`aria-live` polite/assertive), modal confirmations with focus trap/return, inline field errors, submit loading state, unsaved-changes guard, breadcrumbs on create/edit pages, skip-to-content link, route-change focus to page heading, and a proper 404 page for unknown authenticated routes.
9. **RBAC permission matrix**: Permission editing uses a grouped matrix (derived from code prefix, group select-all/indeterminate, permission search, selected count, sticky save/cancel bar, system-role locks, and assigned-user delete block) — never a flat checkbox list.
10. **Uniform admin list, search bar & form tokens**: Every admin list/create/edit page copies the exact shell, typography, and control pattern established by `DepartmentsView.vue` / `DepartmentTable.vue` / `DepartmentEditView.vue`: `var(--font-size-xl)` Fraunces serif heading (`--color-text-accent`), `.panel.search-bar` with a visibly labelled `<label class="search-field">` input (debounced), **Apply filters** (`btn`) and **Clear filters** (`btn btn-ghost`), `min-height: var(--size-control-min-h)` on buttons, `var(--card-*)` / `var(--button-*)` / `var(--input-*)` / `var(--badge-*)` tokens only (never invent unverified CSS variable names), `.empty-state` inside the table panel with Clear filters / New CTA, `ConfirmDialog` with `tone="danger"`, and `.breadcrumbs` (`var(--font-size-xs)`) on create/edit/builder subpages. Verify new views visually via `make docs-screens`.

## Checklist

- [ ] No SFC calls the API client directly; composables do.
- [ ] Child components declare typed `defineProps`/`defineEmits` and import no store, router or client.
- [ ] Every `v-for` has a stable `:key`; no `v-html`.
- [ ] Forms have labels, `autocomplete`, inline field errors, and `aria-live` regions; destructive actions confirm in a modal.
- [ ] Every growing list paginates server-side with URL state and empty/loading/error states.
- [ ] New admin views match the `DepartmentsView` / `DepartmentTable` / `DepartmentEditView` layout, search bar, and `tokens.css` variables, verified visually via `make docs-screens`.
- [ ] `lint:tokens`, `types:check`, Vitest and ja/en key parity pass.
