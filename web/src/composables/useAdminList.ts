import { ref } from 'vue'
import { ApiClientError } from '../api/client'
import { localizeApiError } from '../i18n/errors'

export interface AdminListErrorHelper {
  errorMessage: (err: unknown, fallbackKey: string) => string
}

/**
 * Creates a shared error-localization helper for admin composables so raw server
 * messages are never rendered directly in banners or toasts.
 */
export function useAdminErrorMessage(
  t: (key: string, params?: Record<string, string | number>) => string,
): AdminListErrorHelper {
  return {
    errorMessage(err: unknown, fallbackKey: string): string {
      if (err instanceof ApiClientError) {
        return localizeApiError(err, t).banner
      }
      return t(fallbackKey)
    },
  }
}

export interface UseAdminListStateOptions<TSort extends string> {
  defaultSort: TSort
  defaultLimit?: number
  isValidSort: (value: unknown) => value is TSort
}

/**
 * Shared pagination, sort, search, loading, and error state for admin list views.
 */
export function useAdminListState<TSort extends string>(options: UseAdminListStateOptions<TSort>) {
  const total = ref(0)
  const limit = ref(options.defaultLimit ?? 20)
  const offset = ref(0)
  const sort = ref<TSort>(options.defaultSort)
  const search = ref('')
  const loading = ref(true)
  const loadError = ref<string | null>(null)

  function applyQuery(query?: {
    search?: string
    sort?: unknown
    limit?: number
    offset?: number
  }): void {
    if (!query) return
    if (query.search !== undefined) search.value = query.search
    if (query.sort !== undefined && options.isValidSort(query.sort)) {
      sort.value = query.sort
    }
    if (query.limit !== undefined && query.limit > 0) limit.value = query.limit
    if (query.offset !== undefined && query.offset >= 0) offset.value = query.offset
  }

  return {
    total,
    limit,
    offset,
    sort,
    search,
    loading,
    loadError,
    applyQuery,
  }
}
