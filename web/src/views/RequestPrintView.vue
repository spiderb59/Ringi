<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import StatusBadge from '../components/ui/StatusBadge.vue'
import { useFormatters } from '../composables/useFormatters'
import { useLocalized } from '../composables/useLocalized'
import { useWorkflow } from '../composables/useWorkflow'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const wf = useWorkflow()
const fmt = useFormatters()
const { pick } = useLocalized()

const requestId = computed(() => String(route.params.id ?? ''))
const req = computed(() => wf.detail.value)
const activeCycleSteps = computed(
  () => req.value?.steps.filter((s) => s.cycle === req.value?.cycle) ?? [],
)

function triggerPrint(): void {
  window.print()
}

onMounted(() => {
  void wf.fetchPrint(requestId.value)
})
</script>

<template>
  <section class="print-page" data-testid="request-print-view">
    <div class="no-print toolbar">
      <button
        type="button"
        class="btn"
        @click="router.push(`/requests/${encodeURIComponent(requestId)}`)"
      >
        {{ t('workflow.backToDetail') }}
      </button>
      <button
        v-if="req"
        type="button"
        class="btn btn-primary"
        data-testid="print-trigger-btn"
        @click="triggerPrint"
      >
        {{ t('workflow.printNow') }}
      </button>
    </div>

    <div v-if="wf.loading.value" class="sheet" aria-busy="true" aria-live="polite">
      {{ t('workflow.loading') }}
    </div>
    <div
      v-else-if="!req"
      class="sheet guard-panel"
      role="alert"
      data-testid="print-undecided-guard"
    >
      <h1>{{ t('workflow.printUnavailableTitle') }}</h1>
      <p>{{ wf.error.value || t('workflow.printUnavailableBody') }}</p>
    </div>

    <article v-else class="sheet" data-testid="print-sheet">
      <header class="sheet-header">
        <div>
          <p class="sheet-kicker">{{ t('workflow.printSheetKicker') }}</p>
          <h1 class="sheet-title">{{ req.title }}</h1>
        </div>
        <div class="sheet-meta mono">
          <div>#{{ req.request_number }}</div>
          <StatusBadge :status="req.status" />
        </div>
      </header>

      <dl class="sheet-grid">
        <div>
          <dt>{{ t('workflow.colAmount') }}</dt>
          <dd class="mono">{{ fmt.currencyYen(req.amount_yen) }}</dd>
        </div>
        <div>
          <dt>{{ t('workflow.colDecidedAt') }}</dt>
          <dd class="mono">{{ fmt.dateTime(req.decided_at, '—') }}</dd>
        </div>
      </dl>

      <section class="sheet-section">
        <h2>{{ t('workflow.fieldDetails') }}</h2>
        <p class="details-body">{{ req.details || '—' }}</p>
      </section>

      <section class="sheet-section">
        <h2>{{ t('workflow.stampGridTitle') }}</h2>
        <div class="stamp-grid">
          <div v-for="st in activeCycleSteps" :key="st.id" class="stamp-cell">
            <div class="stamp-label">{{ pick(st, 'name') }}</div>
            <div class="stamp-mark">
              <StatusBadge :status="st.status" />
            </div>
            <div class="stamp-date mono">{{ fmt.dateTime(st.decided_at, '—') }}</div>
          </div>
        </div>
      </section>
    </article>
  </section>
</template>

<style scoped>
.print-page {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.toolbar {
  display: flex;
  justify-content: space-between;
  gap: var(--space-2);
}

.sheet {
  background: var(--print-sheet-bg);
  color: var(--print-sheet-fg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--space-8);
}

.guard-panel {
  border-color: var(--color-border-alert);
  color: var(--color-status-alert);
}

.sheet-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: var(--space-4);
  flex-wrap: wrap;
  border-bottom: var(--print-rule-strong);
  padding-bottom: var(--space-4);
  margin-bottom: var(--space-6);
}

.sheet-kicker {
  margin: 0;
  font-size: var(--font-size-xs);
  letter-spacing: var(--tracking-caps);
  color: var(--color-text-muted);
  text-transform: uppercase;
}

.sheet-title {
  margin: var(--space-1) 0 0;
  font-family: var(--font-display);
  font-size: var(--font-size-xl);
}

.sheet-meta {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: var(--space-2);
}

.sheet-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-4);
  margin: 0 0 var(--space-6);
}

.sheet-grid dt {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.sheet-grid dd {
  margin: var(--space-1) 0 0;
  font-weight: 600;
}

.sheet-section {
  margin-top: var(--space-6);
}

.sheet-section h2 {
  font-size: var(--font-size-sm);
  color: var(--color-text-accent);
  border-bottom: var(--table-border-line);
  padding-bottom: var(--space-1);
}

.details-body {
  white-space: pre-wrap;
}

.stamp-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(var(--print-stamp-min), 1fr));
  gap: var(--space-3);
  margin-top: var(--space-3);
}

.stamp-cell {
  border: var(--print-rule-cell);
  padding: var(--space-3);
  text-align: center;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  break-inside: avoid;
}

.stamp-label {
  font-size: var(--font-size-xs);
  font-weight: 700;
}

.stamp-date {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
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

@media (max-width: 56.25em) {
  .sheet {
    padding: var(--space-4);
  }
  .sheet-grid {
    grid-template-columns: 1fr;
  }
}

@media print {
  .no-print {
    display: none;
  }
  .sheet {
    border: none;
    border-radius: 0;
    padding: 0;
  }
  .sheet-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
