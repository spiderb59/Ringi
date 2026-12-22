<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ApiClientError,
  getActiveApiClient,
  type AdminDepartmentDetail,
  type AdminUserDetail,
  type DepartmentTier,
  type Locale,
  type RoleDetail,
} from '../../api/client'
import { useAuthStore } from '../../stores/auth'

const { t, locale } = useI18n()
const auth = useAuthStore()

const users = ref<AdminUserDetail[]>([])
const departments = ref<AdminDepartmentDetail[]>([])
const roles = ref<RoleDetail[]>([])
const loading = ref(true)
const loadError = ref<string | null>(null)
const notice = ref<string | null>(null)
const actionError = ref<string | null>(null)
const saving = ref(false)
const editingId = ref<string | null>(null)
type ConfirmActionKind = 'revoke' | 'reset' | 'deactivate'
const confirmAction = ref<{ userId: string; kind: ConfirmActionKind } | null>(null)
const busyUserId = ref<string | null>(null)

function isConfirming(userId: string, kind: ConfirmActionKind): boolean {
  return confirmAction.value?.userId === userId && confirmAction.value?.kind === kind
}

async function openConfirm(userId: string, kind: ConfirmActionKind, email: string): Promise<void> {
  confirmAction.value = { userId, kind }
  await nextTick()
  const testId =
    kind === 'revoke'
      ? `user-confirm-revoke-sessions-${email}`
      : kind === 'reset'
        ? `user-confirm-reset-passkeys-${email}`
        : `user-confirm-deactivate-${email}`
  const el = document.querySelector<HTMLButtonElement>(`[data-testid="${testId}"]`)
  el?.focus()
}

async function cancelConfirm(userId: string, kind: ConfirmActionKind, email: string): Promise<void> {
  if (isConfirming(userId, kind)) {
    confirmAction.value = null
  }
  await nextTick()
  const testId =
    kind === 'revoke'
      ? `user-revoke-sessions-${email}`
      : kind === 'reset'
        ? `user-reset-passkeys-${email}`
        : `user-deactivate-${email}`
  const el = document.querySelector<HTMLButtonElement>(`[data-testid="${testId}"]`)
  el?.focus()
}

const canManageUsers = computed(() => auth.user?.permissions.includes('users:manage') ?? false)
const canManageRBAC = computed(() => auth.user?.permissions.includes('rbac:manage') ?? false)
const canManage2FA = computed(() => auth.user?.permissions.includes('users:manage_2fa') ?? false)

const filters = reactive({
  search: '',
  department_id: '',
  department_tier: '' as '' | DepartmentTier,
  status: '' as '' | 'active' | 'inactive',
})

const form = reactive({
  email: '',
  password: '',
  display_name_ja: '',
  display_name_en: '',
  department_id: '',
  department_tier: 'employee' as DepartmentTier,
  reports_to_id: '',
  is_finance_approver: false,
  is_active: true,
  locale: 'ja' as Locale,
  role_ids: [] as string[],
})

function errorMessage(err: unknown, fallbackKey: string): string {
  if (err instanceof ApiClientError) {
    return err.message
  }
  return t(fallbackKey)
}

function deptName(deptId: string): string {
  const dept = departments.value.find((d) => d.id === deptId)
  if (!dept) return deptId
  return locale.value === 'ja' ? dept.name_ja : dept.name_en
}

function tierText(tier: DepartmentTier): string {
  if (tier === 'employee') return t('security.tierEmployee')
  if (tier === 'manager') return t('security.tierManager')
  return t('security.tierDepartmentHead')
}

function reportsToCandidates(): AdminUserDetail[] {
  return users.value.filter(
    (u) => u.is_active && u.department_id === form.department_id && u.id !== editingId.value,
  )
}

function resetForm(): void {
  editingId.value = null
  form.email = ''
  form.password = ''
  form.display_name_ja = ''
  form.display_name_en = ''
  form.department_id = departments.value[0]?.id ?? ''
  form.department_tier = 'employee'
  form.reports_to_id = ''
  form.is_finance_approver = false
  form.is_active = true
  form.locale = 'ja'
  form.role_ids = []
}

