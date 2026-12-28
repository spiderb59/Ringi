<script setup lang="ts">
import { onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import PaginationBar from '../../components/ui/PaginationBar.vue'
import { useAuditExplorer } from '../../composables/useAuditExplorer'
import { useFormatters } from '../../composables/useFormatters'

const { t } = useI18n()
const fmt = useFormatters()
const audit = useAuditExplorer()

function exportCsv(): void {
  window.location.href = audit.buildExportUrl()
}

onMounted(() => {
  void audit.reload()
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

    <form class="panel search-bar" @submit.prevent="audit.applyFilter">
      <label class="search-field">
        <span class="search-label">{{ t('audit.eventTypeLabel') }}</span>
        <input
          v-model="audit.eventTypeFilter.value"
          type="search"
          class="input"
          :placeholder="t('audit.eventTypePlaceholder')"
          data-testid="audit-event-filter"
        />
      </label>
      <div class="search-actions">
        <button type="submit" class="btn">{{ t('workflow.applyFilters') }}</button>
        <button type="button" class="btn btn-ghost" @click="audit.clearFilter">
          {{ t('common.clearFilters') }}
        </button>
      </div>
    </form>

    <div v-if="audit.loadError.value" class="panel error-panel" role="alert">
      <p>{{ audit.loadError.value }}</p>
      <button type="button" class="btn" @click="audit.reload">{{ t('admin.retry') }}</button>
    </div>

    <div class="panel table-panel" :aria-busy="audit.loading.value">
      <div v-if="audit.loading.value && audit.events.value.length === 0" class="empty-state">
        {{ t('workflow.loading') }}
      </div>
      <div v-else-if="audit.events.value.length === 0" class="empty-state">
        <p>{{ t('audit.empty') }}</p>
        <button v-if="audit.hasFilter.value" type="button" class="btn" @click="audit.clearFilter">
          {{ t('common.clearFilters') }}
        </button>
      </div>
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
            <tr v-for="ev in audit.events.value" :key="ev.public_id">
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
        v-if="audit.total.value > 0"
        :total="audit.total.value"
        :limit="audit.limit.value"
        :offset="audit.offset.value"
        @update:page="audit.setPage"
        @update:limit="audit.setLimit"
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
  border: var(--input-border-line);
  border-radius: var(--input-radius);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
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
  border-bottom: var(--table-border-line);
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
