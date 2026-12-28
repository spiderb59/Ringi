import fs from 'node:fs'
import path from 'node:path'
import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { i18n } from '../i18n'
import { LOCALE_STORAGE_KEY, detectBrowserLocale, parseLocale, resolveLocale } from '../i18n/locale'
import { useFormatters } from '../composables/useFormatters'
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

describe('useFormatters.currencyYen', () => {
  it('formats JPY amounts with locale grouping and fallback for nullish values', () => {
    const Probe = defineComponent({
      setup() {
        const fmt = useFormatters()
        return { fmt }
      },
      template: '<div>{{ fmt.currencyYen(1250000) }}|{{ fmt.currencyYen(null) }}</div>',
    })
    i18n.global.locale.value = 'ja'
    const w = mount(Probe, { global: { plugins: [i18n] } })
    expect(w.text()).toBe('¥1,250,000|—')
  })
})
