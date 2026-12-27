import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import { ApiClientError, createApiClient } from '../api/client'
import { i18n } from '../i18n'
import { createAppRouter } from '../router'
import { configureAuthStoreApiClient, useAuthStore } from '../stores/auth'
import AccountSecurityView from '../views/AccountSecurityView.vue'
import LoginView from '../views/LoginView.vue'
import TwoFactorView from '../views/TwoFactorView.vue'

function rateLimitResponse(seconds: number): Response {
  return new Response(
    JSON.stringify({ error: { code: 'rate_limited', message: 'too many requests' } }),
    {
      status: 429,
      headers: {
        'Content-Type': 'application/json',
        'Retry-After': String(seconds),
      },
    },
  )
}

describe('Retry-After cooldown handling', () => {
  afterEach(() => {
    vi.useRealTimers()
  })

  it('exposes retryAfterSeconds on ApiClientError', async () => {
    const client = createApiClient({
      fetchImpl: vi.fn<typeof fetch>(async () => rateLimitResponse(12)),
    })
    await expect(client.login({ email: 'a@b.local', password: 'pw' })).rejects.toMatchObject({
      name: 'ApiClientError',
      status: 429,
      retryAfterSeconds: 12,
    } satisfies Partial<ApiClientError>)
  })

  it('shows remaining seconds and re-enables LoginView submit after countdown', async () => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
    i18n.global.locale.value = 'en'
    configureAuthStoreApiClient(
      createApiClient({
        fetchImpl: vi.fn<typeof fetch>(async () => rateLimitResponse(2)),
      }),
    )
    const router = createAppRouter(createMemoryHistory())
    await router.push('/login')
    await router.isReady()

    const wrapper = mount(LoginView, { global: { plugins: [i18n, router] } })
    await wrapper.get('#login-email').setValue('user@ringi.local')
    await wrapper.get('#login-password').setValue('SomePassword123!')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.get('[data-testid="login-error"]').text()).toContain('2 seconds')
    expect(
      (wrapper.get('[data-testid="login-submit"]').element as HTMLButtonElement).disabled,
    ).toBe(true)

    vi.advanceTimersByTime(1000)
    await flushPromises()
    expect(wrapper.get('[data-testid="login-error"]').text()).toContain('1 seconds')
    expect(
      (wrapper.get('[data-testid="login-submit"]').element as HTMLButtonElement).disabled,
    ).toBe(true)

    vi.advanceTimersByTime(1000)
    await flushPromises()
    expect(
      (wrapper.get('[data-testid="login-submit"]').element as HTMLButtonElement).disabled,
    ).toBe(false)
    wrapper.unmount()
  })

  it('shows remaining seconds and disables verify and resend buttons on TwoFactorView', async () => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
    i18n.global.locale.value = 'en'
    configureAuthStoreApiClient(
      createApiClient({
        fetchImpl: vi.fn<typeof fetch>(async () => rateLimitResponse(3)),
      }),
    )
    const auth = useAuthStore()
    auth.initialized = true
    auth.phase = 'preauth'
    auth.preAuth = {
      availableMethods: ['email_otp'],
      emailOtpSent: true,
      expiresAt: new Date(Date.now() + 300_000).toISOString(),
      resendAvailableAt: null,
    }
    const router = createAppRouter(createMemoryHistory())
    await router.push('/login/2fa')
    await router.isReady()

    const wrapper = mount(TwoFactorView, { global: { plugins: [i18n, router] } })
    await wrapper.get('[data-testid="resend-otp-button"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-testid="two-factor-error"]').text()).toContain('3 seconds')
    expect(
      (wrapper.get('[data-testid="verify-otp-submit"]').element as HTMLButtonElement).disabled,
    ).toBe(true)
    expect(
      (wrapper.get('[data-testid="resend-otp-button"]').element as HTMLButtonElement).disabled,
    ).toBe(true)

    vi.advanceTimersByTime(3000)
    await flushPromises()
    expect(
      (wrapper.get('[data-testid="verify-otp-submit"]').element as HTMLButtonElement).disabled,
    ).toBe(false)
    expect(
      (wrapper.get('[data-testid="resend-otp-button"]').element as HTMLButtonElement).disabled,
    ).toBe(false)
    wrapper.unmount()
  })

  it('shows remaining seconds and disables password submit on AccountSecurityView', async () => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
    i18n.global.locale.value = 'en'
    configureAuthStoreApiClient(
      createApiClient({
        fetchImpl: vi.fn<typeof fetch>(async (input) => {
          const url = String(input)
          if (url.includes('/passkeys')) {
            return new Response(JSON.stringify({ passkeys: [] }), {
              status: 200,
              headers: { 'Content-Type': 'application/json' },
            })
          }
          return rateLimitResponse(4)
        }),
      }),
    )
    const router = createAppRouter(createMemoryHistory())
    const wrapper = mount(AccountSecurityView, { global: { plugins: [i18n, router] } })
    await flushPromises()

    await wrapper.get('#current-password').setValue('OldPassword123!')
    await wrapper.get('#new-password').setValue('NewPassword123!')
    await wrapper.get('#confirm-password').setValue('NewPassword123!')
    await wrapper.get('form.stack-form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.get('[data-testid="password-error"]').text()).toContain('4 seconds')
    expect(
      (wrapper.get('[data-testid="update-password-button"]').element as HTMLButtonElement).disabled,
    ).toBe(true)

    vi.advanceTimersByTime(4000)
    await flushPromises()
    expect(
      (wrapper.get('[data-testid="update-password-button"]').element as HTMLButtonElement).disabled,
    ).toBe(false)
    wrapper.unmount()
  })
})
