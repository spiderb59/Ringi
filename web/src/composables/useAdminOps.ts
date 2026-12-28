import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getActiveApiClient, type OpsSummaryResponse } from '../api/client'
import { localizeApiError } from '../i18n/errors'
import { useToast } from './useToast'

export function useAdminOps() {
  const { t } = useI18n()
  const toast = useToast()

  const loading = ref(false)
  const sweeping = ref(false)
  const loadError = ref<string | null>(null)
  const summary = ref<OpsSummaryResponse | null>(null)

  async function load(): Promise<void> {
    loading.value = true
    loadError.value = null
    try {
      summary.value = await getActiveApiClient().getOpsSummary()
    } catch (err) {
      const msg = localizeApiError(err, t).banner
      loadError.value = msg
      toast.showError(msg)
    } finally {
      loading.value = false
    }
  }

  async function runSweep(): Promise<void> {
    sweeping.value = true
    try {
      const res = await getActiveApiClient().triggerReminderSweep()
      toast.showSuccess(t('ops.sweepDone', { count: res.dispatched }))
      await load()
    } catch (err) {
      toast.showError(localizeApiError(err, t).banner)
    } finally {
      sweeping.value = false
    }
  }

  return {
    loading,
    sweeping,
    loadError,
    summary,
    load,
    runSweep,
  }
}
