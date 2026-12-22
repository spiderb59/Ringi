import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ApiClientError,
  getActiveApiClient,
  type AdminDepartmentDetail,
  type AdminUserDetail,
  type CreateUserRequest,
  type DepartmentTier,
  type RoleDetail,
  type UpdateUserRequest,
} from '../api/client'
import { useAuthStore } from '../stores/auth'

export interface UserFilterState {
  search: string
  department_id: string
  department_tier: '' | DepartmentTier
  status: '' | 'active' | 'inactive'
}

export type UserSavePayload =
  | { id: null; data: CreateUserRequest }
  | { id: string; data: UpdateUserRequest; role_ids: string[] }

export function useAdminUsers() {
  const { t } = useI18n()
  const auth = useAuthStore()

  const users = ref<AdminUserDetail[]>([])
  const departments = ref<AdminDepartmentDetail[]>([])
  const roles = ref<RoleDetail[]>([])
  const loading = ref(true)
  const loadError = ref<string | null>(null)
  const notice = ref<string | null>(null)
  const actionError = ref<string | null>(null)
  const saving = ref(false)
  const busyUserId = ref<string | null>(null)
  const activeFilters = ref<UserFilterState>({
    search: '',
    department_id: '',
    department_tier: '',
    status: '',
  })

  const canManageUsers = computed(() => auth.user?.permissions.includes('users:manage') ?? false)
  const canManageRBAC = computed(() => auth.user?.permissions.includes('rbac:manage') ?? false)
  const canManage2FA = computed(() => auth.user?.permissions.includes('users:manage_2fa') ?? false)

  function errorMessage(err: unknown, fallbackKey: string): string {
    if (err instanceof ApiClientError) {
      return err.message
    }
    return t(fallbackKey)
  }

  async function fetchUsers(filters: UserFilterState = activeFilters.value): Promise<void> {
    const res = await getActiveApiClient().listAdminUsers({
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
          ? client.listAdminDepartments({ limit: 100 })
          : Promise.resolve({
              departments: [] as AdminDepartmentDetail[],
              total: 0,
              limit: 100,
              offset: 0,
            }),
        canManageRBAC.value
          ? client.listRoles({ limit: 100 })
          : Promise.resolve({ roles: [] as RoleDetail[], total: 0, limit: 100, offset: 0 }),
      ])
      departments.value = deptRes.departments
      roles.value = roleRes.roles
      await fetchUsers()
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.users.loadError')
    } finally {
      loading.value = false
    }
  }

  async function applyFilters(filters: UserFilterState): Promise<void> {
    activeFilters.value = { ...filters }
    actionError.value = null
    try {
      await fetchUsers(activeFilters.value)
    } catch (err) {
      actionError.value = errorMessage(err, 'admin.users.loadError')
    }
  }

  async function saveUser(payload: UserSavePayload): Promise<boolean> {
    saving.value = true
    actionError.value = null
    notice.value = null
    try {
      const client = getActiveApiClient()
      if (payload.id !== null) {
        if (canManageUsers.value) {
          await client.updateAdminUser(payload.id, payload.data)
        }
        if (canManageRBAC.value) {
          await client.replaceUserRoles(payload.id, { role_ids: payload.role_ids })
        }
        notice.value = t('admin.users.updatedNotice')
      } else {
        await client.createAdminUser(payload.data)
        notice.value = t('admin.users.createdNotice')
      }
      await fetchUsers()
      return true
    } catch (err) {
      actionError.value = errorMessage(err, 'admin.users.saveError')
      return false
    } finally {
      saving.value = false
    }
  }

  async function revokeSessions(userId: string): Promise<boolean> {
    busyUserId.value = userId
    actionError.value = null
    notice.value = null
    try {
      const res = await getActiveApiClient().revokeUserSessions(userId)
      notice.value = t('admin.users.sessionsRevokedNotice', { count: res.revoked_count })
      return true
    } catch (err) {
      actionError.value = errorMessage(err, 'admin.users.actionError')
      return false
    } finally {
      busyUserId.value = null
    }
  }

  async function resetPasskeys(userId: string): Promise<boolean> {
    busyUserId.value = userId
    actionError.value = null
    notice.value = null
    try {
      const res = await getActiveApiClient().resetUserPasskeys(userId)
      notice.value = t('admin.users.passkeysResetNotice', { count: res.revoked_count })
      await fetchUsers()
      return true
    } catch (err) {
      actionError.value = errorMessage(err, 'admin.users.actionError')
      return false
    } finally {
      busyUserId.value = null
    }
  }

  async function deactivateUser(userId: string): Promise<boolean> {
    busyUserId.value = userId
    actionError.value = null
    notice.value = null
    try {
      await getActiveApiClient().deactivateAdminUser(userId)
      notice.value = t('admin.users.deactivatedNotice')
      await fetchUsers()
      return true
    } catch (err) {
      actionError.value = errorMessage(err, 'admin.users.actionError')
      return false
    } finally {
      busyUserId.value = null
    }
  }

  return {
    users,
    departments,
    roles,
    loading,
    loadError,
    notice,
    actionError,
    saving,
    busyUserId,
    canManageUsers,
    canManageRBAC,
    canManage2FA,
    loadAll,
    applyFilters,
    saveUser,
    revokeSessions,
    resetPasskeys,
    deactivateUser,
  }
}
