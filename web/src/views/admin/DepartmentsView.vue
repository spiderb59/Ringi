<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import type { AdminDepartmentDetail } from '../../api/client'
import DepartmentTable from '../../components/admin/departments/DepartmentTable.vue'
import ConfirmDialog from '../../components/ui/ConfirmDialog.vue'
import PaginationBar from '../../components/ui/PaginationBar.vue'
import {
  isDepartmentSort,
  useAdminDepartments,
  type DepartmentSort,
} from '../../composables/useAdminDepartments'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const admin = useAdminDepartments()

const pendingDelete = ref<AdminDepartmentDetail | null>(null)
const searchInput = ref('')
let debounceTimer: ReturnType<typeof setTimeout> | undefined

function readQueryState() {
  const q = route.query
  const rawLimit = Number.parseInt(String(q.limit ?? '20'), 10)
  const rawOffset = Number.parseInt(String(q.offset ?? '0'), 10)
  return {
    search: typeof q.search === 'string' ? q.search : '',
    sort: isDepartmentSort(q.sort) ? q.sort : ('code' as DepartmentSort),
    limit: Number.isFinite(rawLimit) && rawLimit > 0 ? Math.min(rawLimit, 100) : 20,
    offset: Number.isFinite(rawOffset) && rawOffset >= 0 ? rawOffset : 0,
  }
}

async function syncUrl(next: {
  search: string
  sort: DepartmentSort
  limit: number
  offset: number
}): Promise<void> {
  const query: Record<string, string> = {}
  if (next.search.trim()) query.search = next.search.trim()
  if (next.sort !== 'code') query.sort = next.sort
  if (next.limit !== 20) query.limit = String(next.limit)
  if (next.offset > 0) query.offset = String(next.offset)
  await router.replace({ query })
}

function scheduleSearch(): void {
  if (debounceTimer !== undefined) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    debounceTimer = undefined
    void syncUrl({
      search: searchInput.value,
      sort: admin.sort.value,
      limit: admin.limit.value,
      offset: 0,
    })
  }, 300)
}

function submitSearch(): void {
  if (debounceTimer !== undefined) {
    clearTimeout(debounceTimer)
    debounceTimer = undefined
  }
  void syncUrl({
    search: searchInput.value,
    sort: admin.sort.value,
    limit: admin.limit.value,
    offset: 0,
  })
}

function clearSearch(): void {
  searchInput.value = ''
  submitSearch()
}

function handleSort(nextSort: DepartmentSort): void {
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
  await admin.deleteDepartment(target.id, target.code)
}

function goNew(): void {
  void router.push({ name: 'admin-departments-new' })
}

function goEdit(dept: AdminDepartmentDetail): void {
  void router.push({ name: 'admin-departments-edit', params: { id: dept.id } })
}

function goTierLabels(): void {
  void router.push({ name: 'admin-departments-tier-labels' })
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
  <section class="admin-view" data-testid="admin-departments-view">
    <header class="view-header">
      <div>
        <h1>{{ t('admin.departments.heading') }}</h1>
        <p class="view-description">{{ t('admin.departments.description') }}</p>
      </div>
      <div class="header-actions">
        <button
          type="button"
          class="btn"
          data-testid="tier-labels-button"
          @click="goTierLabels"
        >
          {{ t('app.navTierLabels') }}
        </button>
        <button
          type="button"
          class="btn btn-primary"
          data-testid="dept-new-button"
          @click="goNew"
        >
          {{ t('admin.departments.newButton') }}
        </button>
      </div>
    </header>

    <form class="panel search-bar" data-testid="depts-search-form" @submit.prevent="submitSearch">
      <label class="search-field">
        <span>{{ t('admin.departments.searchLabel') }}</span>
        <input
          v-model="searchInput"
          type="search"
          autocomplete="off"
          data-testid="depts-search-input"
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
      data-testid="departments-loading"
    >
      <div class="skeleton-row" />
      <div class="skeleton-row" />
    </div>

    <div
      v-else-if="admin.loadError.value"
      class="panel"
      role="alert"
      data-testid="departments-error"
    >
      <p>{{ admin.loadError.value }}</p>
      <button type="button" class="btn" @click="admin.loadPage(readQueryState())">
        {{ t('admin.retry') }}
      </button>
    </div>

    <template v-else>
      <DepartmentTable
        :departments="admin.departments.value"
        :sort="admin.sort.value"
        :deleting-id="admin.deletingId.value"
        :has-search="Boolean(admin.search.value.trim())"
        @edit="goEdit"
        @delete="pendingDelete = $event"
        @sort="handleSort"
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
      :title="t('admin.departments.confirmDeleteTitle')"
      :message="t('admin.departments.confirmDeleteMessage', { code: pendingDelete?.code ?? '' })"
      :confirm-label="t('admin.delete')"
      :confirm-test-id="pendingDelete ? `dept-confirm-delete-${pendingDelete.code}` : undefined"
      :cancel-test-id="pendingDelete ? `dept-cancel-delete-${pendingDelete.code}` : undefined"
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
  border: 1px solid var(--card-border);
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
  flex: 1 1 16rem;
  display: grid;
  gap: var(--space-1);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
.search-field input {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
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
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  font-size: var(--font-size-sm);
  cursor: pointer;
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
