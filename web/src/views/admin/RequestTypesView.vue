<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import type { RequestTypeSummary } from '../../api/client'
import RequestTypeTable from '../../components/admin/request-types/RequestTypeTable.vue'
import ConfirmDialog from '../../components/ui/ConfirmDialog.vue'
import PaginationBar from '../../components/ui/PaginationBar.vue'
import {
  isRequestTypeSort,
  useAdminRequestTypes,
  type RequestTypeListQuery,
  type RequestTypeSort,
} from '../../composables/useAdminRequestTypes'
import { DEFAULT_PAGE_SIZE, PAGE_SIZE_OPTIONS, SEARCH_DEBOUNCE_MS } from '../../constants/limits'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const admin = useAdminRequestTypes()

const searchInput = ref('')
const pendingDelete = ref<RequestTypeSummary | null>(null)
let debounceTimer: ReturnType<typeof setTimeout> | undefined

function readQueryState(): RequestTypeListQuery {
  const rawSearch = typeof route.query.search === 'string' ? route.query.search : ''
  const sort: RequestTypeSort = isRequestTypeSort(route.query.sort) ? route.query.sort : 'code'
  const rawLimit = Number(route.query.limit)
  const limit = (PAGE_SIZE_OPTIONS as readonly number[]).includes(rawLimit)
    ? rawLimit
    : DEFAULT_PAGE_SIZE
  const rawOffset = Number(route.query.offset)
  const offset = Number.isInteger(rawOffset) && rawOffset >= 0 ? rawOffset : 0
  return { search: rawSearch, sort, limit, offset }
}

function syncUrl(state: RequestTypeListQuery): Promise<unknown> {
  const query: Record<string, string> = {}
  if (state.search.trim()) query.search = state.search.trim()
  if (state.sort !== 'code') query.sort = state.sort
  if (state.limit !== DEFAULT_PAGE_SIZE) query.limit = String(state.limit)
  if (state.offset > 0) query.offset = String(state.offset)
  return router.replace({ query })
}

function scheduleSearch(): void {
  if (debounceTimer !== undefined) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    void syncUrl({
      search: searchInput.value,
      sort: admin.sort.value,
      limit: admin.limit.value,
      offset: 0,
    })
  }, SEARCH_DEBOUNCE_MS)
}

function submitSearch(): void {
  if (debounceTimer !== undefined) clearTimeout(debounceTimer)
  void syncUrl({
    search: searchInput.value,
    sort: admin.sort.value,
    limit: admin.limit.value,
    offset: 0,
  })
}

function clearSearch(): void {
  if (debounceTimer !== undefined) clearTimeout(debounceTimer)
  searchInput.value = ''
  void syncUrl({
    search: '',
    sort: admin.sort.value,
    limit: admin.limit.value,
    offset: 0,
  })
}

function handleSort(nextSort: RequestTypeSort): void {
  void syncUrl({
    search: admin.search.value,
    sort: nextSort,
    limit: admin.limit.value,
    offset: 0,
  })
}

function handlePageChange(page: number): void {
  void syncUrl({
    search: admin.search.value,
    sort: admin.sort.value,
    limit: admin.limit.value,
    offset: (page - 1) * admin.limit.value,
  })
}

function handleLimitChange(nextLimit: number): void {
  void syncUrl({
    search: admin.search.value,
    sort: admin.sort.value,
    limit: nextLimit,
    offset: 0,
  })
}

async function confirmDelete(): Promise<void> {
  const target = pendingDelete.value
  if (!target) return
  pendingDelete.value = null
  await admin.deleteRequestType(target)
}

function goNew(): void {
  void router.push({ name: 'admin-request-types-new' })
}

function goEdit(rt: RequestTypeSummary): void {
  void router.push({ name: 'admin-request-types-edit', params: { id: rt.id } })
}

function goChain(rt: RequestTypeSummary): void {
  void router.push({ name: 'admin-request-types-chain', params: { id: rt.id } })
}

watch(
  () => route.query,
  () => {
    const state = readQueryState()
    searchInput.value = state.search
    void admin.loadPage(state)
  },
)

onBeforeUnmount(() => {
  if (debounceTimer !== undefined) clearTimeout(debounceTimer)
})

onMounted(() => {
  const state = readQueryState()
  searchInput.value = state.search
  void admin.loadPage(state)
})
</script>

