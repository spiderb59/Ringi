<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import type { RequestStatus } from '../api/client'
import StatusBadge from '../components/ui/StatusBadge.vue'
import PaginationBar from '../components/ui/PaginationBar.vue'
import { useWorkflow, type RequestListScope } from '../composables/useWorkflow'
import { useFormatters } from '../composables/useFormatters'

const props = defineProps<{
  scope: RequestListScope
}>()

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const wf = useWorkflow()
const fmt = useFormatters()

const search = ref(typeof route.query.search === 'string' ? route.query.search : '')
const statusFilter = ref<string>(typeof route.query.status === 'string' ? route.query.status : '')
const limit = ref(Number(route.query.limit) || 20)
const offset = ref(Number(route.query.offset) || 0)

const heading = computed(() => {
  if (props.scope === 'watched') return t('workflow.watchedTitle')
  if (props.scope === 'department') return t('workflow.departmentTitle')
  return t('workflow.myTitle')
})

const subtitle = computed(() => {
  if (props.scope === 'watched') return t('workflow.watchedSubtitle')
  if (props.scope === 'department') return t('workflow.departmentSubtitle')
  return t('workflow.mySubtitle')
})

const currentLocale = computed<'ja' | 'en'>(() => (locale.value === 'en' ? 'en' : 'ja'))

async function reload(): Promise<void> {
  await wf.fetchList(props.scope, {
    search: search.value.trim() || undefined,
    status: (statusFilter.value || undefined) as RequestStatus | undefined,
    limit: limit.value,
    offset: offset.value,
  })
}

function applyFilters(): void {
  offset.value = 0
  void router.replace({
    query: {
      ...(search.value.trim() ? { search: search.value.trim() } : {}),
      ...(statusFilter.value ? { status: statusFilter.value } : {}),
      limit: String(limit.value),
      offset: '0',
    },
  })
  void reload()
}

function clearFilters(): void {
  search.value = ''
  statusFilter.value = ''
  offset.value = 0
  void router.replace({ query: {} })
  void reload()
}

function onPageChange(nextOffset: number): void {
  offset.value = nextOffset
  void reload()
}

function onLimitChange(nextLimit: number): void {
  limit.value = nextLimit
  offset.value = 0
  void reload()
}

function formatYen(amount: number | null | undefined): string {
  if (amount == null) return '—'
  return `¥${amount.toLocaleString(currentLocale.value === 'ja' ? 'ja-JP' : 'en-US')}`
}

watch(
  () => props.scope,
  () => {
    offset.value = 0
    void reload()
  },
)

onMounted(() => {
  void reload()
})
</script>