function startEdit(u: AdminUserDetail): void {
  editingId.value = u.id
  form.email = u.email
  form.password = ''
  form.display_name_ja = u.display_name_ja
  form.display_name_en = u.display_name_en
  form.department_id = u.department_id
  form.department_tier = u.department_tier
  form.reports_to_id = u.reports_to_id ?? ''
  form.is_finance_approver = u.is_finance_approver
  form.is_active = u.is_active
  form.locale = u.locale
  form.role_ids = roles.value.filter((r) => u.roles.includes(r.code)).map((r) => r.id)
  actionError.value = null
  notice.value = null
}

async function fetchUsers(): Promise<void> {
  const client = getActiveApiClient()
  const res = await client.listAdminUsers({
    department_id: filters.department_id || undefined,
    department_tier: filters.department_tier || undefined,
    is_active: filters.status === '' ? undefined : filters.status === 'active',
    search: filters.search.trim() || undefined,
  })
  users.value = res.users
}

async function loadAll(): Promise<void> {
  loading.value = true
  loadError.value = null
  try {
    const client = getActiveApiClient()
    const [deptRes, roleRes] = await Promise.all([
      canManageUsers.value
        ? client.listAdminDepartments()
        : Promise.resolve({ departments: [] as AdminDepartmentDetail[] }),
      canManageRBAC.value
        ? client.listRoles()
        : Promise.resolve({ roles: [] as RoleDetail[] }),
    ])
    departments.value = deptRes.departments
    roles.value = roleRes.roles
    if (!form.department_id && departments.value.length > 0) {
      form.department_id = departments.value[0].id
    }
    await fetchUsers()
  } catch (err) {
    loadError.value = errorMessage(err, 'admin.users.loadError')
  } finally {
    loading.value = false
  }
}

async function applyFilters(): Promise<void> {
  actionError.value = null
  try {
    await fetchUsers()
  } catch (err) {
    actionError.value = errorMessage(err, 'admin.users.loadError')
  }
}

async function handleSave(): Promise<void> {
  saving.value = true
  actionError.value = null
  notice.value = null
  try {
    const client = getActiveApiClient()
    if (editingId.value) {
      if (canManageUsers.value) {
        await client.updateAdminUser(editingId.value, {
          display_name_ja: form.display_name_ja.trim(),
          display_name_en: form.display_name_en.trim(),
          department_id: form.department_id,
          department_tier: form.department_tier,
          reports_to_id: form.reports_to_id || null,
          is_finance_approver: form.is_finance_approver,
          is_active: form.is_active,
        })
      }
      if (canManageRBAC.value) {
        await client.replaceUserRoles(editingId.value, { role_ids: [...form.role_ids] })
      }
      notice.value = t('admin.users.updatedNotice')
    } else {
      await client.createAdminUser({
        email: form.email.trim(),
        password: form.password,
        display_name_ja: form.display_name_ja.trim(),
        display_name_en: form.display_name_en.trim(),
        department_id: form.department_id,
        department_tier: form.department_tier,
        reports_to_id: form.reports_to_id || null,
        is_finance_approver: form.is_finance_approver,
        locale: form.locale,
        role_ids: [...form.role_ids],
      })
      notice.value = t('admin.users.createdNotice')
    }
    resetForm()
    await fetchUsers()
  } catch (err) {
    actionError.value = errorMessage(err, 'admin.users.saveError')
  } finally {
    saving.value = false
  }
}

async function handleRevokeSessions(userId: string): Promise<void> {
  busyUserId.value = userId
  actionError.value = null
  notice.value = null
  try {
    const res = await getActiveApiClient().revokeUserSessions(userId)
    confirmAction.value = null
    notice.value = t('admin.users.sessionsRevokedNotice', { count: res.revoked_count })
  } catch (err) {
    actionError.value = errorMessage(err, 'admin.users.actionError')
  } finally {
    busyUserId.value = null
  }
}

