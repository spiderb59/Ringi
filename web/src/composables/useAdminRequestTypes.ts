import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getActiveApiClient,
  type CreateRequestTypeRequest,
  type RequestTypeDetail,
  type RequestTypeSummary,
  type UpdateRequestTypeRequest,
  type UserDirectoryItem,
  type WorkflowStep,
  type WorkflowStepInput,
} from '../api/client'
import { useToast } from './useToast'
import { useAdminErrorMessage, useAdminListState } from './useAdminList'

export type RequestTypeSort = 'code' | '-code' | 'name' | '-name'

export interface RequestTypeListQuery {
  search: string
  sort: RequestTypeSort
  limit: number
  offset: number
}

export type RequestTypeSavePayload =
  | { id: null; data: CreateRequestTypeRequest }
  | { id: string; code: string; data: UpdateRequestTypeRequest }

export function isRequestTypeSort(value: unknown): value is RequestTypeSort {
  return value === 'code' || value === '-code' || value === 'name' || value === '-name'
}

export function useAdminRequestTypes() {
  const { t } = useI18n()
  const toast = useToast()

  const requestTypes = ref<RequestTypeSummary[]>([])
  const steps = ref<WorkflowStep[]>([])
  const directory = ref<UserDirectoryItem[]>([])
  const activeType = ref<RequestTypeDetail | null>(null)

  const { total, limit, offset, sort, search, loading, loadError, applyQuery } =
    useAdminListState<RequestTypeSort>({
      defaultSort: 'code',
      isValidSort: isRequestTypeSort,
    })

  const formError = ref<string | null>(null)
  const saving = ref(false)
  const deletingId = ref<string | null>(null)
  const { errorMessage } = useAdminErrorMessage(t)

  async function fetchRequestTypes(): Promise<void> {
    const res = await getActiveApiClient().listAdminRequestTypes({
      search: search.value.trim() || undefined,
      sort: sort.value,
      limit: limit.value,
      offset: offset.value,
    })
    requestTypes.value = res.request_types
    total.value = res.total
    limit.value = res.limit
    offset.value = res.offset
  }

  async function loadPage(query?: Partial<RequestTypeListQuery>): Promise<void> {
    applyQuery(query)
    loading.value = true
    loadError.value = null
    try {
      await fetchRequestTypes()
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.requestTypes.loadError')
    } finally {
      loading.value = false
    }
  }

  async function loadDetail(typeId: string): Promise<RequestTypeDetail | null> {
    loading.value = true
    loadError.value = null
    formError.value = null
    try {
      const detail = await getActiveApiClient().getAdminRequestType(typeId)
      activeType.value = detail
      steps.value = detail.steps
      return detail
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.requestTypes.loadError')
      return null
    } finally {
      loading.value = false
    }
  }

  async function loadChainContext(typeId: string): Promise<void> {
    loading.value = true
    loadError.value = null
    formError.value = null
    try {
      const client = getActiveApiClient()
      const [detail, dir] = await Promise.all([
        client.getAdminRequestType(typeId),
        client.listUserDirectory({ limit: 100 }),
      ])
      activeType.value = detail
      steps.value = detail.steps
      directory.value = dir.users
    } catch (err) {
      loadError.value = errorMessage(err, 'admin.requestTypes.loadError')
    } finally {
      loading.value = false
    }
  }

  async function saveRequestType(payload: RequestTypeSavePayload): Promise<boolean> {
    saving.value = true
    formError.value = null
    try {
      if (payload.id === null) {
        const created = await getActiveApiClient().createRequestType(payload.data)
        toast.showSuccess(t('admin.requestTypes.createdToast', { code: created.code }))
      } else {
        await getActiveApiClient().updateRequestType(payload.id, payload.data)
        toast.showSuccess(t('admin.requestTypes.updatedToast', { code: payload.code }))
      }
      return true
    } catch (err) {
      formError.value = errorMessage(err, 'admin.requestTypes.saveError')
      return false
    } finally {
      saving.value = false
    }
  }

  async function deleteRequestType(rt: RequestTypeSummary): Promise<boolean> {
    deletingId.value = rt.id
    loadError.value = null
    try {
      await getActiveApiClient().deleteRequestType(rt.id)
      toast.showSuccess(t('admin.requestTypes.deletedToast', { code: rt.code }))
      await fetchRequestTypes()
      return true
    } catch (err) {
      toast.showError(errorMessage(err, 'admin.requestTypes.deleteError'))
      return false
    } finally {
      deletingId.value = null
    }
  }

  async function saveSteps(typeId: string, nextSteps: WorkflowStepInput[]): Promise<boolean> {
    saving.value = true
    formError.value = null
    try {
      const res = await getActiveApiClient().replaceRequestTypeSteps(typeId, { steps: nextSteps })
      steps.value = res.steps
      toast.showSuccess(t('admin.requestTypes.stepsSavedToast'))
      return true
    } catch (err) {
      formError.value = errorMessage(err, 'admin.requestTypes.saveError')
      return false
    } finally {
      saving.value = false
    }
  }

  return {
    requestTypes,
    steps,
    directory,
    activeType,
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
    loadDetail,
    loadChainContext,
    saveRequestType,
    deleteRequestType,
    saveSteps,
  }
}
