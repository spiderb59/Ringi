<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RequestDetail } from '../../api/client'
import { useFormatters } from '../../composables/useFormatters'
import { useLocalized } from '../../composables/useLocalized'
import StatusBadge from '../ui/StatusBadge.vue'

type StepItem = RequestDetail['steps'][number]

const props = defineProps<{
  steps: readonly StepItem[]
}>()

const { t } = useI18n()
const fmt = useFormatters()
const { pick } = useLocalized()

const cycles = computed(() => {
  const map = new Map<number, StepItem[]>()
  for (const st of props.steps) {
    const arr = map.get(st.cycle) ?? []
    arr.push(st)
    map.set(st.cycle, arr)
  }
  return Array.from(map.entries()).sort((a, b) => a[0] - b[0])
})
</script>

<template>
  <div class="panel" data-testid="detail-timeline">
    <h2 class="section-title">{{ t('workflow.timelineTitle') }}</h2>
    <div v-for="[cycleNo, cycleSteps] in cycles" :key="cycleNo" class="cycle-block">
      <h3 class="cycle-heading">{{ t('workflow.cycleLabel', { cycle: cycleNo }) }}</h3>
      <ol class="step-list">
        <li v-for="st in cycleSteps" :key="st.id" class="step-item">
          <div class="step-header">
            <span class="step-title">{{ st.position }}. {{ pick(st, 'name') }}</span>
            <StatusBadge :status="st.status" />
          </div>
          <p v-if="st.comment" class="step-comment">{{ st.comment }}</p>
          <p v-if="st.decided_at" class="step-time mono">{{ fmt.dateTime(st.decided_at) }}</p>
        </li>
      </ol>
    </div>
  </div>
</template>

<style scoped>
.panel {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}

.section-title {
  margin: 0 0 var(--space-3);
  font-size: var(--font-size-base);
  color: var(--color-text-accent);
}

.cycle-heading {
  margin: var(--space-3) 0 var(--space-2);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.step-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.step-item {
  padding: var(--space-3);
  border: var(--table-border-line);
  border-radius: var(--radius-sm);
  background: var(--color-bg-canvas);
}

.step-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-2);
  flex-wrap: wrap;
}

.step-title {
  font-weight: 600;
  font-size: var(--font-size-sm);
}

.step-comment {
  margin: var(--space-2) 0 0;
  font-size: var(--font-size-sm);
}

.step-time {
  margin: var(--space-1) 0 0;
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.mono {
  font-family: var(--font-mono);
}
</style>
