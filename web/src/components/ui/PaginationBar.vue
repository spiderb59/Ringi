<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PAGE_SIZE_OPTIONS } from '../../constants/limits'

const props = withDefaults(
  defineProps<{
    total: number
    limit: number
    offset: number
    pageSizes?: readonly number[]
  }>(),
  {
    pageSizes: () => PAGE_SIZE_OPTIONS,
  },
)

const emit = defineEmits<{
  'update:page': [page: number]
  'update:limit': [limit: number]
}>()

const { t } = useI18n()

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / Math.max(1, props.limit))))
const currentPage = computed(() =>
  Math.min(totalPages.value, Math.floor(props.offset / Math.max(1, props.limit)) + 1),
)
const rangeStart = computed(() => (props.total === 0 ? 0 : props.offset + 1))
const rangeEnd = computed(() => Math.min(props.total, props.offset + props.limit))

const visiblePages = computed<number[]>(() => {
  const maxButtons = 5
  const total = totalPages.value
  const current = currentPage.value
  let start = Math.max(1, current - Math.floor(maxButtons / 2))
  const end = Math.min(total, start + maxButtons - 1)
  if (end - start + 1 < maxButtons) {
    start = Math.max(1, end - maxButtons + 1)
  }
  const pages: number[] = []
  for (let p = start; p <= end; p++) {
    pages.push(p)
  }
  return pages
})

function handleSizeChange(event: Event): void {
  const target = event.target as HTMLSelectElement
  const nextLimit = Number.parseInt(target.value, 10)
  if (Number.isFinite(nextLimit) && nextLimit > 0) {
    emit('update:limit', nextLimit)
  }
}

function goToPage(page: number): void {
  if (page < 1 || page > totalPages.value || page === currentPage.value) return
  emit('update:page', page)
}
</script>

<template>
  <nav class="pagination-bar" :aria-label="t('pagination.label')" data-testid="pagination-bar">
    <p class="pagination-summary" data-testid="pagination-summary">
      {{
        total === 0
          ? t('pagination.emptySummary')
          : t('pagination.summary', { start: rangeStart, end: rangeEnd, total })
      }}
    </p>

    <div class="pagination-controls">
      <label class="page-size-field">
        <span>{{ t('pagination.perPage') }}</span>
        <select
          :value="limit"
          class="page-size-select"
          data-testid="pagination-size"
          @change="handleSizeChange"
        >
          <option v-for="size in pageSizes" :key="size" :value="size">{{ size }}</option>
        </select>
      </label>

      <div class="page-buttons">
        <button
          type="button"
          class="page-btn"
          :disabled="currentPage <= 1"
          data-testid="pagination-prev"
          @click="goToPage(currentPage - 1)"
        >
          {{ t('pagination.prev') }}
        </button>

        <button
          v-for="page in visiblePages"
          :key="page"
          type="button"
          class="page-btn"
          :class="{ 'page-btn-active': page === currentPage }"
          :aria-current="page === currentPage ? 'page' : undefined"
          :data-testid="`pagination-page-${page}`"
          @click="goToPage(page)"
        >
          {{ page }}
        </button>

        <button
          type="button"
          class="page-btn"
          :disabled="currentPage >= totalPages"
          data-testid="pagination-next"
          @click="goToPage(currentPage + 1)"
        >
          {{ t('pagination.next') }}
        </button>
      </div>
    </div>
  </nav>
</template>

<style scoped>
.pagination-bar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3) var(--space-4);
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  font-size: var(--font-size-sm);
}

.pagination-summary {
  margin: 0;
  color: var(--color-text-muted);
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
}

.pagination-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-4);
}

.page-size-field {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  color: var(--color-text-muted);
  font-size: var(--font-size-xs);
}

.page-size-select {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--space-1) var(--space-2);
  color: var(--color-text-primary);
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
}

.page-buttons {
  display: flex;
  align-items: center;
  gap: var(--space-1);
}

.page-btn {
  min-width: var(--space-8);
  min-height: var(--space-8);
  padding: var(--space-1) var(--space-2);
  background: var(--button-bg);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  color: var(--button-fg);
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  cursor: pointer;
}

.page-btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}

.page-btn-active {
  background: var(--button-primary-bg);
  border-color: var(--button-primary-bg);
  color: var(--button-primary-fg);
  font-weight: 700;
}

.page-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
