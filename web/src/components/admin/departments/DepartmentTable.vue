<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { AdminDepartmentDetail } from '../../../api/client'
import type { DepartmentSort } from '../../../composables/useAdminDepartments'

const props = defineProps<{
  departments: AdminDepartmentDetail[]
  sort: DepartmentSort
  deletingId: string | null
  hasSearch: boolean
}>()

const emit = defineEmits<{
  edit: [dept: AdminDepartmentDetail]
  delete: [dept: AdminDepartmentDetail]
  sort: [sort: DepartmentSort]
  clearSearch: []
  createNew: []
}>()

const { t } = useI18n()

function ariaSortFor(column: 'code' | 'name'): 'ascending' | 'descending' | 'none' {
  if (props.sort === column) return 'ascending'
  if (props.sort === `-${column}`) return 'descending'
  return 'none'
}

function sortGlyph(column: 'code' | 'name'): string {
  if (props.sort === column) return '▲'
  if (props.sort === `-${column}`) return '▼'
  return '⇅'
}

const DESCENDING_SORT: Record<'code' | 'name', DepartmentSort> = {
  code: '-code',
  name: '-name',
}

function toggleSort(column: 'code' | 'name'): void {
  emit('sort', props.sort === column ? DESCENDING_SORT[column] : column)
}
</script>

<template>
  <div class="panel">
    <div v-if="departments.length === 0" class="empty-state" data-testid="departments-empty">
      <p class="muted">{{ t('admin.departments.empty') }}</p>
      <button v-if="hasSearch" type="button" class="btn" @click="emit('clearSearch')">
        {{ t('common.clearFilters') }}
      </button>
      <button v-else type="button" class="btn btn-primary" @click="emit('createNew')">
        {{ t('admin.departments.newButton') }}
      </button>
    </div>

    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th :aria-sort="ariaSortFor('code')">
              <button
                type="button"
                class="sort-btn"
                data-testid="depts-sort-code"
                @click="toggleSort('code')"
              >
                {{ t('admin.departments.codeLabel') }}
                <span aria-hidden="true">{{ sortGlyph('code') }}</span>
              </button>
            </th>
            <th :aria-sort="ariaSortFor('name')">
              <button
                type="button"
                class="sort-btn"
                data-testid="depts-sort-name"
                @click="toggleSort('name')"
              >
                {{ t('admin.departments.nameJaLabel') }}
                <span aria-hidden="true">{{ sortGlyph('name') }}</span>
              </button>
            </th>
            <th>{{ t('admin.departments.nameEnLabel') }}</th>
            <th>{{ t('admin.departments.memberCountLabel') }}</th>
            <th>{{ t('admin.departments.headsCountLabel') }}</th>
            <th>{{ t('admin.active') }}</th>
            <th>{{ t('admin.departments.actionsColumn') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="dept in departments" :key="dept.id" :data-testid="`dept-row-${dept.code}`">
            <td class="mono nowrap">{{ dept.code }}</td>
            <td class="nowrap">{{ dept.name_ja }}</td>
            <td class="nowrap">{{ dept.name_en }}</td>
            <td class="mono nowrap">{{ dept.member_count }}</td>
            <td class="mono nowrap">{{ dept.department_heads?.length ?? 0 }}</td>
            <td class="nowrap">
              <span class="status-pill" :class="{ 'status-pill-inactive': !dept.is_active }">
                <span class="status-glyph" aria-hidden="true">{{
                  dept.is_active ? '●' : '○'
                }}</span>
                <span>{{ dept.is_active ? t('admin.active') : t('admin.inactive') }}</span>
              </span>
            </td>
            <td class="row-actions">
              <button
                type="button"
                class="btn btn-sm"
                :data-testid="`dept-edit-${dept.code}`"
                @click="emit('edit', dept)"
              >
                {{ t('admin.edit') }}
              </button>
              <button
                type="button"
                class="btn btn-sm btn-danger"
                :disabled="deletingId === dept.id"
                :data-testid="`dept-delete-${dept.code}`"
                @click="emit('delete', dept)"
              >
                {{ t('admin.delete') }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
.panel {
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--card-radius);
  overflow: hidden;
}
.empty-state {
  padding: var(--space-8);
  text-align: center;
  display: grid;
  gap: var(--space-3);
  justify-items: center;
}
.muted {
  margin: 0;
  color: var(--color-text-muted);
}
.table-wrap {
  overflow-x: auto;
}
.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--font-size-sm);
}
.data-table thead th {
  position: sticky;
  top: 0;
  background: var(--color-bg-canvas);
  z-index: 1;
  font-size: var(--font-size-xs);
  text-transform: uppercase;
  letter-spacing: var(--tracking-tight);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.data-table th,
.data-table td {
  text-align: left;
  padding: var(--space-2) var(--space-3);
  border-bottom: var(--card-border-line);
  vertical-align: middle;
}
.data-table tbody tr:last-child td {
  border-bottom: none;
}
.sort-btn {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  background: transparent;
  border: none;
  padding: 0;
  color: inherit;
  font: inherit;
  text-transform: inherit;
  letter-spacing: inherit;
  cursor: pointer;
}
.mono {
  font-family: var(--font-mono);
}
.nowrap {
  white-space: nowrap;
}
.row-actions {
  display: flex;
  flex-wrap: nowrap;
  gap: var(--space-2);
  white-space: nowrap;
}
.status-pill {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  background: var(--badge-bg);
  color: var(--badge-fg);
  font-size: var(--font-size-xs);
  font-weight: 600;
}
.status-glyph {
  font-family: var(--font-mono);
  line-height: 1;
}
.status-pill-inactive {
  color: var(--badge-alert-fg);
}
.btn {
  background: var(--button-bg);
  color: var(--button-fg);
  border: var(--button-border-line);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  cursor: pointer;
  white-space: nowrap;
}
.btn-primary {
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border-color: var(--button-primary-bg);
}
.btn-danger {
  color: var(--badge-alert-fg);
  border-color: var(--badge-alert-fg);
}
.btn-sm {
  padding: var(--space-1) var(--space-2);
  font-size: var(--font-size-xs);
}
.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
