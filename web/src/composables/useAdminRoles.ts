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

export type RoleSavePayload =
  | { id: null; data: CreateRoleRequest }
  | { id: string; data: UpdateRoleRequest }

export function useAdminRoles() {
  const { t } = useI18n()

  const roles = ref<RoleDetail[]>([])
  const permissions = ref<PermissionItem[]>([])
  const loading = ref(true)
  const loadError = ref<string | null>(null)
  const notice = ref<string | null>(null)
  const actionError = ref<string | null>(null)
  const saving = ref(false)
  const deletingId = ref<string | null>(null)

  function errorMessage(err: unknown, fallbackKey: string): string {
    if (err instanceof ApiClientError) {
      return err.message
    }
    return t(fallbackKey)
  }

  async function loadAll(): Promise<void> {
    loading.value = true
    loadError.value = null
    try {
      const client = getActiveApiClient()
      const [roleRes, permRes] = await Promise.all([client.listRoles(), client.listPermissions()])
      roles.value = roleRes.roles
      permissions.value = permRes.permissions
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.roles.loadError')
    } finally {
      loading.value = false
    }
  }

  async function saveRole(payload: RoleSavePayload): Promise<boolean> {
    saving.value = true
    actionError.value = null
    notice.value = null
    try {
      const client = getActiveApiClient()
      if (payload.id !== null) {
        await client.updateRole(payload.id, payload.data)
        notice.value = t('admin.roles.updatedNotice')
      } else {
        await client.createRole(payload.data)
        notice.value = t('admin.roles.createdNotice')
      }
      await loadAll()
      return true
    } catch (err) {
      actionError.value = errorMessage(err, 'admin.roles.saveError')
      return false
    } finally {
      saving.value = false
    }
  }

  async function deleteRole(roleId: string): Promise<boolean> {
    deletingId.value = roleId
    actionError.value = null
    notice.value = null
    try {
      await getActiveApiClient().deleteRole(roleId)
      notice.value = t('admin.roles.deletedNotice')
      await loadAll()
      return true
    } catch (err) {
      actionError.value = errorMessage(err, 'admin.roles.deleteError')
      return false
    } finally {
      deletingId.value = null
    }
  }

  return {
    roles,
    permissions,
    loading,
    loadError,
    notice,
    actionError,
    saving,
    deletingId,
    loadAll,
    saveRole,
    deleteRole,
  }
}
