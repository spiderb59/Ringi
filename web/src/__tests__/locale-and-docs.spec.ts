import fs from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import { LOCALE_STORAGE_KEY, detectBrowserLocale, parseLocale, resolveLocale } from '../i18n/locale'
import { pickLocalized } from '../composables/useLocalized'
import {
  DEFAULT_PAGE_SIZE,
  PAGE_SIZE_OPTIONS,
  PASSKEY_LABEL_MAX_LENGTH,
  TIER_LABEL_MAX_LENGTH,
} from '../constants/limits'

describe('locale resolution order (P8)', () => {
  it('follows signed-in user > localStorage > meta default > browser > ja', () => {
    expect(
      resolveLocale({
        userLocale: 'en',
        storedLocale: 'ja',
        metaDefaultLocale: 'ja',
        browserLanguages: ['ja-JP'],
      }),
    ).toBe('en')

    expect(
      resolveLocale({
        userLocale: null,
        storedLocale: 'en',
        metaDefaultLocale: 'ja',
        browserLanguages: ['ja-JP'],
      }),
    ).toBe('en')

    expect(
      resolveLocale({
        userLocale: null,
        storedLocale: null,
        metaDefaultLocale: 'en',
        browserLanguages: ['ja-JP'],
      }),
    ).toBe('en')

    expect(
      resolveLocale({
        userLocale: null,
        storedLocale: null,
        metaDefaultLocale: null,
        browserLanguages: ['en-US', 'ja-JP'],
      }),
    ).toBe('en')

    expect(
      resolveLocale({
        userLocale: null,
        storedLocale: null,
        metaDefaultLocale: null,
        browserLanguages: ['fr-FR'],
      }),
    ).toBe('ja')
  })

  it('uses ringi.locale as the sole storage key and parses strictly', () => {
    expect(LOCALE_STORAGE_KEY).toBe('ringi.locale')
    expect(parseLocale('ja')).toBe('ja')
    expect(parseLocale('en')).toBe('en')
    expect(parseLocale('fr')).toBeNull()
    expect(detectBrowserLocale(['fr', 'en-GB'])).toBe('en')
    expect(detectBrowserLocale(['ja-JP'])).toBe('ja')
  })
})

describe('pickLocalized', () => {
  it('returns English only when locale is en and value is non-empty', () => {
    expect(pickLocalized('ja', { name_ja: '総務部', name_en: 'General Affairs' }, 'name')).toBe(
      '総務部',
    )
    expect(pickLocalized('en', { name_ja: '総務部', name_en: 'General Affairs' }, 'name')).toBe(
      'General Affairs',
    )
    expect(pickLocalized('en', { name_ja: '総務部', name_en: '   ' }, 'name')).toBe('総務部')
    expect(pickLocalized('en', { name_ja: '総務部', name_en: '' }, 'name')).toBe('総務部')
  })
})

describe('shared limits drift against api/openapi.yaml', () => {
  it('matches OpenAPI maxLength and list pagination limits', () => {
    const openapiPath = path.resolve(__dirname, '..', '..', '..', 'api', 'openapi.yaml')
    const yaml = fs.readFileSync(openapiPath, 'utf-8')

    // TierLabelEntry ja/en maxLength: 40
    const tierBlock = yaml.slice(
      yaml.indexOf('TierLabelEntry:'),
      yaml.indexOf('TierLabelEntry:') + 300,
    )
    expect(tierBlock).toContain(`maxLength: ${TIER_LABEL_MAX_LENGTH}`)

    // Passkey label maxLength: 100
    expect(yaml).toContain(`maxLength: ${PASSKEY_LABEL_MAX_LENGTH}`)

    // Default page size stays inside allowed options
    expect(PAGE_SIZE_OPTIONS).toContain(DEFAULT_PAGE_SIZE)
  })
})
