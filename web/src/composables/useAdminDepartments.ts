import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ApiClientError,
  getActiveApiClient,
  type AdminDepartmentDetail,
  type CreateDepartmentRequest,
  type TierLabelsResponse,
  type UpdateDepartmentRequest,
  type UpdateTierLabelsRequest,
  type UserDirectoryItem,
} from '../api/client'

export type DepartmentSavePayload =
  | { id: null; data: CreateDepartmentRequest }
  | { id: string; data: UpdateDepartmentRequest }

export function useAdminDepartments() {
  const { t } = useI18n()

  const departments = ref<AdminDepartmentDetail[]>([])
  const directory = ref<UserDirectoryItem[]>([])
  const tierLabels = ref<TierLabelsResponse | null>(null)
  const loading = ref(true)
  const loadError = ref<string | null>(null)
  const notice = ref<string | null>(null)
  const actionError = ref<string | null>(null)
  const saving = ref(false)
  const deletingId = ref<string | null>(null)
  const savingTierLabels = ref(false)
  const tierLabelsError = ref<string | null>(null)
  const tierLabelsNotice = ref<string | null>(null)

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
      const [deptRes, dirRes, tierRes] = await Promise.all([
        client.listAdminDepartments(),
        client.listUserDirectory(),
        client.getTierLabels(),
      ])
      departments.value = deptRes.departments
      directory.value = dirRes.users
      tierLabels.value = tierRes
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.departments.loadError')
    } finally {
      loading.value = false
    }
  }

  async function saveDepartment(payload: DepartmentSavePayload): Promise<boolean> {
    saving.value = true
    actionError.value = null
    notice.value = null
    try {
      const client = getActiveApiClient()
      if (payload.id !== null) {
        await client.updateDepartment(payload.id, payload.data)
        notice.value = t('admin.departments.updatedNotice')
      } else {
        await client.createDepartment(payload.data)
        notice.value = t('admin.departments.createdNotice')
      }
      await loadAll()
      return true
    } catch (err) {
      actionError.value = errorMessage(err, 'admin.departments.saveError')
      return false
    } finally {
      saving.value = false
    }
  }

  async function deleteDepartment(deptId: string): Promise<boolean> {
    deletingId.value = deptId
    actionError.value = null
    notice.value = null
    try {
      await getActiveApiClient().deleteDepartment(deptId)
      notice.value = t('admin.departments.deletedNotice')
      await loadAll()
      return true
    } catch (err) {
      actionError.value = errorMessage(err, 'admin.departments.deleteError')
      return false
    } finally {
      deletingId.value = null
    }
  }

  async function saveTierLabels(payload: UpdateTierLabelsRequest): Promise<void> {
    savingTierLabels.value = true
    tierLabelsError.value = null
    tierLabelsNotice.value = null
    try {
      tierLabels.value = await getActiveApiClient().updateTierLabels(payload)
      tierLabelsNotice.value = t('admin.departments.tierLabelsSavedNotice')
    } catch (err) {
      tierLabelsError.value = errorMessage(err, 'admin.departments.tierLabelsError')
    } finally {
      savingTierLabels.value = false
    }
  }

  return {
    departments,
    directory,
    tierLabels,
    loading,
    loadError,
    notice,
    actionError,
    saving,
    deletingId,
    savingTierLabels,
    tierLabelsError,
    tierLabelsNotice,
    loadAll,
    saveDepartment,
    deleteDepartment,
    saveTierLabels,
  }
}