async function handleResetPasskeys(userId: string): Promise<void> {
  busyUserId.value = userId
  actionError.value = null
  notice.value = null
  try {
    const res = await getActiveApiClient().resetUserPasskeys(userId)
    confirmAction.value = null
    notice.value = t('admin.users.passkeysResetNotice', { count: res.revoked_count })
    await fetchUsers()
  } catch (err) {
    actionError.value = errorMessage(err, 'admin.users.actionError')
  } finally {
    busyUserId.value = null
  }
}

async function handleDeactivate(userId: string): Promise<void> {
  busyUserId.value = userId
  actionError.value = null
  notice.value = null
  try {
    await getActiveApiClient().deactivateAdminUser(userId)
    confirmAction.value = null
    notice.value = t('admin.users.deactivatedNotice')
    await fetchUsers()
  } catch (err) {
    actionError.value = errorMessage(err, 'admin.users.actionError')
  } finally {
    busyUserId.value = null
  }
}

onMounted(loadAll)
</script>

<template>
  <section class="admin-view" data-testid="admin-users-view">
    <header class="view-header">
      <h2>{{ t('admin.users.heading') }}</h2>
      <p class="view-description">{{ t('admin.users.description') }}</p>
    </header>

    <div v-if="notice" class="notice-banner" role="status" data-testid="users-notice">
      {{ notice }}
    </div>
    <div v-if="actionError" class="error-banner" role="alert" data-testid="users-error">
      {{ actionError }}
    </div>

    <div v-if="loading" class="panel" aria-live="polite">{{ t('admin.loading') }}</div>
    <div v-else-if="loadError" class="panel" role="alert">
      <p>{{ loadError }}</p>
      <button type="button" class="btn" @click="loadAll">{{ t('admin.retry') }}</button>
    </div>
    <template v-else>
      <form class="panel filter-bar" data-testid="users-filter-form" @submit.prevent="applyFilters">
        <label class="field">
          <span>{{ t('admin.users.filterSearchLabel') }}</span>
          <input v-model="filters.search" type="search" data-testid="users-filter-search" />
        </label>
        <label class="field">
          <span>{{ t('admin.users.filterDepartmentLabel') }}</span>
          <select v-model="filters.department_id" data-testid="users-filter-department">
            <option value="">{{ t('admin.users.filterAll') }}</option>
            <option v-for="d in departments" :key="d.id" :value="d.id">
              {{ locale === 'ja' ? d.name_ja : d.name_en }}
            </option>
          </select>
        </label>
        <label class="field">
          <span>{{ t('admin.users.filterTierLabel') }}</span>
          <select v-model="filters.department_tier" data-testid="users-filter-tier">
            <option value="">{{ t('admin.users.filterAll') }}</option>
            <option value="employee">{{ t('security.tierEmployee') }}</option>
            <option value="manager">{{ t('security.tierManager') }}</option>
            <option value="department_head">{{ t('security.tierDepartmentHead') }}</option>
          </select>
        </label>
        <label class="field">
          <span>{{ t('admin.users.filterStatusLabel') }}</span>
          <select v-model="filters.status" data-testid="users-filter-status">
            <option value="">{{ t('admin.users.filterAll') }}</option>
            <option value="active">{{ t('admin.active') }}</option>
            <option value="inactive">{{ t('admin.inactive') }}</option>
          </select>
        </label>
        <button type="submit" class="btn">{{ t('admin.users.applyFiltersButton') }}</button>
      </form>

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
                    @click="startEdit(u)"
                  >
                    {{ t('admin.edit') }}
                  </button>
                  <template v-if="canManageUsers">
                    <template v-if="isConfirming(u.id, 'revoke')">
                      <button
                        type="button"
                        class="btn btn-sm btn-danger"
                        :disabled="busyUserId === u.id"
                        :data-testid="`user-confirm-revoke-sessions-${u.email}`"
                        @click="handleRevokeSessions(u.id)"
                      >
                        {{ t('admin.users.confirmRevokeSessionsButton', { email: u.email }) }}
                      </button>
                      <button
                        type="button"
                        class="btn btn-sm"
                        :data-testid="`user-cancel-revoke-sessions-${u.email}`"
                        @click="cancelConfirm(u.id, 'revoke', u.email)"
                      >
                        {{ t('admin.cancel') }}
                      </button>
                    </template>
                    <button
                      v-else
                      type="button"
                      class="btn btn-sm"
                      :disabled="busyUserId === u.id"
                      :data-testid="`user-revoke-sessions-${u.email}`"
                      @click="openConfirm(u.id, 'revoke', u.email)"
                    >
                      {{ t('admin.users.revokeSessionsButton') }}
                    </button>
                  </template>
                  <template v-if="canManage2FA">
                    <template v-if="isConfirming(u.id, 'reset')">
                      <button
                        type="button"
                        class="btn btn-sm btn-danger"
                        :disabled="busyUserId === u.id"
                        :data-testid="`user-confirm-reset-passkeys-${u.email}`"
                        @click="handleResetPasskeys(u.id)"
                      >
                        {{ t('admin.users.confirmResetPasskeysButton', { email: u.email }) }}
                      </button>
                      <button
                        type="button"
                        class="btn btn-sm"
                        :data-testid="`user-cancel-reset-passkeys-${u.email}`"
                        @click="cancelConfirm(u.id, 'reset', u.email)"
                      >
                        {{ t('admin.cancel') }}
                      </button>
                    </template>
                    <button
                      v-else
                      type="button"
                      class="btn btn-sm"
                      :disabled="busyUserId === u.id"
                      :data-testid="`user-reset-passkeys-${u.email}`"
                      @click="openConfirm(u.id, 'reset', u.email)"
                    >
                      {{ t('admin.users.resetPasskeysButton') }}
                    </button>
                  </template>
                  <template v-if="canManageUsers && u.is_active">
                    <template v-if="isConfirming(u.id, 'deactivate')">
                      <button
                        type="button"
                        class="btn btn-sm btn-danger"
                        :disabled="busyUserId === u.id"
                        :data-testid="`user-confirm-deactivate-${u.email}`"
                        @click="handleDeactivate(u.id)"
                      >
                        {{ t('admin.users.confirmDeactivateButton') }}
                      </button>
                      <button
                        type="button"
                        class="btn btn-sm"
                        :data-testid="`user-cancel-deactivate-${u.email}`"
                        @click="cancelConfirm(u.id, 'deactivate', u.email)"
                      >
                        {{ t('admin.cancel') }}
                      </button>
                    </template>
                    <button
                      v-else
                      type="button"
                      class="btn btn-sm"
                      :data-testid="`user-deactivate-${u.email}`"
                      @click="openConfirm(u.id, 'deactivate', u.email)"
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

      <form
        v-if="canManageUsers || editingId"
        class="panel form-grid"
        data-testid="user-form"
        @submit.prevent="handleSave"
      >
        <h3>{{ editingId ? t('admin.users.editHeading') : t('admin.users.createHeading') }}</h3>
        <label class="field">
          <span>{{ t('admin.users.emailLabel') }}</span>
          <input
            v-model="form.email"
            type="email"
            required
            autocomplete="off"
            :disabled="editingId !== null"
            data-testid="user-input-email"
          />
        </label>
        <label v-if="!editingId" class="field">
          <span>{{ t('admin.users.passwordLabel') }}</span>
          <input
            v-model="form.password"
            type="password"
            required
            minlength="12"
            autocomplete="new-password"
            data-testid="user-input-password"
          />
        </label>
        <label class="field">
          <span>{{ t('admin.users.nameJaLabel') }}</span>
          <input
            v-model="form.display_name_ja"
            type="text"
            required
            autocomplete="off"
            :disabled="!canManageUsers"
            data-testid="user-input-name-ja"
          />
        </label>
        <label class="field">
          <span>{{ t('admin.users.nameEnLabel') }}</span>
          <input
            v-model="form.display_name_en"
            type="text"
            required
            autocomplete="off"
            :disabled="!canManageUsers"
            data-testid="user-input-name-en"
          />
        </label>
        <label class="field">
          <span>{{ t('admin.users.departmentLabel') }}</span>
          <select
            v-model="form.department_id"
            required
            :disabled="!canManageUsers"
            data-testid="user-select-department"
          >
            <option v-for="d in departments" :key="d.id" :value="d.id">
              {{ locale === 'ja' ? d.name_ja : d.name_en }}
            </option>
          </select>
        </label>
        <label class="field">
          <span>{{ t('admin.users.tierLabel') }}</span>
          <select
            v-model="form.department_tier"
            :disabled="!canManageUsers"
            data-testid="user-select-tier"
          >
            <option value="employee">{{ t('security.tierEmployee') }}</option>
            <option value="manager">{{ t('security.tierManager') }}</option>
            <option value="department_head">{{ t('security.tierDepartmentHead') }}</option>
          </select>
        </label>
        <label class="field">
          <span>{{ t('admin.users.reportsToLabel') }}</span>
          <select v-model="form.reports_to_id" :disabled="!canManageUsers">
            <option value="">{{ t('admin.none') }}</option>
            <option v-for="cand in reportsToCandidates()" :key="cand.id" :value="cand.id">
              {{ locale === 'ja' ? cand.display_name_ja : cand.display_name_en }}
            </option>
          </select>
        </label>
        <label v-if="!editingId" class="field">
          <span>{{ t('admin.users.localeLabel') }}</span>
          <select v-model="form.locale">
            <option value="ja">JA</option>
            <option value="en">EN</option>
          </select>
        </label>
        <label class="checkbox-field">
          <input v-model="form.is_finance_approver" type="checkbox" :disabled="!canManageUsers" />
          <span>{{ t('admin.users.financeApproverLabel') }}</span>
        </label>
        <label v-if="editingId" class="checkbox-field">
          <input v-model="form.is_active" type="checkbox" :disabled="!canManageUsers" />
          <span>{{ t('admin.users.activeLabel') }}</span>
        </label>

        <fieldset v-if="canManageRBAC && roles.length > 0" class="perm-fieldset">
          <legend>{{ t('admin.users.rolesLabel') }}</legend>
          <label v-for="r in roles" :key="r.id" class="checkbox-field">
            <input
              v-model="form.role_ids"
              type="checkbox"
              :value="r.id"
              :data-testid="`user-role-checkbox-${r.code}`"
            />
            <span>{{ locale === 'ja' ? r.name_ja : r.name_en }} ({{ r.code }})</span>
          </label>
        </fieldset>

        <div class="form-actions">
          <button
            type="submit"
            class="btn btn-primary"
            :disabled="saving"
            data-testid="user-submit"
          >
            {{
              saving ? t('admin.saving') : editingId ? t('admin.save') : t('admin.users.createButton')
            }}
          </button>
          <button v-if="editingId" type="button" class="btn" @click="resetForm">
            {{ t('admin.cancel') }}
          </button>
        </div>
      </form>
    </template>
  </section>
