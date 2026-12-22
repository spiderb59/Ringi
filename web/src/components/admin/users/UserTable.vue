<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type {
  AdminDepartmentDetail,
  AdminUserDetail,
  DepartmentTier,
} from '../../../api/client'
import type { UserSort } from '../../../composables/useAdminUsers'

const props = defineProps<{
  users: AdminUserDetail[]
  departments: AdminDepartmentDetail[]
  sort: UserSort
  busyUserId: string | null
  canManageUsers: boolean
  canManage2FA: boolean
  hasFilters: boolean
}>()

const emit = defineEmits<{
  edit: [user: AdminUserDetail]
  revokeSessions: [user: AdminUserDetail]
  resetPasskeys: [user: AdminUserDetail]
  deactivate: [user: AdminUserDetail]
  sort: [sort: UserSort]
  clearFilters: []
  createNew: []
}>()

const { t, locale } = useI18n()

function deptName(deptId: string): string {
  const dept = props.departments.find((d) => d.id === deptId)
  if (!dept) return deptId
  return locale.value === 'ja' ? dept.name_ja : dept.name_en
}

function tierText(tier: DepartmentTier): string {
  if (tier === 'employee') return t('security.tierEmployee')
  if (tier === 'manager') return t('security.tierManager')
  return t('security.tierDepartmentHead')
}

function ariaSortFor(column: 'email' | 'name'): 'ascending' | 'descending' | 'none' {
  if (props.sort === column) return 'ascending'
  if (props.sort === `-${column}`) return 'descending'
  return 'none'
}

function sortGlyph(column: 'email' | 'name'): string {
  if (props.sort === column) return '▲'
  if (props.sort === `-${column}`) return '▼'
  return '⇅'
}

function toggleSort(column: 'email' | 'name'): void {
  emit('sort', props.sort === column ? (`-${column}` as UserSort) : column)
}
</script>

<template>
  <div class="panel">
    <div v-if="users.length === 0" class="empty-state" data-testid="users-empty">
      <p class="muted">{{ t('admin.users.empty') }}</p>
      <div class="empty-actions">
        <button v-if="hasFilters" type="button" class="btn" @click="emit('clearFilters')">
          {{ t('common.clearFilters') }}
        </button>
        <button
          v-else-if="canManageUsers"
          type="button"
          class="btn btn-primary"
          @click="emit('createNew')"
        >
          {{ t('admin.users.newButton') }}
        </button>
      </div>
    </div>

    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th :aria-sort="ariaSortFor('email')">
              <button
                type="button"
                class="sort-btn"
                :aria-label="
                  sort === 'email' ? t('admin.users.sortEmailDesc') : t('admin.users.sortEmailAsc')
                "
                data-testid="users-sort-email"
                @click="toggleSort('email')"
              >
                {{ t('admin.users.emailLabel') }}
                <span aria-hidden="true">{{ sortGlyph('email') }}</span>
              </button>
            </th>
            <th :aria-sort="ariaSortFor('name')">
              <button
                type="button"
                class="sort-btn"
                :aria-label="
                  sort === 'name' ? t('admin.users.sortNameDesc') : t('admin.users.sortNameAsc')
                "
                data-testid="users-sort-name"
                @click="toggleSort('name')"
              >
                {{ t('admin.users.nameJaLabel') }}
                <span aria-hidden="true">{{ sortGlyph('name') }}</span>
              </button>
            </th>
            <th>{{ t('admin.users.departmentLabel') }}</th>
            <th>{{ t('admin.users.tierLabel') }}</th>
            <th>{{ t('admin.users.rolesLabel') }}</th>
            <th>{{ t('admin.users.passkeysLabel') }}</th>
            <th>{{ t('admin.active') }}</th>
            <th>{{ t('admin.users.actionsColumn') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id" :data-testid="`user-row-${u.email}`">
            <td class="mono nowrap">{{ u.email }}</td>
            <td class="nowrap">{{ locale === 'ja' ? u.display_name_ja : u.display_name_en }}</td>
            <td class="nowrap">{{ deptName(u.department_id) }}</td>
            <td class="nowrap">{{ tierText(u.department_tier) }}</td>
            <td class="nowrap">{{ u.roles.join(', ') || t('admin.none') }}</td>
            <td class="mono nowrap">{{ u.passkey_count }}</td>
            <td class="nowrap">
              <span class="status-pill" :class="{ 'status-pill-inactive': !u.is_active }">
                {{ u.is_active ? t('admin.active') : t('admin.inactive') }}
              </span>
            </td>
            <td class="actions-cell">
              <div class="row-actions">
                <button
                  type="button"
                  class="btn btn-sm"
                  :data-testid="`user-edit-${u.email}`"
                  @click="emit('edit', u)"
                >
                  {{ t('admin.edit') }}
                </button>
                <button
                  v-if="canManageUsers"
                  type="button"
                  class="btn btn-sm"
                  :disabled="busyUserId === u.id"
                  :data-testid="`user-revoke-sessions-${u.email}`"
                  @click="emit('revokeSessions', u)"
                >
                  {{ t('admin.users.revokeSessionsButton') }}
                </button>
                <button
                  v-if="canManage2FA"
                  type="button"
                  class="btn btn-sm"
                  :disabled="busyUserId === u.id"
                  :data-testid="`user-reset-passkeys-${u.email}`"
                  @click="emit('resetPasskeys', u)"
                >
                  {{ t('admin.users.resetPasskeysButton') }}
                </button>
                <button
                  v-if="canManageUsers && u.is_active"
                  type="button"
                  class="btn btn-sm btn-danger"
                  :disabled="busyUserId === u.id"
                  :data-testid="`user-deactivate-${u.email}`"
                  @click="emit('deactivate', u)"
                >
                  {{ t('admin.users.deactivateButton') }}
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
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: 0;
  overflow: hidden;
}
.empty-state {
  padding: var(--space-8);
  text-align: center;
  display: grid;
  gap: var(--space-3);
  justify-items: center;
}
.empty-actions {
  display: flex;
  gap: var(--space-2);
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
  letter-spacing: 0.03em;
  color: var(--color-text-muted);
  white-space: nowrap;
}
.data-table th,
.data-table td {
  text-align: left;
  padding: var(--space-2) var(--space-3);
  border-bottom: 1px solid var(--card-border);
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
.sort-btn:hover {
  color: var(--color-text-accent);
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
  display: inline-block;
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  background: var(--badge-bg);
  color: var(--badge-fg);
  font-size: var(--font-size-xs);
  font-weight: 600;
}
.status-pill-inactive {
  color: var(--badge-alert-fg);
}
.btn {
  background: var(--button-bg);
  color: var(--button-fg);
  border: 1px solid var(--button-border);
  border-radius: var(--button-radius);
  padding: var(--button-padding-y) var(--button-padding-x);
  cursor: pointer;
  white-space: nowrap;
}
.btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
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
