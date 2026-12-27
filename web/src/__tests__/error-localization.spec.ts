import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import en from '../i18n/en.json'
import ja from '../i18n/ja.json'
import { ApiClientError, type ErrorReason } from '../api/client'
import { ERROR_REASON_KEYS, localizeApiError } from '../i18n/errors'

function makeT(locale: 'en' | 'ja') {
  const i18n = createI18n({
    legacy: false,
    locale,
    messages: { en, ja },
  })
  return (key: string, params?: Record<string, string | number>) =>
    params ? i18n.global.t(key, params) : i18n.global.t(key)
}

describe('localizeApiError', () => {
  const allReasons = Object.keys(ERROR_REASON_KEYS) as ErrorReason[]

  it('translates every ErrorReason in both en and ja', () => {
    for (const locale of ['en', 'ja'] as const) {
      const t = makeT(locale)
      for (const reason of allReasons) {
        const err = new ApiClientError(422, 'err', 'raw english server text', [], null, reason)
        const result = localizeApiError(err, t)
        expect(result.banner).not.toBe('')
        expect(result.banner).not.toBe(ERROR_REASON_KEYS[reason])
        expect(result.banner).not.toContain('raw english server text')
      }
    }
  })

  it('interpolates {field}, {min}, and {max} for 422 validation details', () => {
    const tJa = makeT('ja')
    const err = new ApiClientError(
      422,
      'validation_error',
      'invalid password: must be at most 256 characters',
      [
        {
          field: 'password',
          reason: 'too_long',
          params: { max: 256 },
          message: 'must be at most 256 characters',
        },
      ],
      null,
      'too_long',
    )
    const localized = localizeApiError(err, tJa)
    expect(localized.fields.password).toBe('パスワード は 256 文字以内で入力してください。')
    expect(localized.banner).toBe(localized.fields.password)
    expect(localized.banner).not.toContain('invalid password')
  })

  it('falls back to status copy for unknown reasons and never leaks server message', () => {
    const tEn = makeT('en')
    const err = new ApiClientError(
      409,
      'conflict',
      'secret internal postgres detail',
      [],
      null,
      'future_unknown_reason' as ErrorReason,
    )
    const localized = localizeApiError(err, tEn)
    expect(localized.banner).toBe(en.errors.status['409'])
    expect(localized.banner).not.toContain('secret internal postgres detail')
  })

  it('maps network and timeout errors to localized copy', () => {
    const tJa = makeT('ja')
    expect(localizeApiError(new TypeError('Failed to fetch'), tJa).banner).toBe(ja.errors.network)
    const abort = new DOMException('Aborted', 'AbortError')
    expect(localizeApiError(abort, tJa).banner).toBe(ja.errors.timeout)
    expect(localizeApiError(new Error('opaque'), tJa).banner).toBe(ja.errors.unknown)
  })
})
