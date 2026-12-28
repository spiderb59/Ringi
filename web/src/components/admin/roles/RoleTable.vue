<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { RoleDetail } from '../../../api/client'
import type { RoleSort } from '../../../composables/useAdminRoles'
import { useLocalized } from '../../../composables/useLocalized'

const props = defineProps<{
  roles: RoleDetail[]
  sort: RoleSort
  deletingId: string | null
  hasSearch: boolean
}>()

const emit = defineEmits<{
  edit: [role: RoleDetail]
  delete: [role: RoleDetail]
  sort: [sort: RoleSort]
  clearSearch: []
  createNew: []
}>()

const { t } = useI18n()
const { pick } = useLocalized()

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

const DESCENDING_SORT: Record<'code' | 'name', RoleSort> = {
  code: '-code',
  name: '-name',
}

function toggleSort(column: 'code' | 'name'): void {
  emit('sort', props.sort === column ? DESCENDING_SORT[column] : column)
}
</script>

<template>
  <div class="panel">
    <div v-if="roles.length === 0" class="empty-state" data-testid="roles-empty">
      <p class="muted">{{ t('admin.roles.empty') }}</p>
      <button v-if="hasSearch" type="button" class="btn" @click="emit('clearSearch')">
        {{ t('common.clearFilters') }}
      </button>
      <button v-else type="button" class="btn btn-primary" @click="emit('createNew')">
        {{ t('admin.roles.newButton') }}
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
                data-testid="roles-sort-code"
                @click="toggleSort('code')"
              >
                {{ t('admin.roles.codeLabel') }}
                <span aria-hidden="true">{{ sortGlyph('code') }}</span>
              </button>
            </th>
            <th :aria-sort="ariaSortFor('name')">
              <button
                type="button"
                class="sort-btn"
                data-testid="roles-sort-name"
                @click="toggleSort('name')"
              >
                {{ t('admin.roles.nameJaLabel') }}
                <span aria-hidden="true">{{ sortGlyph('name') }}</span>
              </button>
            </th>
            <th>{{ t('admin.roles.usersCountLabel') }}</th>
            <th>{{ t('admin.roles.permissionsLabel') }}</th>
            <th>{{ t('admin.roles.actionsColumn') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="role in roles" :key="role.id" :data-testid="`role-row-${role.code}`">
            <td class="nowrap">
              <span class="mono">{{ role.code }}</span>
              <span class="type-badge">
                {{ role.is_system ? t('admin.roles.systemBadge') : t('admin.roles.customBadge') }}
              </span>
            </td>
            <td class="nowrap">{{ pick(role, 'name') }}</td>
            <td class="mono nowrap">{{ role.user_count }}</td>
            <td>
              <span v-if="role.permissions.length === 0" class="muted">{{ t('admin.none') }}</span>
              <div v-else class="chip-list">
                <span v-for="perm in role.permissions" :key="perm" class="perm-chip">
                  {{ perm }}
                </span>
              </div>
            </td>
            <td class="actions-cell">
              <div class="row-actions">
                <button
                  type="button"
                  class="btn btn-sm"
                  :data-testid="`role-edit-${role.code}`"
                  @click="emit('edit', role)"
                >
                  {{ t('admin.edit') }}
                </button>
                <button
                  v-if="!role.is_system"
                  type="button"
                  class="btn btn-sm btn-danger"
                  :disabled="deletingId === role.id || role.user_count > 0"
                  :title="
                    role.user_count > 0
                      ? t('admin.roles.assignedDeleteBlocked', { count: role.user_count })
                      : undefined
                  "
                  :data-testid="`role-delete-${role.code}`"
                  @click="emit('delete', role)"
                >
                  {{ t('admin.delete') }}
                </button>
              </div>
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
.type-badge {
  display: inline-block;
  margin-left: var(--space-2);
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  background: var(--badge-bg);
  font-size: var(--font-size-xs);
  font-weight: 600;
}
.chip-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-1);
}
.perm-chip {
  display: inline-block;
  padding: var(--space-1) var(--space-2);
  border-radius: var(--radius-sm);
  background: var(--color-bg-canvas);
  border: var(--table-border-line);
  font-family: var(--font-mono);
  font-size: var(--font-size-xs);
  color: var(--color-text-accent);
  white-space: nowrap;
}
.row-actions {
  display: flex;
  flex-wrap: nowrap;
  gap: var(--space-2);
  white-space: nowrap;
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
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
