<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import type { PendingRequestItem } from '../api/client'
import DecisionModal, { type DecisionAction } from '../components/ui/DecisionModal.vue'
import PaginationBar from '../components/ui/PaginationBar.vue'
import StatusBadge from '../components/ui/StatusBadge.vue'
import { useFormatters } from '../composables/useFormatters'
import { useLocalized } from '../composables/useLocalized'
import { useWorkflow } from '../composables/useWorkflow'
import { DEFAULT_PAGE_SIZE } from '../constants/limits'
import { formatWaitTime, sortOldestWaitingFirst } from '../utils/waitTime'

const { t } = useI18n()
const router = useRouter()
const wf = useWorkflow()
const fmt = useFormatters()
const { currentLocale } = useLocalized()

const limit = ref(DEFAULT_PAGE_SIZE)
const offset = ref(0)

const modalOpen = ref(false)
const modalAction = ref<DecisionAction>('approve')
const activeItem = ref<PendingRequestItem | null>(null)

const sortedItems = computed(() =>
  sortOldestWaitingFirst(
    wf.pendingItems.value.map((it) => ({ ...it, activated_at: it.pending_activated_at })),
  ),
)

async function reload(): Promise<void> {
  await wf.fetchPending(limit.value, offset.value)
}

function onPageChange(page: number): void {
  offset.value = Math.max(0, (page - 1) * limit.value)
  void reload()
}

function onLimitChange(nextLimit: number): void {
  limit.value = nextLimit
  offset.value = 0
  void reload()
}

function openDecision(item: PendingRequestItem, action: DecisionAction): void {
  activeItem.value = item
  modalAction.value = action
  modalOpen.value = true
}

async function confirmDecision(comment: string): Promise<void> {
  const item = activeItem.value
  if (!item || modalAction.value === 'withdraw') return
  const res = await wf.actOnStep(item.id, item.pending_step_id, modalAction.value, comment)
  if (res) {
    modalOpen.value = false
    activeItem.value = null
    await reload()
  }
}

function openDetail(id: string): void {
  void router.push(`/requests/${encodeURIComponent(id)}`)
}

function waitInfo(item: PendingRequestItem) {
  return formatWaitTime(item.pending_activated_at, currentLocale.value)
}

function stepName(item: PendingRequestItem): string {
  return t('workflow.stepPositionLabel', { pos: item.pending_step_position })
}

onMounted(() => {
  void reload()
})
</script>

