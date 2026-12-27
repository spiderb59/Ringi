import type { Locale } from '../api/client'

// The ONLY key the frontend writes to localStorage (no tokens, secrets, or CSRF values).
export const LOCALE_STORAGE_KEY = 'ringi.locale'

export function parseLocale(raw: unknown): Locale | null {
  if (raw === 'ja' || raw === 'en') {
    return raw
  }
  return null
}

export function readStoredLocale(): Locale | null {
  try {
    if (typeof window === 'undefined' || !window.localStorage) return null
    return parseLocale(window.localStorage.getItem(LOCALE_STORAGE_KEY))
  } catch {
    return null
  }
}

export function writeStoredLocale(loc: Locale): void {
  try {
    if (typeof window === 'undefined' || !window.localStorage) return
    window.localStorage.setItem(LOCALE_STORAGE_KEY, loc)
  } catch {
    // Ignore storage quota or private-mode errors.
  }
}

export function detectBrowserLocale(languages?: readonly string[]): Locale | null {
  if (!languages) return null
  for (const tag of languages) {
    const lower = tag.toLowerCase()
    if (lower === 'ja' || lower.startsWith('ja-')) return 'ja'
    if (lower === 'en' || lower.startsWith('en-')) return 'en'
  }
  return null
}

export interface LocaleSources {
  userLocale?: string | null
  storedLocale?: string | null
  metaDefaultLocale?: string | null
  browserLanguages?: readonly string[]
}

/**
 * Resolves the active UI locale following strict precedence:
 * signed-in user > localStorage ("ringi.locale") > /meta default_locale > browser ja/en > "ja".
 */
export function resolveLocale(sources: LocaleSources): Locale {
  return (
    parseLocale(sources.userLocale) ??
    parseLocale(sources.storedLocale) ??
    parseLocale(sources.metaDefaultLocale) ??
    detectBrowserLocale(sources.browserLanguages) ??
    'ja'
  )
}
