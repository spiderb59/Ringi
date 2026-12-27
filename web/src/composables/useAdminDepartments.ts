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
import { useToast } from './useToast'
import { localizeApiError } from '../i18n/errors'

export type DepartmentSort = 'code' | '-code' | 'name' | '-name'

export interface DepartmentListQuery {
  search: string
  sort: DepartmentSort
  limit: number
  offset: number
}

export type DepartmentSavePayload =
  | { id: null; data: CreateDepartmentRequest }
  | { id: string; code: string; data: UpdateDepartmentRequest }

const OPTION_FETCH_LIMIT = 100

export function isDepartmentSort(value: unknown): value is DepartmentSort {
  return value === 'code' || value === '-code' || value === 'name' || value === '-name'
}

export function useAdminDepartments() {
  const { t } = useI18n()
  const toast = useToast()

  const departments = ref<AdminDepartmentDetail[]>([])
  const directory = ref<UserDirectoryItem[]>([])
  const tierLabels = ref<TierLabelsResponse | null>(null)
  const total = ref(0)
  const limit = ref(20)
  const offset = ref(0)
  const sort = ref<DepartmentSort>('code')
  const search = ref('')
  const loading = ref(true)
  const loadError = ref<string | null>(null)
  const formError = ref<string | null>(null)
  const saving = ref(false)
  const deletingId = ref<string | null>(null)
  const savingTierLabels = ref(false)
  const tierLabelsError = ref<string | null>(null)
  const tierLabelsNotice = ref<string | null>(null)

  function errorMessage(err: unknown, fallbackKey: string): string {
    if (err instanceof ApiClientError) {
      return localizeApiError(err, t).banner
    }
    return t(fallbackKey)
  }

  async function fetchDepartments(): Promise<void> {
    const res = await getActiveApiClient().listAdminDepartments({
      search: search.value.trim() || undefined,
      sort: sort.value,
      limit: limit.value,
      offset: offset.value,
    })
    departments.value = res.departments
    total.value = res.total
    limit.value = res.limit
    offset.value = res.offset
  }

  async function loadPage(query?: Partial<DepartmentListQuery>): Promise<void> {
    if (query) {
      if (query.search !== undefined) search.value = query.search
      if (query.sort && isDepartmentSort(query.sort)) sort.value = query.sort
      if (query.limit !== undefined && query.limit > 0) limit.value = query.limit
      if (query.offset !== undefined && query.offset >= 0) offset.value = query.offset
    }
    loading.value = true
    loadError.value = null
    try {
      await fetchDepartments()
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.departments.loadError')
    } finally {
      loading.value = false
    }
  }

  async function loadFormContext(targetId?: string): Promise<AdminDepartmentDetail | null> {
    loading.value = true
    loadError.value = null
    formError.value = null
    try {
      const client = getActiveApiClient()
      const [deptRes, dirRes] = await Promise.all([
        client.listAdminDepartments({ limit: OPTION_FETCH_LIMIT, offset: 0 }),
        client.listUserDirectory({ limit: OPTION_FETCH_LIMIT }),
      ])
      directory.value = dirRes.users
      let found = targetId ? deptRes.departments.find((d) => d.id === targetId) : undefined
      let nextOffset = deptRes.departments.length
      while (targetId && !found && nextOffset < deptRes.total) {
        const page = await client.listAdminDepartments({
          limit: OPTION_FETCH_LIMIT,
          offset: nextOffset,
        })
        if (page.departments.length === 0) break
        found = page.departments.find((d) => d.id === targetId)
        nextOffset += page.departments.length
      }
      departments.value = deptRes.departments
      total.value = deptRes.total
      return found ?? null
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.departments.loadError')
      return null
    } finally {
      loading.value = false
    }
  }

  async function loadTierLabels(): Promise<void> {
    loading.value = true
    loadError.value = null
    tierLabelsError.value = null
    try {
      tierLabels.value = await getActiveApiClient().getTierLabels()
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.departments.tierLabelsError')
    } finally {
      loading.value = false
    }
  }

  async function saveDepartment(payload: DepartmentSavePayload): Promise<boolean> {
    saving.value = true
    formError.value = null
    try {
      const client = getActiveApiClient()
      if (payload.id !== null) {
        await client.updateDepartment(payload.id, payload.data)
        toast.showSuccess(t('admin.departments.updatedToast', { code: payload.code }))
      } else {
        await client.createDepartment(payload.data)
        toast.showSuccess(t('admin.departments.createdToast', { code: payload.data.code }))
      }
      return true
    } catch (err) {
      const msg = errorMessage(err, 'admin.departments.saveError')
      formError.value = msg
      toast.showError(msg)
      return false
    } finally {
      saving.value = false
    }
  }

  async function deleteDepartment(deptId: string, code?: string): Promise<boolean> {
    deletingId.value = deptId
    try {
      await getActiveApiClient().deleteDepartment(deptId)
      toast.showSuccess(
        code
          ? t('admin.departments.deletedToast', { code })
          : t('admin.departments.deletedNotice'),
      )
      await fetchDepartments()
      return true
    } catch (err) {
      toast.showError(errorMessage(err, 'admin.departments.deleteError'))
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
      const msg = t('admin.departments.tierLabelsSavedNotice')
      tierLabelsNotice.value = msg
      toast.showSuccess(msg)
    } catch (err) {
      const msg = errorMessage(err, 'admin.departments.tierLabelsError')
      tierLabelsError.value = msg
      toast.showError(msg)
      if (err instanceof ApiClientError && err.status === 409) {
        try {
          tierLabels.value = await getActiveApiClient().getTierLabels()
        } catch {
          // Keep existing form state if reload fails transiently.
        }
      }
    } finally {
      savingTierLabels.value = false
    }
  }

  return {
    departments,
    directory,
    tierLabels,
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
    savingTierLabels,
    tierLabelsError,
    tierLabelsNotice,
    loadPage,
    loadFormContext,
    loadTierLabels,
    saveDepartment,
    deleteDepartment,
    saveTierLabels,
  }
}
