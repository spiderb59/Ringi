import { useI18n } from 'vue-i18n'

export function useFormatters() {
  const { locale } = useI18n()

  function dateTime(iso: string | null | undefined, emptyFallback = ''): string {
    if (!iso) {
      return emptyFallback
    }
    const parsed = new Date(iso)
    if (Number.isNaN(parsed.getTime())) {
      return iso
    }
    return parsed.toLocaleString(locale.value === 'ja' ? 'ja-JP' : 'en-US')
  }

  return { dateTime }
}
