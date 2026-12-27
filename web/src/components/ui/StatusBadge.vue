<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

export type WorkflowStatus =
  | 'draft'
  | 'in_review'
  | 'returned'
  | 'approved'
  | 'rejected'
  | 'withdrawn'
  | 'pending'
  | 'waiting'
  | 'active'
  | 'cancelled'

const props = defineProps<{
  status: WorkflowStatus
}>()

const { t } = useI18n()

const GLYPHS: Record<WorkflowStatus, string> = {
  draft: '○',
  in_review: '◐',
  returned: '↩',
  approved: '✓',
  rejected: '✕',
  withdrawn: '⊘',
  pending: '·',
  waiting: '·',
  active: '▶',
  cancelled: '—',
}

const glyph = computed(() => GLYPHS[props.status] ?? '○')
const label = computed(() => t(`status.${props.status}`))
const toneClass = computed(() => {
  switch (props.status) {
    case 'approved':
      return 'badge-ok'
    case 'rejected':
    case 'returned':
      return 'badge-alert'
    case 'in_review':
    case 'active':
      return 'badge-active'
    default:
      return 'badge-muted'
  }
})
</script>

<template>
  <span class="status-badge" :class="toneClass" :data-testid="`status-badge-${status}`">
    <span class="glyph" aria-hidden="true">{{ glyph }}</span>
    <span>{{ label }}</span>
  </span>
</template>

<style scoped>
.status-badge {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  font-size: var(--font-size-xs);
  font-weight: 600;
  white-space: nowrap;
  border: 1px solid var(--color-border-default);
  background: var(--badge-bg);
  color: var(--color-text-primary);
}

.badge-ok {
  color: var(--color-status-ok);
  border-color: var(--color-status-ok);
  background: var(--color-bg-surface);
}

.badge-alert {
  color: var(--color-status-alert);
  border-color: var(--color-border-alert);
  background: var(--color-bg-surface);
}

.badge-active {
  color: var(--color-text-accent);
  border-color: var(--color-text-accent);
  background: var(--badge-bg);
}

.badge-muted {
  color: var(--color-text-muted);
}

.glyph {
  font-family: var(--font-mono);
  line-height: 1;
}
</style>