<template>
  <section class="admin-view" data-testid="admin-request-types-view">
    <header class="view-header">
      <div>
        <h1>{{ t('admin.requestTypes.heading') }}</h1>
        <p class="view-description">{{ t('admin.requestTypes.subtitle') }}</p>
      </div>
      <div class="header-actions">
        <button
          type="button"
          class="btn btn-primary"
          data-testid="request-type-new-button"
          @click="goNew"
        >
          {{ t('admin.requestTypes.newButton') }}
        </button>
      </div>
    </header>

    <form
      class="panel search-bar"
      data-testid="request-types-search-form"
      @submit.prevent="submitSearch"
    >
      <label class="search-field">
        <span>{{ t('admin.requestTypes.searchPlaceholder') }}</span>
        <input
          v-model="searchInput"
          type="search"
          maxlength="100"
          autocomplete="off"
          data-testid="request-types-search-input"
          @input="scheduleSearch"
        />
      </label>
      <button type="submit" class="btn">{{ t('admin.users.applyFiltersButton') }}</button>
      <button type="button" class="btn btn-ghost" @click="clearSearch">
        {{ t('common.clearFilters') }}
      </button>
    </form>

    <div
      v-if="admin.loading.value"
      class="panel skeleton"
      aria-busy="true"
      aria-live="polite"
      data-testid="request-types-loading"
    >
      <div class="skeleton-row" />
      <div class="skeleton-row" />
    </div>

    <div
      v-else-if="admin.loadError.value"
      class="panel"
      role="alert"
      data-testid="request-types-error"
    >
      <p>{{ admin.loadError.value }}</p>
      <button type="button" class="btn" @click="admin.loadPage(readQueryState())">
        {{ t('admin.retry') }}
      </button>
    </div>

    <template v-else>
      <RequestTypeTable
        :request-types="admin.requestTypes.value"
        :sort="admin.sort.value"
        :deleting-id="admin.deletingId.value"
        :has-search="Boolean(admin.search.value.trim())"
        @sort="handleSort"
        @edit="goEdit"
        @edit-chain="goChain"
        @delete="pendingDelete = $event"
        @clear-search="clearSearch"
        @create-new="goNew"
      />
      <PaginationBar
        :total="admin.total.value"
        :limit="admin.limit.value"
        :offset="admin.offset.value"
        @update:page="handlePageChange"
        @update:limit="handleLimitChange"
      />
    </template>

    <ConfirmDialog
      :open="pendingDelete !== null"
      :title="t('admin.requestTypes.deleteConfirmTitle')"
      :message="t('admin.requestTypes.deleteConfirmBody', { code: pendingDelete?.code ?? '' })"
      :confirm-label="t('admin.requestTypes.deleteAction')"
      :cancel-label="t('admin.requestTypes.cancelButton')"
      confirm-test-id="request-type-confirm-delete"
      tone="danger"
      :busy="pendingDelete !== null && admin.deletingId.value === pendingDelete.id"
      @confirm="confirmDelete"
      @cancel="pendingDelete = null"
    />
  </section>
</template>

<style scoped>
.admin-view {
  display: grid;
  gap: var(--space-4);
}
.view-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-4);
}
.view-header > div {
  min-width: 0;
}
.view-header h1 {
  margin: 0 0 var(--space-1);
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}
.view-description {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}
.header-actions {
  display: flex;
  flex-wrap: nowrap;
  flex-shrink: 0;
  gap: var(--space-2);
}
.panel {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--space-4);
}
.search-bar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  align-items: end;
}
.search-field {
  flex: 1 1 var(--size-search-wide);
  display: grid;
  gap: var(--space-1);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
.search-field input {
  background: var(--input-bg);
  border: var(--input-border-line);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
}
.skeleton {
  display: grid;
  gap: var(--space-3);
}
.skeleton-row {
  height: var(--space-8);
  border-radius: var(--radius-sm);
  background: var(--color-bg-subtle);
}
.btn {
  min-height: var(--size-control-min-h);
  background: var(--button-bg);
  color: var(--button-fg);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  font-size: var(--font-size-sm);
  cursor: pointer;
  white-space: nowrap;
}
.btn-primary {
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border-color: var(--button-primary-bg);
  font-weight: 600;
}
.btn-ghost {
  color: var(--color-text-muted);
}
</style>
