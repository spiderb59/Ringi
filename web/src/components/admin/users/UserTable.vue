<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, type ComponentPublicInstance } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminDepartmentDetail, AdminUserDetail, DepartmentTier } from '../../../api/client'
import type { UserSort } from '../../../composables/useAdminUsers'
import { useLocalized } from '../../../composables/useLocalized'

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

const { t } = useI18n()
const { pick } = useLocalized()

const openMenuUserId = ref<string | null>(null)
const menuPos = ref<{ top: number; right: number }>({ top: 0, right: 0 })
const menuTriggerRefs = new Map<string, HTMLButtonElement>()
const menuPanelRef = ref<HTMLElement | null>(null)

function setTriggerRef(userId: string, el: Element | ComponentPublicInstance | null): void {
  if (el instanceof HTMLButtonElement) {
    menuTriggerRefs.set(userId, el)
  } else {
    menuTriggerRefs.delete(userId)
  }
}

function setMenuPanelRef(el: Element | ComponentPublicInstance | null): void {
  if (el instanceof HTMLElement) {
    menuPanelRef.value = el
    el.style.setProperty('--user-menu-top', `${menuPos.value.top}px`)
    el.style.setProperty('--user-menu-right', `${menuPos.value.right}px`)
  } else {
    menuPanelRef.value = null
  }
}

function hasOverflowActions(user: AdminUserDetail): boolean {
  if (!user.manageable) return false
  return props.canManageUsers || props.canManage2FA || (props.canManageUsers && user.is_active)
}

function menuId(userId: string): string {
  return `user-actions-menu-${userId}`
}

function getMenuItems(): HTMLButtonElement[] {
  if (!menuPanelRef.value) return []
  return Array.from(
    menuPanelRef.value.querySelectorAll<HTMLButtonElement>('[role="menuitem"]:not([disabled])'),
  )
}

function positionMenu(trigger: HTMLButtonElement): void {
  const rect = trigger.getBoundingClientRect()
  menuPos.value = {
    top: rect.bottom + 4,
    right: Math.max(8, window.innerWidth - rect.right),
  }
}

async function toggleMenu(user: AdminUserDetail): Promise<void> {
  if (openMenuUserId.value === user.id) {
    closeMenu(true)
    return
  }
  const trigger = menuTriggerRefs.get(user.id)
  if (trigger) {
    positionMenu(trigger)
  }
  openMenuUserId.value = user.id
  document.addEventListener('pointerdown', onOutsidePointerDown)
  window.addEventListener('resize', onWindowChange)
  await nextTick()
  getMenuItems()[0]?.focus()
}

function closeMenu(returnFocus: boolean): void {
  const userId = openMenuUserId.value
  if (!userId) return
  openMenuUserId.value = null
  document.removeEventListener('pointerdown', onOutsidePointerDown)
  window.removeEventListener('resize', onWindowChange)
  if (returnFocus) {
    void nextTick(() => {
      menuTriggerRefs.get(userId)?.focus()
    })
  }
}

function onOutsidePointerDown(event: PointerEvent): void {
  const target = event.target
  if (!(target instanceof Node)) return
  if (menuPanelRef.value?.contains(target)) return
  const userId = openMenuUserId.value
  if (userId && menuTriggerRefs.get(userId)?.contains(target)) return
  closeMenu(false)
}

function onWindowChange(): void {
  closeMenu(false)
}

function onMenuKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    event.preventDefault()
    closeMenu(true)
    return
  }
  if (event.key === 'Tab') {
    closeMenu(false)
    return
  }
  const items = getMenuItems()
  if (items.length === 0) return
  const activeIdx = items.findIndex((el) => el === document.activeElement)
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    items[(activeIdx + 1) % items.length].focus()
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    items[(activeIdx - 1 + items.length) % items.length].focus()
  } else if (event.key === 'Home') {
    event.preventDefault()
    items[0].focus()
  } else if (event.key === 'End') {
    event.preventDefault()
    items[items.length - 1].focus()
  }
}

function selectAction(
  action: 'revokeSessions' | 'resetPasskeys' | 'deactivate',
  user: AdminUserDetail,
): void {
  // Keep focus on the menu trigger so ConfirmDialog restores focus cleanly to it.
  const trigger = menuTriggerRefs.get(user.id)
  closeMenu(false)
  trigger?.focus()
  if (action === 'revokeSessions') emit('revokeSessions', user)
  else if (action === 'resetPasskeys') emit('resetPasskeys', user)
  else emit('deactivate', user)
}

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onOutsidePointerDown)
  window.removeEventListener('resize', onWindowChange)
})

