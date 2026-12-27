<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { RequestTypeSummary } from '../../../api/client'
import type { RequestTypeSort } from '../../../composables/useAdminRequestTypes'

const props = defineProps<{
  requestTypes: readonly RequestTypeSummary[]
  sort: RequestTypeSort
  deletingId: string | null
}>()

const emit = defineEmits<{
  sort: [key: 'code' | 'name']
  edit: [rt: RequestTypeSummary]
  editChain: [rt: RequestTypeSummary]
  delete: [rt: RequestTypeSummary]
}>()

const { t, locale } = useI18n()

function sortIndicator(key: 'code' | 'name'): string {
  if (props.sort === key) return '↑'
  if (props.sort === `-${key}`) return '↓'
  return '↕'
}

function ariaSort(key: 'code' | 'name'): 'ascending' | 'descending' | 'none' {
  if (props.sort === key) return 'ascending'
  if (props.sort === `-${key}`) return 'descending'
  return 'none'
}

function displayName(rt: RequestTypeSummary): string {
  return locale.value === 'en' ? rt.name_en : rt.name_ja
}
</script>

<template>
  <div class="table-wrap">
    <table class="data-table">
      <thead>
        <tr>
          <th :aria-sort="ariaSort('code')">
            <button
              type="button"
              class="sort-btn"
              data-testid="request-types-sort-code"
              @click="emit('sort', 'code')"
            >
              {{ t('admin.requestTypes.colCode') }}
              <span aria-hidden="true">{{ sortIndicator('code') }}</span>
            </button>
          </th>
          <th :aria-sort="ariaSort('name')">
            <button
              type="button"
              class="sort-btn"
              data-testid="request-types-sort-name"
              @click="emit('sort', 'name')"
            >
              {{ t('admin.requestTypes.colName') }}
              <span aria-hidden="true">{{ sortIndicator('name') }}</span>
            </button>
          </th>
          <th>{{ t('admin.requestTypes.colAmountPolicy') }}</th>
          <th>{{ t('admin.requestTypes.colSteps') }}</th>
          <th>{{ t('admin.requestTypes.colStatus') }}</th>
          <th class="actions-col">{{ t('admin.requestTypes.colActions') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="rt in requestTypes" :key="rt.id" :data-testid="`request-type-row-${rt.code}`">
          <td class="mono">{{ rt.code }}</td>
          <td>{{ displayName(rt) }}</td>
          <td>{{ t(`admin.requestTypes.policy.${rt.amount_policy}`) }}</td>
          <td>{{ rt.step_count }}</td>
          <td>
            <span class="status-badge" :class="{ 'status-inactive': !rt.is_active }">
              {{
                rt.is_active
                  ? t('admin.requestTypes.statusActive')
                  : t('admin.requestTypes.statusInactive')
              }}
            </span>
          </td>
          <td class="actions-cell">
            <button
              type="button"
              class="row-btn"
              :data-testid="`request-type-edit-${rt.code}`"
              @click="emit('edit', rt)"
            >
              {{ t('admin.requestTypes.editAction') }}
            </button>
            <button
              type="button"
              class="row-btn"
              :data-testid="`request-type-chain-${rt.code}`"
              @click="emit('editChain', rt)"
            >
              {{ t('admin.requestTypes.chainAction') }}
            </button>
            <button
              type="button"
              class="row-btn row-btn-danger"
              :disabled="deletingId === rt.id"
              :data-testid="`request-type-delete-${rt.code}`"
              @click="emit('delete', rt)"
            >
              {{ t('admin.requestTypes.deleteAction') }}
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.table-wrap {
  overflow-x: auto;
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  background: var(--card-bg);
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--font-size-sm);
}

.data-table th,
.data-table td {
  padding: var(--space-3) var(--space-4);
  border-bottom: 1px solid var(--card-border);
  text-align: left;
  white-space: nowrap;
  vertical-align: middle;
}

.data-table tbody tr:last-child td {
  border-bottom: none;
}

.data-table thead th {
  position: sticky;
  top: 0;
  background: var(--color-bg-canvas);
  color: var(--color-text-muted);
  font-weight: 600;
  font-size: var(--font-size-xs);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.sort-btn {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  border: none;
  background: transparent;
  color: inherit;
  font: inherit;
  text-transform: inherit;
  letter-spacing: inherit;
  cursor: pointer;
  padding: 0;
}

.mono {
  font-family: var(--font-mono);
}

.status-badge {
  display: inline-block;
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  background: var(--badge-bg);
  color: var(--badge-fg);
  font-size: var(--font-size-xs);
  font-weight: 600;
}

.status-inactive {
  color: var(--badge-alert-fg);
}

.actions-col,
.actions-cell {
  text-align: right;
}

.actions-cell {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-2);
}

.row-btn {
  padding: var(--space-1) var(--space-3);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  background: var(--button-bg);
  color: var(--button-fg);
  font-size: var(--font-size-xs);
  font-weight: 600;
  cursor: pointer;
}

.row-btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}

.row-btn-danger {
  border-color: var(--badge-alert-fg);
  color: var(--badge-alert-fg);
}

.row-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
