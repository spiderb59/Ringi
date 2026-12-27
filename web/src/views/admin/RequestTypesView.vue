<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import type { RequestTypeSummary } from '../../api/client'
import RequestTypeTable from '../../components/admin/request-types/RequestTypeTable.vue'
import ConfirmDialog from '../../components/ui/ConfirmDialog.vue'
import PaginationBar from '../../components/ui/PaginationBar.vue'
import {
  isRequestTypeSort,
  useAdminRequestTypes,
  type RequestTypeSort,
} from '../../composables/useAdminRequestTypes'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const {
  requestTypes,
  total,
  limit,
  offset,
  sort,
  search,
  loading,
  loadError,
  deletingId,
  loadPage,
  deleteRequestType,
} = useAdminRequestTypes()

const searchInput = ref('')
const pendingDelete = ref<RequestTypeSummary | null>(null)

function readQuery() {
  const rawSort = route.query.sort
  const qSort: RequestTypeSort = isRequestTypeSort(rawSort) ? rawSort : 'code'
  const rawSearch = typeof route.query.search === 'string' ? route.query.search : ''
  const rawLimit = Number(route.query.limit)
  const rawOffset = Number(route.query.offset)
  return {
    search: rawSearch,
    sort: qSort,
    limit: Number.isFinite(rawLimit) && rawLimit >= 1 && rawLimit <= 100 ? rawLimit : 20,
    offset: Number.isFinite(rawOffset) && rawOffset >= 0 ? rawOffset : 0,
  }
}

async function syncAndLoad(patch: {
  search?: string
  sort?: RequestTypeSort
  limit?: number
  offset?: number
}): Promise<void> {
  const next = {
    search: patch.search ?? search.value,
    sort: patch.sort ?? sort.value,
    limit: patch.limit ?? limit.value,
    offset: patch.offset ?? offset.value,
  }
  await router.replace({
    query: {
      ...(next.search ? { search: next.search } : {}),
      ...(next.sort !== 'code' ? { sort: next.sort } : {}),
      ...(next.limit !== 20 ? { limit: String(next.limit) } : {}),
      ...(next.offset > 0 ? { offset: String(next.offset) } : {}),
    },
  })
  await loadPage(next)
}

function handleSort(key: 'code' | 'name'): void {
  const next: RequestTypeSort = sort.value === key ? `-${key}` : key
  void syncAndLoad({ sort: next, offset: 0 })
}

async function confirmDelete(): Promise<void> {
  if (!pendingDelete.value) return
  const target = pendingDelete.value
  pendingDelete.value = null
  await deleteRequestType(target)
}

onMounted(async () => {
  const q = readQuery()
  searchInput.value = q.search
  await loadPage(q)
})
</script>

<template>
  <section class="admin-page" data-testid="admin-request-types-view">
    <header class="page-header">
      <div>
        <h1>{{ t('admin.requestTypes.heading') }}</h1>
        <p class="page-subtitle">{{ t('admin.requestTypes.subtitle') }}</p>
      </div>
      <button
        type="button"
        class="btn-primary"
        data-testid="request-type-new-button"
        @click="router.push('/admin/request-types/new')"
      >
        {{ t('admin.requestTypes.newButton') }}
      </button>
    </header>

    <form
      class="search-bar"
      data-testid="request-types-search-form"
      @submit.prevent="syncAndLoad({ search: searchInput.trim(), offset: 0 })"
    >
      <label class="sr-only" for="rt-search">{{ t('admin.requestTypes.searchPlaceholder') }}</label>
      <input
        id="rt-search"
        v-model="searchInput"
        type="search"
        maxlength="100"
        :placeholder="t('admin.requestTypes.searchPlaceholder')"
        data-testid="request-types-search-input"
      />
      <button type="submit" class="btn-secondary">{{ t('admin.requestTypes.searchButton') }}</button>
    </form>

    <div
      v-if="loading"
      class="state-box"
      aria-busy="true"
      data-testid="request-types-loading"
    >
      {{ t('admin.requestTypes.loading') }}
    </div>
    <div
      v-else-if="loadError"
      class="state-box state-error"
      role="alert"
      data-testid="request-types-error"
    >
      <p>{{ loadError }}</p>
      <button type="button" class="btn-secondary" @click="loadPage()">
        {{ t('admin.requestTypes.retryButton') }}
      </button>
    </div>
    <div
      v-else-if="requestTypes.length === 0"
      class="state-box"
      data-testid="request-types-empty"
    >
      <p>{{ t('admin.requestTypes.empty') }}</p>
    </div>
    <template v-else>
      <RequestTypeTable
        :request-types="requestTypes"
        :sort="sort"
        :deleting-id="deletingId"
        @sort="handleSort"
        @edit="(rt) => router.push(`/admin/request-types/${rt.id}/edit`)"
        @edit-chain="(rt) => router.push(`/admin/request-types/${rt.id}/chain`)"
        @delete="(rt) => (pendingDelete = rt)"
      />
      <PaginationBar
        :total="total"
        :limit="limit"
        :offset="offset"
        @update:page="(page) => syncAndLoad({ offset: (page - 1) * limit })"
        @update:limit="(next) => syncAndLoad({ limit: next, offset: 0 })"
      />
    </template>

    <ConfirmDialog
      :open="pendingDelete !== null"
      :title="t('admin.requestTypes.deleteConfirmTitle')"
      :message="t('admin.requestTypes.deleteConfirmBody', { code: pendingDelete?.code ?? '' })"
      :confirm-label="t('admin.requestTypes.deleteAction')"
      :cancel-label="t('admin.requestTypes.cancelButton')"
      danger
      confirm-test-id="request-type-confirm-delete"
      @confirm="confirmDelete"
      @cancel="pendingDelete = null"
    />
  </section>
</template>

<style scoped>
.admin-page {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: var(--space-4);
}

.page-header h1 {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-2xl);
  color: var(--color-text-accent);
}

.page-subtitle {
  margin: var(--space-1) 0 0;
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
}

.search-bar {
  display: flex;
  gap: var(--space-2);
  padding: var(--space-4);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  background: var(--card-bg);
}

.search-bar input {
  flex: 1;
  min-width: 0;
  padding: var(--input-padding-y) var(--input-padding-x);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  background: var(--input-bg);
  color: var(--color-text-primary);
}

.state-box {
  padding: var(--space-6);
  text-align: center;
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  background: var(--card-bg);
  color: var(--color-text-muted);
}

.state-error {
  border-color: var(--color-border-alert);
  color: var(--color-status-alert);
}

.btn-primary,
.btn-secondary {
  padding: var(--button-padding-y) var(--button-padding-x);
  border-radius: var(--button-radius);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}

.btn-primary {
  border: 1px solid var(--button-primary-bg);
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
}

.btn-secondary {
  border: 1px solid var(--button-border);
  background: var(--button-bg);
  color: var(--button-fg);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
}
</style>