function deptName(deptId: string): string {
  const dept = props.departments.find((d) => d.id === deptId)
  if (!dept) return deptId
  return pick(dept, 'name')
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

const DESCENDING_SORT: Record<'email' | 'name', UserSort> = {
  email: '-email',
  name: '-name',
}

function toggleSort(column: 'email' | 'name'): void {
  emit('sort', props.sort === column ? DESCENDING_SORT[column] : column)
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
            <td class="nowrap">{{ pick(u, 'display_name') }}</td>
            <td class="nowrap">{{ deptName(u.department_id) }}</td>
            <td class="nowrap">{{ tierText(u.department_tier) }}</td>
            <td class="nowrap">{{ u.roles.join(', ') || t('admin.none') }}</td>
            <td class="mono nowrap">{{ u.passkey_count }}</td>
            <td class="nowrap">
              <span class="status-pill" :class="{ 'status-pill-inactive': !u.is_active }">
                <span class="status-glyph" aria-hidden="true">{{ u.is_active ? '●' : '○' }}</span>
                <span>{{ u.is_active ? t('admin.active') : t('admin.inactive') }}</span>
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
                <div v-if="hasOverflowActions(u)" class="menu-anchor">
                  <button
                    :ref="(el) => setTriggerRef(u.id, el)"
                    type="button"
                    class="btn btn-sm btn-icon"
                    aria-haspopup="menu"
                    :aria-expanded="openMenuUserId === u.id"
                    :aria-controls="openMenuUserId === u.id ? menuId(u.id) : undefined"
                    :aria-label="t('admin.users.moreActionsAria', { email: u.email })"
                    :disabled="busyUserId === u.id"
                    :data-testid="`user-actions-${u.email}`"
                    @click="toggleMenu(u)"
                    @keydown.down.prevent="toggleMenu(u)"
                  >
                    ⋯
                  </button>
                  <div
                    v-if="openMenuUserId === u.id"
                    :id="menuId(u.id)"
                    :ref="setMenuPanelRef"
                    class="action-menu"
                    role="menu"
                    @keydown="onMenuKeydown"
                  >
                    <button
                      v-if="canManageUsers"
                      type="button"
                      class="menu-item"
                      role="menuitem"
                      :disabled="busyUserId === u.id"
                      :data-testid="`user-revoke-sessions-${u.email}`"
                      @click="selectAction('revokeSessions', u)"
                    >
                      {{ t('admin.users.revokeSessionsButton') }}
                    </button>
                    <button
                      v-if="canManage2FA"
                      type="button"
                      class="menu-item"
                      role="menuitem"
                      :disabled="busyUserId === u.id"
                      :data-testid="`user-reset-passkeys-${u.email}`"
                      @click="selectAction('resetPasskeys', u)"
                    >
                      {{ t('admin.users.resetPasskeysButton') }}
                    </button>
                    <button
                      v-if="canManageUsers && u.is_active"
                      type="button"
                      class="menu-item menu-item-danger"
                      role="menuitem"
                      :disabled="busyUserId === u.id"
                      :data-testid="`user-deactivate-${u.email}`"
                      @click="selectAction('deactivate', u)"
                    >
                      {{ t('admin.users.deactivateButton') }}
                    </button>
                  </div>
                </div>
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
  letter-spacing: var(--tracking-tight);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.data-table th,
.data-table td {
  text-align: left;
  padding: var(--space-2);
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
  align-items: center;
  gap: var(--space-2);
  white-space: nowrap;
}
.menu-anchor {
  position: relative;
}
.action-menu {
  position: fixed;
  top: var(--user-menu-top, 0);
  right: var(--user-menu-right, 0);
  z-index: var(--z-drawer);
  display: flex;
  flex-direction: column;
  min-width: var(--size-menu-min);
  padding: var(--space-1);
  background: var(--card-bg);
  border: var(--card-border-line);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-elevated);
}
.menu-item {
  display: block;
  width: 100%;
  text-align: left;
  padding: var(--space-2) var(--space-3);
  background: transparent;
  border: none;
  border-radius: var(--radius-sm);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
  font-size: var(--font-size-xs);
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}
.menu-item:hover:not(:disabled),
.menu-item:focus-visible {
  background: var(--color-bg-subtle);
  outline: none;
}
.menu-item-danger {
  color: var(--badge-alert-fg);
}
.menu-item:disabled {
  opacity: 0.6;
  cursor: not-allowed;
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
.btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}
.btn-primary {
  background: var(--button-primary-bg);
  color: var(--button-primary-fg);
  border-color: var(--button-primary-bg);
}
.btn-sm {
  padding: var(--space-1) var(--space-2);
  font-size: var(--font-size-xs);
}
.btn-icon {
  min-width: var(--space-8);
  padding: var(--space-1);
  line-height: 1;
}
.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
