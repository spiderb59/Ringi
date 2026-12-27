<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { getActiveApiClient, type OpsSummaryResponse } from '../../api/client'
import { useToast } from '../../composables/useToast'
import { localizeApiError } from '../../i18n/errors'

const { t } = useI18n()
const router = useRouter()
const toast = useToast()

const loading = ref(false)
const sweeping = ref(false)
const summary = ref<OpsSummaryResponse | null>(null)

async function load(): Promise<void> {
  loading.value = true
  try {
    summary.value = await getActiveApiClient().getOpsSummary()
  } catch (err) {
    toast.showError(localizeApiError(err, t).banner)
  } finally {
    loading.value = false
  }
}

async function runSweep(): Promise<void> {
  sweeping.value = true
  try {
    const res = await getActiveApiClient().triggerReminderSweep()
    toast.showSuccess(t('ops.sweepDone', { count: res.dispatched }))
    await load()
  } catch (err) {
    toast.showError(localizeApiError(err, t).banner)
  } finally {
    sweeping.value = false
  }
}

onMounted(() => {
  void load()
})
</script>

<template>
  <section class="page" data-testid="ops-dashboard-view">
    <header class="page-header">
      <div>
        <h1 class="page-title">{{ t('ops.title') }}</h1>
        <p class="page-subtitle">{{ t('ops.subtitle') }}</p>
      </div>
      <div class="header-actions">
        <button
          type="button"
          class="btn"
          :disabled="sweeping"
          data-testid="ops-sweep-btn"
          @click="runSweep"
        >
          {{ t('ops.sweepReminders') }}
        </button>
        <button type="button" class="btn btn-primary" @click="router.push('/admin/audit')">
          {{ t('ops.openAudit') }}
        </button>
      </div>
    </header>

    <div v-if="loading && !summary" class="panel">{{ t('workflow.loading') }}</div>
    <div v-else-if="summary" class="metric-grid" data-testid="ops-metrics">
      <div class="panel metric-card">
        <span class="metric-label">{{ t('ops.inReview') }}</span>
        <strong class="metric-value mono">{{ summary.in_review_requests }}</strong>
      </div>
      <div class="panel metric-card" :class="{ 'metric-alert': summary.stale_steps > 0 }">
        <span class="metric-label">{{ t('ops.staleSteps') }}</span>
        <strong class="metric-value mono">{{ summary.stale_steps }}</strong>
      </div>
      <div
        class="panel metric-card"
        :class="{ 'metric-alert': summary.departments_missing_leaders > 0 }"
      >
        <span class="metric-label">{{ t('ops.missingLeaders') }}</span>
        <strong class="metric-value mono">{{ summary.departments_missing_leaders }}</strong>
      </div>
      <div class="panel metric-card">
        <span class="metric-label">{{ t('ops.activeUsers') }}</span>
        <strong class="metric-value mono">{{ summary.active_users }}</strong>
      </div>
      <div class="panel metric-card">
        <span class="metric-label">{{ t('ops.auditCount') }}</span>
        <strong class="metric-value mono">{{ summary.audit_event_count }}</strong>
      </div>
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
.header-actions {
  display: flex;
  gap: var(--space-2);
}
.metric-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(12rem, 1fr));
  gap: var(--space-4);
}
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.metric-card {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.metric-alert {
  border-color: var(--color-border-alert);
}
.metric-label {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  font-weight: 600;
}
.metric-value {
  font-size: var(--font-size-2xl);
  color: var(--color-text-primary);
}
.mono {
  font-family: var(--font-mono);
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
</style>
