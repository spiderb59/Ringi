import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getActiveApiClient,
  type CommentItem,
  type CreateDraftPayload,
  type PendingRequestItem,
  type PreviewChainResponse,
  type RequestDetail,
  type RequestSummary,
  type RequestTypeSummary,
  type UpdateDraftPayload,
  type UserDirectoryItem,
  type WatcherItem,
  type WorkflowListFilter,
} from '../api/client'
import { localizeApiError } from '../i18n/errors'
import { useToast } from './useToast'

export type RequestListScope = 'my' | 'watched' | 'department'

export function useWorkflow() {
  const { t } = useI18n()
  const toast = useToast()

  const loading = ref(false)
  const saving = ref(false)
  const error = ref('')

  const pendingItems = ref<PendingRequestItem[]>([])
  const pendingTotal = ref(0)

  const listItems = ref<RequestSummary[]>([])
  const listTotal = ref(0)

  const detail = ref<RequestDetail | null>(null)
  const watchers = ref<WatcherItem[]>([])
  const comments = ref<CommentItem[]>([])
  const commentsTotal = ref(0)

  const requestTypes = ref<RequestTypeSummary[]>([])
  const directoryUsers = ref<UserDirectoryItem[]>([])
  const preview = ref<PreviewChainResponse | null>(null)

  function handleError(err: unknown): string {
    const msg = localizeApiError(err, t).banner
    error.value = msg
    toast.showError(msg)
    return msg
  }

  async function fetchPending(limit = 20, offset = 0): Promise<void> {
    loading.value = true
    error.value = ''
    try {
      const res = await getActiveApiClient().listPendingDashboard({ limit, offset })
      pendingItems.value = res.requests
      pendingTotal.value = res.total
    } catch (err) {
      handleError(err)
    } finally {
      loading.value = false
    }
  }

  async function fetchList(
    scope: RequestListScope,
    filter: WorkflowListFilter = {},
  ): Promise<void> {
    loading.value = true
    error.value = ''
    try {
      const api = getActiveApiClient()
      const res =
        scope === 'watched'
          ? await api.listWatchedRequests(filter)
          : scope === 'department'
            ? await api.listDepartmentRequests(filter)
            : await api.listMyRequests(filter)
      listItems.value = res.requests
      listTotal.value = res.total
    } catch (err) {
      handleError(err)
    } finally {
      loading.value = false
    }
  }

  async function fetchDetail(requestId: string): Promise<RequestDetail | null> {
    loading.value = true
    error.value = ''
    try {
      const api = getActiveApiClient()
      const [req, wRes, cRes] = await Promise.all([
        api.getRequestDetail(requestId),
        api.listRequestWatchers(requestId),
        api.listRequestComments(requestId, { limit: 50, offset: 0 }),
      ])
      detail.value = req
      watchers.value = wRes.watchers
      comments.value = cRes.comments
      commentsTotal.value = cRes.comments.length
      return req
    } catch (err) {
      detail.value = null
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function fetchPrint(requestId: string): Promise<RequestDetail | null> {
    loading.value = true
    error.value = ''
    try {
      const res = await getActiveApiClient().getRequestPrint(requestId)
      detail.value = res
      return res
    } catch (err) {
      detail.value = null
      error.value = localizeApiError(err, t).banner
      return null
    } finally {
      loading.value = false
    }
  }

  async function loadComposeOptions(): Promise<void> {
    loading.value = true
    error.value = ''
    try {
      const api = getActiveApiClient()
      const [rtRes, dirRes] = await Promise.all([
        api.listRequestTypes({ limit: 100, offset: 0 }),
        api.listUserDirectory({ limit: 100, offset: 0 }),
      ])
      requestTypes.value = rtRes.request_types
      directoryUsers.value = dirRes.users
    } catch (err) {
      handleError(err)
    } finally {
      loading.value = false
    }
  }

  async function loadPreview(typeId: string, amountYen?: number | null): Promise<void> {
    if (!typeId) {
      preview.value = null
      return
    }
    try {
      preview.value = await getActiveApiClient().previewRequestTypeChain(typeId, {
        amount_yen: amountYen ?? null,
      })
    } catch {
      preview.value = null
    }
  }

  async function createDraft(payload: CreateDraftPayload): Promise<RequestDetail | null> {
    saving.value = true
    error.value = ''
    try {
      const created = await getActiveApiClient().createRequestDraft(payload)
      detail.value = created
      return created
    } catch (err) {
      handleError(err)
      return null
    } finally {
      saving.value = false
    }
  }

  async function updateDraft(
    requestId: string,
    payload: UpdateDraftPayload,
  ): Promise<RequestDetail | null> {
    saving.value = true
    error.value = ''
    try {
      const updated = await getActiveApiClient().updateRequestDraft(requestId, payload)
      detail.value = updated
      return updated
    } catch (err) {
      handleError(err)
      return null
    } finally {
      saving.value = false
    }
  }

  async function submitDraft(requestId: string): Promise<RequestDetail | null> {
    saving.value = true
    error.value = ''
    try {
      const res = await getActiveApiClient().submitRequest(requestId)
      detail.value = res
      toast.showSuccess(t('workflow.toastSubmitted'))
      return res
    } catch (err) {
      handleError(err)
      return null
    } finally {
      saving.value = false
    }
  }

  async function resubmit(
    requestId: string,
    payload: UpdateDraftPayload,
  ): Promise<RequestDetail | null> {
    saving.value = true
    error.value = ''
    try {
      const res = await getActiveApiClient().resubmitRequest(requestId, payload)
      detail.value = res
      toast.showSuccess(t('workflow.toastResubmitted'))
      return res
    } catch (err) {
      handleError(err)
      return null
    } finally {
      saving.value = false
    }
  }

  async function withdraw(requestId: string, reason: string): Promise<RequestDetail | null> {
    saving.value = true
    error.value = ''
    try {
      const res = await getActiveApiClient().withdrawRequest(requestId, reason)
      detail.value = res
      toast.showSuccess(t('workflow.toastWithdrawn'))
      return res
    } catch (err) {
      handleError(err)
      return null
    } finally {
      saving.value = false
    }
  }

  async function actOnStep(
    requestId: string,
    stepId: string,
    action: 'approve' | 'return' | 'reject',
    comment: string,
  ): Promise<RequestDetail | null> {
    saving.value = true
    error.value = ''
    try {
      const api = getActiveApiClient()
      const res =
        action === 'approve'
          ? await api.approveRequestStep(requestId, stepId, comment)
          : action === 'return'
            ? await api.returnRequestStep(requestId, stepId, comment)
            : await api.rejectRequestStep(requestId, stepId, comment)
      detail.value = res
      toast.showSuccess(t(`workflow.toastStep_${action}`))
      return res
    } catch (err) {
      handleError(err)
      return null
    } finally {
      saving.value = false
    }
  }

  async function addWatcher(requestId: string, userId: string): Promise<boolean> {
    saving.value = true
    try {
      const res = await getActiveApiClient().addRequestWatcher(requestId, userId)
      watchers.value = res.watchers
      toast.showSuccess(t('workflow.toastWatcherAdded'))
      return true
    } catch (err) {
      handleError(err)
      return false
    } finally {
      saving.value = false
    }
  }

  async function removeWatcher(requestId: string, userId: string): Promise<boolean> {
    saving.value = true
    try {
      await getActiveApiClient().removeRequestWatcher(requestId, userId)
      watchers.value = watchers.value.filter((w) => w.user_id !== userId)
      toast.showSuccess(t('workflow.toastWatcherRemoved'))
      return true
    } catch (err) {
      handleError(err)
      return false
    } finally {
      saving.value = false
    }
  }

  async function postComment(requestId: string, body: string): Promise<boolean> {
    saving.value = true
    try {
      const created = await getActiveApiClient().createRequestComment(requestId, body)
      comments.value = [...comments.value, created]
      commentsTotal.value += 1
      toast.showSuccess(t('workflow.toastCommentAdded'))
      return true
    } catch (err) {
      handleError(err)
      return false
    } finally {
      saving.value = false
    }
  }

  return {
    loading,
    saving,
    error,
    pendingItems,
    pendingTotal,
    listItems,
    listTotal,
    detail,
    watchers,
    comments,
    commentsTotal,
    requestTypes,
    directoryUsers,
    preview,
    fetchPending,
    fetchList,
    fetchDetail,
    fetchPrint,
    loadComposeOptions,
    loadPreview,
    createDraft,
    updateDraft,
    submitDraft,
    resubmit,
    withdraw,
    actOnStep,
    addWatcher,
    removeWatcher,
    postComment,
  }
}
