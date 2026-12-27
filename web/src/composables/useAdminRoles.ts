import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ApiClientError,
  getActiveApiClient,
  type CreateRoleRequest,
  type PermissionItem,
  type RoleDetail,
  type UpdateRoleRequest,
} from '../api/client'
import { useToast } from './useToast'
import { localizeApiError } from '../i18n/errors'

export type RoleSort = '' | 'code' | '-code' | 'name' | '-name'

export interface RoleListQuery {
  search: string
  sort: RoleSort
  limit: number
  offset: number
}

export type RoleSavePayload =
  | { id: null; data: CreateRoleRequest }
  | { id: string; code: string; data: UpdateRoleRequest }

const OPTION_FETCH_LIMIT = 100

export function isRoleSort(value: unknown): value is RoleSort {
  return value === '' || value === 'code' || value === '-code' || value === 'name' || value === '-name'
}

export function useAdminRoles() {
  const { t } = useI18n()
  const toast = useToast()

  const roles = ref<RoleDetail[]>([])
  const permissions = ref<PermissionItem[]>([])
  const total = ref(0)
  const limit = ref(20)
  const offset = ref(0)
  const sort = ref<RoleSort>('')
  const search = ref('')
  const loading = ref(true)
  const loadError = ref<string | null>(null)
  const formError = ref<string | null>(null)
  const saving = ref(false)
  const deletingId = ref<string | null>(null)

  function errorMessage(err: unknown, fallbackKey: string): string {
    if (err instanceof ApiClientError) {
      return localizeApiError(err, t).banner
    }
    return t(fallbackKey)
  }

  async function fetchRoles(): Promise<void> {
    const res = await getActiveApiClient().listRoles({
      search: search.value.trim() || undefined,
      sort: sort.value || undefined,
      limit: limit.value,
      offset: offset.value,
    })
    roles.value = res.roles
    total.value = res.total
    limit.value = res.limit
    offset.value = res.offset
  }

  async function loadPage(query?: Partial<RoleListQuery>): Promise<void> {
    if (query) {
      if (query.search !== undefined) search.value = query.search
      if (query.sort !== undefined && isRoleSort(query.sort)) sort.value = query.sort
      if (query.limit !== undefined && query.limit > 0) limit.value = query.limit
      if (query.offset !== undefined && query.offset >= 0) offset.value = query.offset
    }
    loading.value = true
    loadError.value = null
    try {
      await fetchRoles()
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.roles.loadError')
    } finally {
      loading.value = false
    }
  }

  async function loadFormContext(targetId?: string): Promise<RoleDetail | null> {
    loading.value = true
    loadError.value = null
    formError.value = null
    try {
      const client = getActiveApiClient()
      const [roleRes, permRes] = await Promise.all([
        client.listRoles({ limit: OPTION_FETCH_LIMIT, offset: 0 }),
        client.listPermissions(),
      ])
      permissions.value = permRes.permissions
      let found = targetId ? roleRes.roles.find((r) => r.id === targetId) : undefined
      let nextOffset = roleRes.roles.length
      while (targetId && !found && nextOffset < roleRes.total) {
        const page = await client.listRoles({ limit: OPTION_FETCH_LIMIT, offset: nextOffset })
        if (page.roles.length === 0) break
        found = page.roles.find((r) => r.id === targetId)
        nextOffset += page.roles.length
      }
      roles.value = roleRes.roles
      total.value = roleRes.total
      return found ?? null
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.roles.loadError')
      return null
    } finally {
      loading.value = false
    }
  }

  async function saveRole(payload: RoleSavePayload): Promise<boolean> {
    saving.value = true
    formError.value = null
    try {
      const client = getActiveApiClient()
      if (payload.id !== null) {
        await client.updateRole(payload.id, payload.data)
        toast.showSuccess(t('admin.roles.updatedToast', { code: payload.code }))
      } else {
        await client.createRole(payload.data)
        toast.showSuccess(t('admin.roles.createdToast', { code: payload.data.code }))
      }
      return true
    } catch (err) {
      const msg = errorMessage(err, 'admin.roles.saveError')
      formError.value = msg
      toast.showError(msg)
      return false
    } finally {
      saving.value = false
    }
  }

  async function deleteRole(roleId: string, code?: string): Promise<boolean> {
    deletingId.value = roleId
    try {
      await getActiveApiClient().deleteRole(roleId)
      toast.showSuccess(
        code ? t('admin.roles.deletedToast', { code }) : t('admin.roles.deletedNotice'),
      )
      await fetchRoles()
      return true
    } catch (err) {
      toast.showError(errorMessage(err, 'admin.roles.deleteError'))
      return false
    } finally {
      deletingId.value = null
    }
  }

  return {
    roles,
    permissions,
    total,
    limit,
    offset,
    sort,
    search,
    loading,
    loadError,
    formError,
    saving,
    deletingId,
    loadPage,
    loadFormContext,
    saveRole,
    deleteRole,
  }
}
