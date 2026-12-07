import { describe, expect, it } from 'vitest'
import { fetchSystemMeta } from '../api/client'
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

describe('fetchSystemMeta', () => {
  it('parses OpenAPI-typed MetaResponse on HTTP 200', async () => {
    const fakeFetch = (async () =>
      new Response(
        JSON.stringify({ product_name: 'Ringi', version: '0.1.0', default_locale: 'ja' }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )) as unknown as typeof fetch

    const meta = await fetchSystemMeta(fakeFetch)
    expect(meta).toEqual({ product_name: 'Ringi', version: '0.1.0', default_locale: 'ja' })
  })

  it('throws on non-2xx HTTP status', async () => {
    const failingFetch = (async () =>
      new Response('{"error":{"code":"unready"}}', { status: 503 })) as unknown as typeof fetch

    await expect(fetchSystemMeta(failingFetch)).rejects.toThrow('status 503')
  })
})
