import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

/**
 * Selects the localized string from a `{ [prefix]_ja, [prefix]_en }` pair,
 * returning English only when the active locale is `en` and the English value is non-empty.
 */
export function pickLocalized<T extends string>(
  localeValue: string,
  obj: Partial<Record<`${T}_ja` | `${T}_en`, string | null | undefined>>,
  prefix: T,
): string {
  const jaVal = obj[`${prefix}_ja`] ?? ''
  const enVal = obj[`${prefix}_en`] ?? ''
  if (localeValue === 'en' && enVal.trim() !== '') {
    return enVal
  }
  return jaVal
}

export function useLocalized() {
  const { locale } = useI18n()
  const currentLocale = computed<'ja' | 'en'>(() => (locale.value === 'en' ? 'en' : 'ja'))

  return {
    currentLocale,
    pick<T extends string>(
      obj: Partial<Record<`${T}_ja` | `${T}_en`, string | null | undefined>>,
      prefix: T,
    ): string {
      return pickLocalized(locale.value, obj, prefix)
    },
  }
}