<template>
  <section class="page" :data-testid="`requests-list-${scope}`">
    <header class="page-header">
      <div>
        <h1 class="page-title">{{ heading }}</h1>
        <p class="page-subtitle">{{ subtitle }}</p>
      </div>
      <button
        type="button"
        class="btn btn-primary"
        data-testid="requests-new-btn"
        @click="router.push('/requests/new')"
      >
        {{ t('workflow.newRequest') }}
      </button>
    </header>

    <form class="panel search-bar" @submit.prevent="applyFilters">
      <label class="search-field">
        <span class="search-label">{{ t('workflow.searchLabel') }}</span>
        <input
          v-model="search"
          type="search"
          class="input"
          :placeholder="t('workflow.searchPlaceholder')"
          data-testid="requests-search-input"
        />
      </label>
      <label class="search-field">
        <span class="search-label">{{ t('workflow.colStatus') }}</span>
        <select v-model="statusFilter" class="input" data-testid="requests-status-filter">
          <option value="">{{ t('workflow.allStatuses') }}</option>
          <option value="draft">{{ t('status.draft') }}</option>
          <option value="in_review">{{ t('status.in_review') }}</option>
          <option value="returned">{{ t('status.returned') }}</option>
          <option value="approved">{{ t('status.approved') }}</option>
          <option value="rejected">{{ t('status.rejected') }}</option>
          <option value="withdrawn">{{ t('status.withdrawn') }}</option>
        </select>
      </label>
      <div class="search-actions">
        <button type="submit" class="btn">{{ t('workflow.applyFilters') }}</button>
        <button type="button" class="btn btn-ghost" @click="clearFilters">
          {{ t('common.clearFilters') }}
        </button>
      </div>
    </form>

    <div class="panel table-panel" :aria-busy="wf.loading.value">
      <div v-if="wf.loading.value && wf.listItems.value.length === 0" class="empty-state">
        {{ t('workflow.loading') }}
      </div>
      <div
        v-else-if="wf.listItems.value.length === 0"
        class="empty-state"
        data-testid="requests-empty"
      >
        <p>{{ t('workflow.listEmpty') }}</p>
        <button type="button" class="btn" @click="clearFilters">
          {{ t('common.clearFilters') }}
        </button>
      </div>
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>{{ t('workflow.colNumber') }}</th>
              <th>{{ t('workflow.colTitle') }}</th>
              <th>{{ t('workflow.colAmount') }}</th>
              <th>{{ t('workflow.colStatus') }}</th>
              <th>{{ t('workflow.colCycle') }}</th>
              <th>{{ t('workflow.colUpdated') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="item in wf.listItems.value"
              :key="item.id"
              :data-testid="`request-row-${item.id}`"
            >
              <td class="mono">#{{ item.request_number }}</td>
              <td>
                <button
                  type="button"
                  class="link-btn"
                  @click="router.push(`/requests/${encodeURIComponent(item.id)}`)"
                >
                  {{ item.title }}
                </button>
              </td>
              <td class="mono">{{ formatYen(item.amount_yen) }}</td>
              <td><StatusBadge :status="item.status" /></td>
              <td class="mono">{{ item.cycle }}</td>
              <td class="mono">{{ fmt.dateTime(item.updated_at) }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <PaginationBar
        v-if="wf.listTotal.value > 0"
        :total="wf.listTotal.value"
        :limit="limit"
        :offset="offset"
        @update:offset="onPageChange"
        @update:limit="onLimitChange"
      />
    </div>
  </section>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: var(--space-4);
  flex-wrap: wrap;
}

.page-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
  color: var(--color-text-accent);
}

.page-subtitle {
  margin: var(--space-1) 0 0;
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.search-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: var(--space-3);
}

.search-field {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  flex: 1;
  min-width: var(--size-menu-min);
}

.search-label {
  font-size: var(--font-size-xs);
  font-weight: 600;
  color: var(--color-text-muted);
}

.search-actions {
  display: flex;
  gap: var(--space-2);
}

.input {
  min-height: var(--size-control-min-h);
  padding: var(--input-padding-y) var(--input-padding-x);
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
}

.table-panel {
  padding: 0;
  overflow: hidden;
}

.table-wrap {
  overflow-x: auto;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--font-size-sm);
}

.data-table th,
.data-table td {
  padding: var(--space-3) var(--space-4);
  text-align: left;
  border-bottom: 1px solid var(--color-border-default);
}

.data-table th {
  font-size: var(--font-size-xs);
  font-weight: 700;
  color: var(--color-text-muted);
  text-transform: uppercase;
  background: var(--color-bg-canvas);
}

.mono {
  font-family: var(--font-mono);
  white-space: nowrap;
}

.link-btn {
  border: none;
  background: transparent;
  padding: 0;
  color: var(--color-text-accent);
  font-weight: 600;
  cursor: pointer;
}

.link-btn:hover {
  text-decoration: underline;
}

.empty-state {
  padding: var(--space-8);
  text-align: center;
  color: var(--color-text-muted);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-3);
}

.btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  color: var(--button-fg);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}

.btn-primary {
  background: var(--button-primary-bg);
  border-color: var(--button-primary-bg);
  color: var(--button-primary-fg);
}

.btn-ghost {
  background: transparent;
  border-color: transparent;
  color: var(--color-text-muted);
}
</style>
