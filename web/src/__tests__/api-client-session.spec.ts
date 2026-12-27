import { describe, expect, it, vi } from 'vitest'
import { ApiClientError, ApiTimeoutError, createApiClient } from '../api/client'
import { localizeApiError } from '../i18n/errors'

describe('API client session handling (B4)', () => {
  it('invokes onUnauthorized on 401 for protected endpoints', async () => {
    const onUnauthorized = vi.fn()
    const fetchImpl = vi.fn(
      async () =>
        new Response(JSON.stringify({ error: { code: 'unauthenticated', message: 'expired' } }), {
          status: 401,
          headers: { 'Content-Type': 'application/json' },
        }),
    )
    const client = createApiClient({
      fetchImpl: fetchImpl as typeof fetch,
      onUnauthorized,
    })

    await expect(client.listAdminUsers()).rejects.toBeInstanceOf(ApiClientError)
    expect(onUnauthorized).toHaveBeenCalledWith('/api/v1/admin/users')

    await expect(client.listMyPasskeys()).rejects.toBeInstanceOf(ApiClientError)
    expect(onUnauthorized).toHaveBeenCalledWith('/api/v1/auth/me/passkeys')

    await expect(client.resendEmailOTP()).rejects.toBeInstanceOf(ApiClientError)
    expect(onUnauthorized).toHaveBeenCalledWith('/api/v1/auth/2fa/email/resend')

    await expect(client.beginPasskeyLogin()).rejects.toBeInstanceOf(ApiClientError)
    expect(onUnauthorized).toHaveBeenCalledWith('/api/v1/auth/2fa/passkey/begin')
  })

  it('opts out credential, bootstrap, and logout endpoints from onUnauthorized', async () => {
    const onUnauthorized = vi.fn()
    const fetchImpl = vi.fn(
      async () =>
        new Response(JSON.stringify({ error: { code: 'unauthenticated', message: 'bad creds' } }), {
          status: 401,
          headers: { 'Content-Type': 'application/json' },
        }),
    )
    const client = createApiClient({
      fetchImpl: fetchImpl as typeof fetch,
      onUnauthorized,
    })

    await expect(client.login({ email: 'a@b.c', password: 'pw' })).rejects.toBeInstanceOf(
      ApiClientError,
    )
    await expect(client.verifyEmailOTP({ code: '123456' })).rejects.toBeInstanceOf(ApiClientError)
    await expect(client.finishPasskeyLogin({ credential: {} })).rejects.toBeInstanceOf(
      ApiClientError,
    )
    await expect(client.getMe()).rejects.toBeInstanceOf(ApiClientError)
    await expect(client.logout()).rejects.toBeInstanceOf(ApiClientError)
    await expect(client.getMeta()).rejects.toBeInstanceOf(ApiClientError)

    expect(onUnauthorized).not.toHaveBeenCalled()
  })

  it('aborts hung requests and throws ApiTimeoutError mapped to errors.timeout', async () => {
    const fetchImpl = vi.fn(
      (_input: RequestInfo | URL, init?: RequestInit) =>
        new Promise<Response>((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () => {
            const err = new Error('aborted')
            err.name = 'AbortError'
            reject(err)
          })
        }),
    )
    const client = createApiClient({
      fetchImpl: fetchImpl as typeof fetch,
      timeoutMs: 15,
    })

    let caught: unknown
    try {
      await client.listMyPasskeys()
    } catch (err) {
      caught = err
    }

    expect(caught).toBeInstanceOf(ApiTimeoutError)
    expect((caught as Error).name).toBe('TimeoutError')
    const localized = localizeApiError(caught, (k) => k)
    expect(localized.banner).toBe('errors.timeout')
  })

  it('guards res.json() on ok responses and throws typed ApiClientError', async () => {
    const fetchImpl = vi.fn(
      async () =>
        new Response('not-json{{{', {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
    )
    const client = createApiClient({ fetchImpl: fetchImpl as typeof fetch })

    await expect(client.listMyPasskeys()).rejects.toMatchObject({
      name: 'ApiClientError',
      status: 200,
      code: 'invalid_json',
    })
  })
})