</template>

<style scoped>
.admin-view {
  display: grid;
  gap: var(--space-4);
}
.view-header h2,
.panel h3 {
  margin: 0 0 var(--space-1);
}
.view-description,
.muted {
  margin: 0;
  color: var(--color-text-secondary);
}
.panel {
  background: var(--card-bg);
  border: 1px solid var(--card-border);
  border-radius: var(--card-radius);
  padding: var(--card-padding);
}
.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  align-items: end;
}
.notice-banner {
  background: var(--badge-bg);
  color: var(--badge-fg);
  border: 1px solid var(--card-border);
  border-radius: var(--button-radius);
  padding: var(--space-3);
}
.error-banner {
  background: var(--badge-bg);
  color: var(--badge-alert-fg);
  border: 1px solid var(--badge-alert-fg);
  border-radius: var(--button-radius);
  padding: var(--space-3);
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
.row-actions,
.form-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
}
.form-grid {
  display: grid;
  gap: var(--space-3);
}
.field {
  display: grid;
  gap: var(--space-1);
}
.field input,
.field select {
  background: var(--input-bg);
  border: 1px solid var(--input-border);
  border-radius: var(--input-radius);
  padding: var(--input-padding-y) var(--input-padding-x);
  color: var(--color-text-primary);
  font-family: var(--font-ui);
}
.checkbox-field {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}
.perm-fieldset {
  border: 1px solid var(--card-border);
  border-radius: var(--button-radius);
  padding: var(--space-3);
  display: grid;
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
  font-size: var(--font-size-sm);
}
</style>
