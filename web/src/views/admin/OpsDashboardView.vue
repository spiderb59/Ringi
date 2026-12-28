<script setup lang="ts">
import { onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAdminOps } from '../../composables/useAdminOps'

const { t } = useI18n()
const router = useRouter()
const ops = useAdminOps()

onMounted(() => {
  void ops.load()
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
          :disabled="ops.sweeping.value"
          data-testid="ops-sweep-btn"
          @click="ops.runSweep"
        >
          {{ t('ops.sweepReminders') }}
        </button>
        <button type="button" class="btn btn-primary" @click="router.push('/admin/audit')">
          {{ t('ops.openAudit') }}
        </button>
      </div>
    </header>

    <div
      v-if="ops.loading.value && !ops.summary.value"
      class="panel"
      aria-busy="true"
      aria-live="polite"
    >
      {{ t('workflow.loading') }}
    </div>
    <div
      v-else-if="ops.loadError.value && !ops.summary.value"
      class="panel error-panel"
      role="alert"
    >
      <p>{{ ops.loadError.value }}</p>
      <button type="button" class="btn" @click="ops.load">{{ t('admin.retry') }}</button>
    </div>
    <div v-else-if="ops.summary.value" class="metric-grid" data-testid="ops-metrics">
      <div class="panel metric-card">
        <span class="metric-label">{{ t('ops.inReview') }}</span>
        <strong class="metric-value mono">{{ ops.summary.value.in_review_requests }}</strong>
      </div>
      <div class="panel metric-card" :class="{ 'metric-alert': ops.summary.value.stale_steps > 0 }">
        <span class="metric-label">
          <span v-if="ops.summary.value.stale_steps > 0" class="alert-glyph" aria-hidden="true"
            >▲</span
          >
          {{ t('ops.staleSteps') }}
        </span>
        <strong class="metric-value mono">{{ ops.summary.value.stale_steps }}</strong>
      </div>
      <div
        class="panel metric-card"
        :class="{ 'metric-alert': ops.summary.value.departments_missing_leaders > 0 }"
      >
        <span class="metric-label">
          <span
            v-if="ops.summary.value.departments_missing_leaders > 0"
            class="alert-glyph"
            aria-hidden="true"
            >▲</span
          >
          {{ t('ops.missingLeaders') }}
        </span>
        <strong class="metric-value mono">{{
          ops.summary.value.departments_missing_leaders
        }}</strong>
      </div>
      <div class="panel metric-card">
        <span class="metric-label">{{ t('ops.activeUsers') }}</span>
        <strong class="metric-value mono">{{ ops.summary.value.active_users }}</strong>
      </div>
      <div class="panel metric-card">
        <span class="metric-label">{{ t('ops.auditCount') }}</span>
        <strong class="metric-value mono">{{ ops.summary.value.audit_event_count }}</strong>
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
  flex-wrap: wrap;
  gap: var(--space-2);
}
.metric-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(var(--size-metric-min), 1fr));
  gap: var(--space-4);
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
.metric-card {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.metric-alert {
  border-color: var(--color-border-alert);
}
.metric-label {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  font-weight: 600;
}
.alert-glyph {
  color: var(--color-status-alert);
  line-height: 1;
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
.btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>
