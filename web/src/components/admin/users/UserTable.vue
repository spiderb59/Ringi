<script setup lang="ts">
import { nextTick, ref, type ComponentPublicInstance } from 'vue'
import { useI18n } from 'vue-i18n'
import type {
  AdminDepartmentDetail,
  AdminUserDetail,
  DepartmentTier,
} from '../../../api/client'

type ConfirmActionKind = 'revoke' | 'reset' | 'deactivate'

const props = defineProps<{
  users: AdminUserDetail[]
  departments: AdminDepartmentDetail[]
  busyUserId: string | null
  canManageUsers: boolean
  canManage2FA: boolean
}>()

const emit = defineEmits<{
  edit: [user: AdminUserDetail]
  revokeSessions: [userId: string]
  resetPasskeys: [userId: string]
  deactivate: [userId: string]
}>()

const { t, locale } = useI18n()
const confirmAction = ref<{ userId: string; kind: ConfirmActionKind } | null>(null)
const triggerButtons = new Map<string, HTMLButtonElement>()
const confirmButtons = new Map<string, HTMLButtonElement>()

function refKey(userId: string, kind: ConfirmActionKind): string {
  return `${userId}:${kind}`
}

function setButtonRef(
  target: Map<string, HTMLButtonElement>,
  userId: string,
  kind: ConfirmActionKind,
  el: Element | ComponentPublicInstance | null,
): void {
  const key = refKey(userId, kind)
  if (el instanceof HTMLButtonElement) {
    target.set(key, el)
  } else {
    target.delete(key)
  }
}

function isConfirming(userId: string, kind: ConfirmActionKind): boolean {
  return confirmAction.value?.userId === userId && confirmAction.value?.kind === kind
}

async function openConfirm(userId: string, kind: ConfirmActionKind): Promise<void> {
  confirmAction.value = { userId, kind }
  await nextTick()
  confirmButtons.get(refKey(userId, kind))?.focus()
}

async function cancelConfirm(userId: string, kind: ConfirmActionKind): Promise<void> {
  if (isConfirming(userId, kind)) {
    confirmAction.value = null
  }
  await nextTick()
  triggerButtons.get(refKey(userId, kind))?.focus()
}

function runConfirmed(userId: string, kind: ConfirmActionKind): void {
  confirmAction.value = null
  if (kind === 'revoke') emit('revokeSessions', userId)
  else if (kind === 'reset') emit('resetPasskeys', userId)
  else emit('deactivate', userId)
}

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
</script>

