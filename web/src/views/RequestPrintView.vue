<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import StatusBadge from '../components/ui/StatusBadge.vue'
import { useWorkflow } from '../composables/useWorkflow'
import { useFormatters } from '../composables/useFormatters'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const wf = useWorkflow()
const fmt = useFormatters()

const requestId = computed(() => String(route.params.id ?? ''))
const currentLocale = computed<'ja' | 'en'>(() => (locale.value === 'en' ? 'en' : 'ja'))
const req = computed(() => wf.detail.value)

function triggerPrint(): void {
  window.print()
}

function formatYen(amount: number | null | undefined): string {
  if (amount == null) return '—'
  return `¥${amount.toLocaleString(currentLocale.value === 'ja' ? 'ja-JP' : 'en-US')}`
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

    <div v-if="wf.loading.value" class="sheet">{{ t('workflow.loading') }}</div>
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
          <dd class="mono">{{ formatYen(req.amount_yen) }}</dd>
        </div>
        <div>
          <dt>{{ t('workflow.colDecidedAt') }}</dt>
          <dd class="mono">{{ fmt.dateTime(req.decided_at) }}</dd>
        </div>
      </dl>

      <section class="sheet-section">
        <h2>{{ t('workflow.fieldDetails') }}</h2>
        <p class="details-body">{{ req.details || '—' }}</p>
      </section>

      <section class="sheet-section">
        <h2>{{ t('workflow.stampGridTitle') }}</h2>
        <div class="stamp-grid">
          <div
            v-for="st in req.steps.filter((s) => s.cycle === req?.cycle)"
            :key="st.id"
            class="stamp-cell"
          >
            <div class="stamp-label">{{ currentLocale === 'en' ? st.name_en : st.name_ja }}</div>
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
  background: var(--card-bg);
  border: 1px solid var(--card-border);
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
  border-bottom: 2px solid var(--color-text-primary);
  padding-bottom: var(--space-4);
  margin-bottom: var(--space-6);
}

.sheet-kicker {
  margin: 0;
  font-size: var(--font-size-xs);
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
  grid-template-columns: repeat(2, 1fr);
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
  border-bottom: 1px solid var(--color-border-default);
  padding-bottom: var(--space-1);
}

.details-body {
  white-space: pre-wrap;
}

.stamp-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(10rem, 1fr));
  gap: var(--space-3);
  margin-top: var(--space-3);
}

.stamp-cell {
  border: 1px solid var(--color-text-primary);
  padding: var(--space-3);
  text-align: center;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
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
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  color: var(--button-fg);
  font-size: var(--font-size-sm);
  font-weight: 600;
  cursor: pointer;
}

.btn-primary {
  background: var(--button-primary-bg);
  border-color: var(--button-primary-bg);
  color: var(--button-primary-fg);
}

@media print {
  .no-print {
    display: none;
  }
  .sheet {
    border: none;
    padding: 0;
  }
}
</style>
