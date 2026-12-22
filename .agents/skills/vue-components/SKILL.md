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

## Checklist

- [ ] No SFC calls the API client directly; composables do.
- [ ] Child components declare typed `defineProps`/`defineEmits` and import no store, router or client.
- [ ] Every `v-for` has a stable `:key`; no `v-html`.
- [ ] Forms have labels, `autocomplete`, and `aria-live` error regions; destructive actions confirm first.
- [ ] `lint:tokens`, `types:check`, Vitest and ja/en key parity pass.