<template>
  <div class="panel">
    <p v-if="users.length === 0" class="muted">{{ t('admin.users.empty') }}</p>
    <div v-else class="table-wrap">
      <table class="data-table">
        <thead>
          <tr>
            <th>{{ t('admin.users.emailLabel') }}</th>
            <th>{{ t('admin.users.nameJaLabel') }}</th>
            <th>{{ t('admin.users.departmentLabel') }}</th>
            <th>{{ t('admin.users.tierLabel') }}</th>
            <th>{{ t('admin.users.rolesLabel') }}</th>
            <th>{{ t('admin.users.passkeysLabel') }}</th>
            <th>{{ t('admin.active') }}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id" :data-testid="`user-row-${u.email}`">
            <td class="mono">{{ u.email }}</td>
            <td>{{ locale === 'ja' ? u.display_name_ja : u.display_name_en }}</td>
            <td>{{ deptName(u.department_id) }}</td>
            <td>{{ tierText(u.department_tier) }}</td>
            <td>{{ u.roles.join(', ') || t('admin.none') }}</td>
            <td>{{ u.passkey_count }}</td>
            <td>
              <span class="status-pill" :class="{ 'status-pill-inactive': !u.is_active }">
                {{ u.is_active ? t('admin.active') : t('admin.inactive') }}
              </span>
            </td>
            <td class="row-actions">
              <button
                type="button"
                class="btn btn-sm"
                :data-testid="`user-edit-${u.email}`"
                @click="emit('edit', u)"
              >
                {{ t('admin.edit') }}
              </button>
              <template v-if="canManageUsers">
                <template v-if="isConfirming(u.id, 'revoke')">
                  <button
                    :ref="(el) => setButtonRef(confirmButtons, u.id, 'revoke', el)"
                    type="button"
                    class="btn btn-sm btn-danger"
                    :disabled="busyUserId === u.id"
                    :data-testid="`user-confirm-revoke-sessions-${u.email}`"
                    @click="runConfirmed(u.id, 'revoke')"
                  >
                    {{ t('admin.users.confirmRevokeSessionsButton', { email: u.email }) }}
                  </button>
                  <button
                    type="button"
                    class="btn btn-sm"
                    :data-testid="`user-cancel-revoke-sessions-${u.email}`"
                    @click="cancelConfirm(u.id, 'revoke')"
                  >
                    {{ t('admin.cancel') }}
                  </button>
                </template>
                <button
                  v-else
                  :ref="(el) => setButtonRef(triggerButtons, u.id, 'revoke', el)"
                  type="button"
                  class="btn btn-sm"
                  :disabled="busyUserId === u.id"
                  :data-testid="`user-revoke-sessions-${u.email}`"
                  @click="openConfirm(u.id, 'revoke')"
                >
                  {{ t('admin.users.revokeSessionsButton') }}
                </button>
              </template>
              <template v-if="canManage2FA">
                <template v-if="isConfirming(u.id, 'reset')">
                  <button
                    :ref="(el) => setButtonRef(confirmButtons, u.id, 'reset', el)"
                    type="button"
                    class="btn btn-sm btn-danger"
                    :disabled="busyUserId === u.id"
                    :data-testid="`user-confirm-reset-passkeys-${u.email}`"
                    @click="runConfirmed(u.id, 'reset')"
                  >
                    {{ t('admin.users.confirmResetPasskeysButton', { email: u.email }) }}
                  </button>
                  <button
                    type="button"
                    class="btn btn-sm"
                    :data-testid="`user-cancel-reset-passkeys-${u.email}`"
                    @click="cancelConfirm(u.id, 'reset')"
                  >
                    {{ t('admin.cancel') }}
                  </button>
                </template>
                <button
                  v-else
                  :ref="(el) => setButtonRef(triggerButtons, u.id, 'reset', el)"
                  type="button"
                  class="btn btn-sm"
                  :disabled="busyUserId === u.id"
                  :data-testid="`user-reset-passkeys-${u.email}`"
                  @click="openConfirm(u.id, 'reset')"
                >
                  {{ t('admin.users.resetPasskeysButton') }}
                </button>
              </template>
              <template v-if="canManageUsers && u.is_active">
                <template v-if="isConfirming(u.id, 'deactivate')">
                  <button
                    :ref="(el) => setButtonRef(confirmButtons, u.id, 'deactivate', el)"
                    type="button"
                    class="btn btn-sm btn-danger"
                    :disabled="busyUserId === u.id"
                    :data-testid="`user-confirm-deactivate-${u.email}`"
                    @click="runConfirmed(u.id, 'deactivate')"
                  >
                    {{ t('admin.users.confirmDeactivateButton') }}
                  </button>
                  <button
                    type="button"
                    class="btn btn-sm"
                    :data-testid="`user-cancel-deactivate-${u.email}`"
                    @click="cancelConfirm(u.id, 'deactivate')"
                  >
                    {{ t('admin.cancel') }}
                  </button>
                </template>
                <button
                  v-else
                  :ref="(el) => setButtonRef(triggerButtons, u.id, 'deactivate', el)"
                  type="button"
                  class="btn btn-sm"
                  :data-testid="`user-deactivate-${u.email}`"
                  @click="openConfirm(u.id, 'deactivate')"
                >
                  {{ t('admin.users.deactivateButton') }}
                </button>
              </template>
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
  padding: var(--card-padding);
}
.muted {
  margin: 0;
  color: var(--color-text-secondary);
}
.table-wrap {
  overflow-x: auto;
}
.data-table {
  width: 100%;
  border-collapse: collapse;
}
.data-table th,
.data-table td {
  text-align: left;
  padding: var(--space-2) var(--space-3);
  border-bottom: 1px solid var(--card-border);
}
.mono {
  font-family: var(--font-mono);
}
.row-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
}
.status-pill {
  display: inline-block;
  padding: var(--badge-padding-y) var(--badge-padding-x);
  border-radius: var(--badge-radius);
  background: var(--badge-bg);
  color: var(--badge-fg);
  font-size: var(--font-size-sm);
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
}
.btn:hover:not(:disabled) {
  border-color: var(--button-hover-border);
}
.btn-danger {
  color: var(--badge-alert-fg);
  border-color: var(--badge-alert-fg);
}
.btn-sm {
  padding: var(--space-1) var(--space-2);
  font-size: var(--font-size-sm);
}
</style>