<template>
  <section class="page" data-testid="pending-dashboard-view">
    <header class="page-header">
      <div>
        <h1 class="page-title">{{ t('workflow.pendingTitle') }}</h1>
        <p class="page-subtitle">{{ t('workflow.pendingSubtitle') }}</p>
      </div>
      <button
        type="button"
        class="btn btn-primary"
        data-testid="pending-new-request-btn"
        @click="router.push('/requests/new')"
      >
        {{ t('workflow.newRequest') }}
      </button>
    </header>

    <div v-if="wf.error.value" class="panel error-panel" role="alert" data-testid="pending-error">
      <p>{{ wf.error.value }}</p>
      <button type="button" class="btn" @click="reload">{{ t('workflow.retry') }}</button>
    </div>

    <div class="panel table-panel" :aria-busy="wf.loading.value">
      <div v-if="wf.loading.value && sortedItems.length === 0" class="empty-state">
        {{ t('workflow.loading') }}
      </div>
      <div v-else-if="sortedItems.length === 0" class="empty-state" data-testid="pending-empty">
        <p>{{ t('workflow.pendingEmpty') }}</p>
        <button type="button" class="btn" @click="router.push('/requests')">
          {{ t('workflow.goToMyRequests') }}
        </button>
      </div>
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>{{ t('workflow.colNumber') }}</th>
              <th>{{ t('workflow.colTitle') }}</th>
              <th>{{ t('workflow.colStep') }}</th>
              <th>{{ t('workflow.colAmount') }}</th>
              <th>{{ t('workflow.colWait') }}</th>
              <th>{{ t('workflow.colStatus') }}</th>
              <th>{{ t('workflow.colActions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="item in sortedItems"
              :key="item.pending_step_id"
              :data-testid="`pending-row-${item.id}`"
            >
              <td class="mono">#{{ item.request_number }}</td>
              <td>
                <button type="button" class="link-btn" @click="openDetail(item.id)">
                  {{ item.title }}
                </button>
              </td>
              <td>{{ stepName(item) }}</td>
              <td class="mono">{{ fmt.currencyYen(item.amount_yen) }}</td>
              <td>
                <span
                  class="wait-chip"
                  :class="{ 'wait-chip-stale': waitInfo(item).stale }"
                  :data-testid="`wait-time-${item.id}`"
                >
                  <span v-if="waitInfo(item).stale" class="stale-glyph" aria-hidden="true">▲</span>
                  <span>{{ waitInfo(item).label }}</span>
                </span>
              </td>
              <td><StatusBadge :status="item.status" /></td>
              <td class="actions-cell">
                <button
                  type="button"
                  class="btn btn-sm btn-primary"
                  :data-testid="`pending-approve-${item.id}`"
                  @click="openDecision(item, 'approve')"
                >
                  {{ t('workflow.approve') }}
                </button>
                <button
                  type="button"
                  class="btn btn-sm"
                  :data-testid="`pending-return-${item.id}`"
                  @click="openDecision(item, 'return')"
                >
                  {{ t('workflow.return') }}
                </button>
                <button
                  type="button"
                  class="btn btn-sm btn-danger-outline"
                  :data-testid="`pending-reject-${item.id}`"
                  @click="openDecision(item, 'reject')"
                >
                  {{ t('workflow.reject') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <PaginationBar
        v-if="wf.pendingTotal.value > 0"
        :total="wf.pendingTotal.value"
        :limit="limit"
        :offset="offset"
        @update:page="onPageChange"
        @update:limit="onLimitChange"
      />
    </div>

    <DecisionModal
      :open="modalOpen"
      :action="modalAction"
      :title="activeItem?.title ?? ''"
      :busy="wf.saving.value"
      @confirm="confirmDecision"
      @cancel="modalOpen = false"
    />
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
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.error-panel {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-3);
  border-color: var(--color-border-alert);
  color: var(--color-status-alert);
}

.error-panel p {
  margin: 0;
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
  border-bottom: var(--table-border-line);
  vertical-align: middle;
}

.data-table th {
  font-size: var(--font-size-xs);
  font-weight: 700;
  letter-spacing: var(--tracking-tight);
  color: var(--color-text-muted);
  text-transform: uppercase;
  background: var(--table-header-bg);
  position: sticky;
  top: 0;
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
  text-align: left;
}

.link-btn:hover {
  text-decoration: underline;
}

.wait-chip {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  padding: var(--badge-padding-y) var(--space-2);
  border-radius: var(--badge-radius);
  background: var(--badge-bg);
  color: var(--color-text-primary);
  font-size: var(--font-size-xs);
  font-family: var(--font-mono);
  white-space: nowrap;
}

.stale-glyph {
  line-height: 1;
}

.wait-chip-stale {
  color: var(--color-status-alert);
  border: var(--border-width-thin) solid var(--color-border-alert);
  background: var(--color-bg-surface);
  font-weight: 700;
}

.actions-cell {
  display: flex;
  gap: var(--space-1);
  flex-wrap: nowrap;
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

.empty-state p {
  margin: 0;
}

.btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  color: var(--button-fg);
  font-family: var(--font-ui);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}

.btn-sm {
  min-height: auto;
  padding: var(--space-1) var(--space-2);
  font-size: var(--font-size-xs);
}

.btn-primary {
  background: var(--button-primary-bg);
  border-color: var(--button-primary-bg);
  color: var(--button-primary-fg);
}

.btn-danger-outline {
  color: var(--color-status-alert);
  border-color: var(--color-border-alert);
}
</style>
