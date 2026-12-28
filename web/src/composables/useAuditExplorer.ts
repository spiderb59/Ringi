import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getActiveApiClient, type AuditEventItem } from '../api/client'
import { DEFAULT_PAGE_SIZE } from '../constants/limits'
import { localizeApiError } from '../i18n/errors'
import { useToast } from './useToast'

export function useAuditExplorer() {
  const { t } = useI18n()
  const toast = useToast()

  const loading = ref(false)
  const loadError = ref<string | null>(null)
  const events = ref<AuditEventItem[]>([])
  const total = ref(0)
  const limit = ref(DEFAULT_PAGE_SIZE)
  const offset = ref(0)
  const eventTypeFilter = ref('')

  const hasFilter = computed(() => Boolean(eventTypeFilter.value.trim()))

  async function reload(): Promise<void> {
    loading.value = true
    loadError.value = null
    try {
      const res = await getActiveApiClient().listAuditEvents({
        event_type: eventTypeFilter.value.trim() || undefined,
        limit: limit.value,
        offset: offset.value,
      })
      events.value = res.events
      total.value = res.total
    } catch (err) {
      const msg = localizeApiError(err, t).banner
      loadError.value = msg
      toast.showError(msg)
    } finally {
      loading.value = false
    }
  }

  function applyFilter(): void {
    offset.value = 0
    void reload()
  }

  function clearFilter(): void {
    eventTypeFilter.value = ''
    offset.value = 0
    void reload()
  }

  function setPage(page: number): void {
    offset.value = Math.max(0, (page - 1) * limit.value)
    void reload()
  }

  function setLimit(nextLimit: number): void {
    limit.value = nextLimit
    offset.value = 0
    void reload()
  }

  function buildExportUrl(): string {
    const trimmed = eventTypeFilter.value.trim()
    const qs = trimmed ? `?event_type=${encodeURIComponent(trimmed)}` : ''
    return `/api/v1/admin/audit-events/export.csv${qs}`
  }

  return {
    loading,
    loadError,
    events,
    total,
    limit,
    offset,
    eventTypeFilter,
    hasFilter,
    reload,
    applyFilter,
    clearFilter,
    setPage,
    setLimit,
    buildExportUrl,
  }
}
