import { describe, expect, it } from 'vitest'
import { fetchSystemMeta, formatDocumentTitle, isQAEnvironment } from '../api/client'
import ja from '../i18n/ja.json'
import en from '../i18n/en.json'

function flattenKeys(obj: Record<string, unknown>, prefix = ''): string[] {
  return Object.entries(obj).flatMap(([k, v]) => {
    const next = prefix ? `${prefix}.${k}` : k
    if (v && typeof v === 'object' && !Array.isArray(v)) {
      return flattenKeys(v as Record<string, unknown>, next)
    }
    return [next]
  })
}

describe('i18n parity', () => {
  it('has identical nested key sets in ja and en', () => {
    expect(flattenKeys(ja).sort()).toEqual(flattenKeys(en).sort())
  })
})

describe('fetchSystemMeta & QA environment banner truth', () => {
  it('detects QA environment and appends (QA) title suffix ONLY when backend reports qa', async () => {
    const qaFetch = (async () =>
      new Response(
        JSON.stringify({
          product_name: 'Ringi',
          version: '0.1.0',
          default_locale: 'ja',
          environment: 'qa',
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )) as unknown as typeof fetch

    const meta = await fetchSystemMeta(qaFetch)
    expect(isQAEnvironment(meta)).toBe(true)
    expect(formatDocumentTitle('Ringi — 稟議システム', meta)).toBe('Ringi — 稟議システム (QA)')
  })

  it('hides QA banner and omits (QA) suffix in development and production', () => {
    expect(
      isQAEnvironment({
        product_name: 'Ringi',
        version: '0.1.0',
        default_locale: 'ja',
        environment: 'development',
      }),
    ).toBe(false)
    expect(
      formatDocumentTitle('Ringi — 稟議システム', {
        product_name: 'Ringi',
        version: '0.1.0',
        default_locale: 'ja',
        environment: 'production',
      }),
    ).toBe(false ? 'never' : 'Ringi — 稟議システム')
    expect(isQAEnvironment(null)).toBe(false)
  })

  it('throws on non-2xx HTTP status', async () => {
    const failingFetch = (async () =>
      new Response('{"error":{"code":"unready"}}', { status: 503 })) as unknown as typeof fetch

    await expect(fetchSystemMeta(failingFetch)).rejects.toThrow('status 503')
  })
})
