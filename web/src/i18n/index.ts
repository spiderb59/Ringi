import { createI18n } from 'vue-i18n'
import ja from './ja.json'
import en from './en.json'
import { readStoredLocale, resolveLocale } from './locale'

const initialLocale = resolveLocale({
  storedLocale: readStoredLocale(),
  browserLanguages: typeof navigator !== 'undefined' ? navigator.languages : undefined,
})

export const i18n = createI18n({
  legacy: false,
  locale: initialLocale,
  fallbackLocale: 'en',
  messages: {
    ja,
    en,
  },
})
