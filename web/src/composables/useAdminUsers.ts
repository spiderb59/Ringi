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
import { useToast } from './useToast'
import { localizeApiError } from '../i18n/errors'

export type UserSort = 'email' | '-email' | 'name' | '-name'

export interface UserFilterState {
  search: string
  department_id: string
  department_tier: '' | DepartmentTier
  status: '' | 'active' | 'inactive'
}

export interface UserListQuery extends UserFilterState {
  sort: UserSort
  limit: number
  offset: number
}

export type UserSavePayload =
  | { id: null; data: CreateUserRequest }
  | { id: string; email: string; data: UpdateUserRequest; role_ids: string[] }

const OPTION_FETCH_LIMIT = 100

export function isUserSort(value: unknown): value is UserSort {
  return value === 'email' || value === '-email' || value === 'name' || value === '-name'
}

export function useAdminUsers() {
  const { t } = useI18n()
  const auth = useAuthStore()
  const toast = useToast()

  const users = ref<AdminUserDetail[]>([])
  const departments = ref<AdminDepartmentDetail[]>([])
  const roles = ref<RoleDetail[]>([])
  const total = ref(0)
  const limit = ref(20)
  const offset = ref(0)
  const sort = ref<UserSort>('email')
  const loading = ref(true)
  const loadError = ref<string | null>(null)
  const saving = ref(false)
  const formError = ref<string | null>(null)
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
      return localizeApiError(err, t).banner
    }
    return t(fallbackKey)
  }

  async function loadOptions(): Promise<void> {
    const client = getActiveApiClient()
    const [deptRes, roleRes] = await Promise.all([
      canManageUsers.value
        ? client.listAdminDepartments({ limit: OPTION_FETCH_LIMIT })
        : Promise.resolve({
            departments: [] as AdminDepartmentDetail[],
            total: 0,
            limit: OPTION_FETCH_LIMIT,
            offset: 0,
          }),
      canManageRBAC.value
        ? client.listRoles({ limit: OPTION_FETCH_LIMIT })
        : Promise.resolve({
            roles: [] as RoleDetail[],
            total: 0,
            limit: OPTION_FETCH_LIMIT,
            offset: 0,
          }),
    ])
    departments.value = deptRes.departments
    roles.value = roleRes.roles
  }

  async function fetchUsers(): Promise<void> {
    const res = await getActiveApiClient().listAdminUsers({
      department_id: activeFilters.value.department_id || undefined,
      department_tier: activeFilters.value.department_tier || undefined,
      is_active:
        activeFilters.value.status === '' ? undefined : activeFilters.value.status === 'active',
      search: activeFilters.value.search.trim() || undefined,
      sort: sort.value,
      limit: limit.value,
      offset: offset.value,
    })
    users.value = res.users
    total.value = res.total
    limit.value = res.limit
    offset.value = res.offset
  }

  async function loadPage(query?: Partial<UserListQuery>): Promise<void> {
    if (query) {
      activeFilters.value = {
        search: query.search ?? activeFilters.value.search,
        department_id: query.department_id ?? activeFilters.value.department_id,
        department_tier: query.department_tier ?? activeFilters.value.department_tier,
        status: query.status ?? activeFilters.value.status,
      }
      if (query.sort && isUserSort(query.sort)) sort.value = query.sort
      if (query.limit !== undefined && query.limit > 0) limit.value = query.limit
      if (query.offset !== undefined && query.offset >= 0) offset.value = query.offset
    }
    loading.value = true
    loadError.value = null
    try {
      if (departments.value.length === 0 && roles.value.length === 0) {
        await loadOptions()
      }
      await fetchUsers()
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.users.loadError')
    } finally {
      loading.value = false
    }
  }

  async function loadAll(): Promise<void> {
    loading.value = true
    loadError.value = null
    try {
      await loadOptions()
      await fetchUsers()
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.users.loadError')
    } finally {
      loading.value = false
    }
  }

  async function loadFormContext(targetUserId?: string): Promise<AdminUserDetail | null> {
    loading.value = true
    loadError.value = null
    formError.value = null
    try {
      await loadOptions()
      const client = getActiveApiClient()
      const firstPage = await client.listAdminUsers({ limit: OPTION_FETCH_LIMIT, offset: 0 })
      const collected = [...firstPage.users]
      let found = targetUserId ? collected.find((u) => u.id === targetUserId) : undefined
      let nextOffset = firstPage.users.length
      while (targetUserId && !found && nextOffset < firstPage.total) {
        const page = await client.listAdminUsers({ limit: OPTION_FETCH_LIMIT, offset: nextOffset })
        if (page.users.length === 0) break
        collected.push(...page.users)
        found = page.users.find((u) => u.id === targetUserId)
        nextOffset += page.users.length
      }
      users.value = collected
      total.value = firstPage.total
      return found ?? null
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.users.loadError')
      return null
    } finally {
      loading.value = false
    }
  }

  async function saveUser(payload: UserSavePayload): Promise<boolean> {
    saving.value = true
    formError.value = null
    try {
      const client = getActiveApiClient()
      if (payload.id !== null) {
        if (canManageUsers.value) {
          await client.updateAdminUser(payload.id, payload.data)
        }
        if (canManageRBAC.value) {
          await client.replaceUserRoles(payload.id, { role_ids: payload.role_ids })
        }
        toast.showSuccess(t('admin.users.updatedToast', { email: payload.email }))
      } else {
        await client.createAdminUser(payload.data)
        toast.showSuccess(t('admin.users.createdToast', { email: payload.data.email }))
      }
      return true
    } catch (err) {
      const msg = errorMessage(err, 'admin.users.saveError')
      formError.value = msg
      toast.showError(msg)
      return false
    } finally {
      saving.value = false
    }
  }

  async function revokeSessions(userId: string): Promise<boolean> {
    busyUserId.value = userId
    try {
      const res = await getActiveApiClient().revokeUserSessions(userId)
      toast.showSuccess(t('admin.users.sessionsRevokedNotice', { count: res.revoked_count }))
      return true
    } catch (err) {
      toast.showError(errorMessage(err, 'admin.users.actionError'))
      return false
    } finally {
      busyUserId.value = null
    }
  }

  async function resetPasskeys(userId: string): Promise<boolean> {
    busyUserId.value = userId
    try {
      const res = await getActiveApiClient().resetUserPasskeys(userId)
      toast.showSuccess(t('admin.users.passkeysResetNotice', { count: res.revoked_count }))
      await fetchUsers()
      return true
    } catch (err) {
      toast.showError(errorMessage(err, 'admin.users.actionError'))
      return false
    } finally {
      busyUserId.value = null
    }
  }

  async function deactivateUser(userId: string, email?: string): Promise<boolean> {
    busyUserId.value = userId
    try {
      await getActiveApiClient().deactivateAdminUser(userId)
      toast.showSuccess(
        email ? t('admin.users.deactivatedToast', { email }) : t('admin.users.deactivatedNotice'),
      )
      await fetchUsers()
      return true
    } catch (err) {
      toast.showError(errorMessage(err, 'admin.users.actionError'))
      return false
    } finally {
      busyUserId.value = null
    }
  }

  return {
    users,
    departments,
    roles,
    total,
    limit,
    offset,
    sort,
    activeFilters,
    loading,
    loadError,
    formError,
    saving,
    busyUserId,
    canManageUsers,
    canManageRBAC,
    canManage2FA,
    loadAll,
    loadPage,
    loadFormContext,
    saveUser,
    revokeSessions,
    resetPasskeys,
    deactivateUser,
  }
}
