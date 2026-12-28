<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { PreviewChainResponse } from '../../api/client'
import { useLocalized } from '../../composables/useLocalized'

defineProps<{
  preview: PreviewChainResponse | null
}>()

const { t } = useI18n()
const { pick } = useLocalized()
</script>

<template>
  <aside class="panel preview-panel" data-testid="chain-preview-panel">
    <h2 class="preview-title">{{ t('workflow.chainPreviewTitle') }}</h2>
    <p class="preview-hint">{{ t('workflow.chainPreviewHint') }}</p>
    <ol v-if="preview && preview.steps.length > 0" class="preview-steps">
      <li v-for="step in preview.steps" :key="step.position" class="preview-step">
        <span class="step-pos mono">{{ step.position }}</span>
        <div>
          <div class="step-name">{{ pick(step, 'name') }}</div>
          <div class="step-assignee">{{ pick(step, 'approver_name') }}</div>
        </div>
      </li>
    </ol>
    <p v-else class="preview-empty">{{ t('workflow.chainPreviewEmpty') }}</p>
  </aside>
</template>

<style scoped>
.panel {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.preview-title {
  margin: 0 0 var(--space-1);
  font-size: var(--font-size-base);
  color: var(--color-text-accent);
}

.preview-hint,
.preview-empty {
  margin: 0 0 var(--space-3);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.preview-steps {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.preview-step {
  display: flex;
  gap: var(--space-3);
  align-items: center;
  padding: var(--space-2) var(--space-3);
  border: var(--table-border-line);
  border-radius: var(--radius-sm);
  background: var(--color-bg-canvas);
}

.step-pos {
  width: var(--space-6);
  height: var(--space-6);
  border-radius: var(--radius-lg);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  font-size: var(--font-size-xs);
  font-weight: 700;
  flex-shrink: 0;
}

.mono {
  font-family: var(--font-mono);
}

.step-name {
  font-size: var(--font-size-sm);
  font-weight: 600;
}

.step-assignee {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}
</style>
