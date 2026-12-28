import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getActiveApiClient,
  type ApiClient,
  type DelegationItem,
  type UserDirectoryItem,
} from '../api/client'
import { localizeApiError } from '../i18n/errors'
import { useToast } from './useToast'

export type CreateDelegationInput = Parameters<ApiClient['createDelegation']>[0]

const DELEGATIONS_PAGE_LIMIT = 50
const DIRECTORY_FETCH_LIMIT = 100

export function useDelegations() {
  const { t } = useI18n()
  const toast = useToast()

  const loading = ref(false)
  const saving = ref(false)
  const loadError = ref<string | null>(null)
  const delegations = ref<DelegationItem[]>([])
  const users = ref<UserDirectoryItem[]>([])

  async function reload(): Promise<void> {
    loading.value = true
    loadError.value = null
    try {
      const api = getActiveApiClient()
      const [delRes, dirRes] = await Promise.all([
        api.listDelegations({ limit: DELEGATIONS_PAGE_LIMIT, offset: 0 }),
        api.listUserDirectory({ limit: DIRECTORY_FETCH_LIMIT, offset: 0 }),
      ])
      delegations.value = delRes.delegations
      users.value = dirRes.users
    } catch (err) {
      const msg = localizeApiError(err, t).banner
      loadError.value = msg
      toast.showError(msg)
    } finally {
      loading.value = false
    }
  }

  async function createDelegation(payload: CreateDelegationInput): Promise<boolean> {
    saving.value = true
    try {
      await getActiveApiClient().createDelegation(payload)
      toast.showSuccess(t('delegations.toastCreated'))
      await reload()
      return true
    } catch (err) {
      toast.showError(localizeApiError(err, t).banner)
      return false
    } finally {
      saving.value = false
    }
  }

  async function revokeDelegation(id: string): Promise<boolean> {
    saving.value = true
    try {
      await getActiveApiClient().revokeDelegation(id)
      toast.showSuccess(t('delegations.toastRevoked'))
      await reload()
      return true
    } catch (err) {
      toast.showError(localizeApiError(err, t).banner)
      return false
    } finally {
      saving.value = false
    }
  }

  return {
    loading,
    saving,
    loadError,
    delegations,
    users,
    reload,
    createDelegation,
    revokeDelegation,
  }
}
