<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getActiveApiClient, type AuditEventItem } from '../../api/client'
import PaginationBar from '../../components/ui/PaginationBar.vue'
import { useFormatters } from '../../composables/useFormatters'
import { useToast } from '../../composables/useToast'
import { localizeApiError } from '../../i18n/errors'

const { t } = useI18n()
const fmt = useFormatters()
const toast = useToast()

const loading = ref(false)
const events = ref<AuditEventItem[]>([])
const total = ref(0)
const limit = ref(20)
const offset = ref(0)
const eventTypeFilter = ref('')

async function reload(): Promise<void> {
  loading.value = true
  try {
    const res = await getActiveApiClient().listAuditEvents({
      event_type: eventTypeFilter.value.trim() || undefined,
      limit: limit.value,
      offset: offset.value,
    })
    events.value = res.events
    total.value = res.total
  } catch (err) {
    toast.showError(localizeApiError(err, t).banner)
  } finally {
    loading.value = false
  }
}

function applyFilter(): void {
  offset.value = 0
  void reload()
}

function clearFilter(): void {
  eventTypeFilter.value = ''
  offset.value = 0
  void reload()
}

function exportCsv(): void {
  const qs = eventTypeFilter.value.trim()
    ? `?event_type=${encodeURIComponent(eventTypeFilter.value.trim())}`
    : ''
  window.location.href = `/api/v1/admin/audit-events/export.csv${qs}`
}

function onOffset(next: number): void {
  offset.value = next
  void reload()
}

function onLimit(next: number): void {
  limit.value = next
  offset.value = 0
  void reload()
}

onMounted(() => {
  void reload()
})
</script>

<template>
  <section class="page" data-testid="audit-explorer-view">
    <header class="page-header">
      <div>
        <h1 class="page-title">{{ t('audit.title') }}</h1>
        <p class="page-subtitle">{{ t('audit.subtitle') }}</p>
      </div>
      <button
        type="button"
        class="btn btn-primary"
        data-testid="audit-export-btn"
        @click="exportCsv"
      >
        {{ t('audit.exportCsv') }}
      </button>
    </header>

    <form class="panel search-bar" @submit.prevent="applyFilter">
      <label class="search-field">
        <span class="search-label">{{ t('audit.eventTypeLabel') }}</span>
        <input
          v-model="eventTypeFilter"
          type="search"
          class="input"
          :placeholder="t('audit.eventTypePlaceholder')"
          data-testid="audit-event-filter"
        />
      </label>
      <div class="search-actions">
        <button type="submit" class="btn">{{ t('workflow.applyFilters') }}</button>
        <button type="button" class="btn btn-ghost" @click="clearFilter">
          {{ t('common.clearFilters') }}
        </button>
      </div>
    </form>

    <div class="panel table-panel" :aria-busy="loading">
      <div v-if="events.length === 0" class="empty-state">{{ t('audit.empty') }}</div>
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>{{ t('audit.colTime') }}</th>
              <th>{{ t('audit.colEvent') }}</th>
              <th>{{ t('audit.colActor') }}</th>
              <th>{{ t('audit.colEntity') }}</th>
              <th>{{ t('audit.colRequestId') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="ev in events" :key="ev.public_id">
              <td class="mono">{{ fmt.dateTime(ev.occurred_at) }}</td>
              <td class="mono">{{ ev.event_type }}</td>
              <td>{{ ev.actor_kind }}</td>
              <td class="mono">{{ ev.entity_type }}</td>
              <td class="mono">{{ ev.request_id || '—' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <PaginationBar
        v-if="total > 0"
        :total="total"
        :limit="limit"
        :offset="offset"
        @update:offset="onOffset"
        @update:limit="onLimit"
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
.empty-state {
  padding: var(--space-8);
  text-align: center;
  color: var(--color-text-muted);
}
.btn {
  min-height: var(--size-control-min-h);
  padding: var(--button-padding-y) var(--button-padding-x);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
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
