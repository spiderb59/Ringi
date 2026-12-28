import { useI18n } from 'vue-i18n'

export function useFormatters() {
  const { locale } = useI18n()

  function bcp47Locale(): 'ja-JP' | 'en-US' {
    return locale.value === 'en' ? 'en-US' : 'ja-JP'
  }

  function dateTime(iso: string | null | undefined, emptyFallback = ''): string {
    if (!iso) {
      return emptyFallback
    }
    const parsed = new Date(iso)
    if (Number.isNaN(parsed.getTime())) {
      return iso
    }
    return parsed.toLocaleString(bcp47Locale())
  }

  function currencyYen(amount: number | null | undefined, emptyFallback = '—'): string {
    if (amount == null) {
      return emptyFallback
    }
    return `¥${amount.toLocaleString(bcp47Locale())}`
  }

  return {
    dateTime,
    currencyYen,
  }
}
