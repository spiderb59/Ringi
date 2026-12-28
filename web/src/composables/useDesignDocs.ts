import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getActiveApiClient, type DocListItem } from '../api/client'
import { localizeApiError } from '../i18n/errors'
import { useToast } from './useToast'

export type DocsLanguage = 'en' | 'jp'

export function useDesignDocs() {
  const { t, locale } = useI18n()
  const toast = useToast()

  const docLang = ref<DocsLanguage>(locale.value === 'en' ? 'en' : 'jp')
  const docs = ref<DocListItem[]>([])
  const selectedPath = ref('')
  const content = ref('')
  const loading = ref(false)
  const loadError = ref<string | null>(null)

  async function openDoc(path: string): Promise<void> {
    selectedPath.value = path
    loadError.value = null
    try {
      const res = await getActiveApiClient().getAdminDocContent(docLang.value, path)
      content.value = res.content
    } catch (err) {
      const msg = localizeApiError(err, t).banner
      loadError.value = msg
      toast.showError(msg)
    }
  }

  async function loadList(): Promise<void> {
    loading.value = true
    loadError.value = null
    try {
      const res = await getActiveApiClient().listAdminDocs(docLang.value)
      docs.value = res.docs
      const first = res.docs[0]
      if (first) {
        await openDoc(first.path)
      } else {
        selectedPath.value = ''
        content.value = ''
      }
    } catch (err) {
      const msg = localizeApiError(err, t).banner
      loadError.value = msg
      toast.showError(msg)
    } finally {
      loading.value = false
    }
  }

  function switchLang(next: DocsLanguage): void {
    docLang.value = next
    void loadList()
  }

  return {
    docLang,
    docs,
    selectedPath,
    content,
    loading,
    loadError,
    loadList,
    openDoc,
    switchLang,
  }
}
