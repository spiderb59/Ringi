import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import {
  ApiClientError,
  bindDefaultCsrfTokenGetter,
  getActiveApiClient,
  setActiveApiClient,
  type ApiClient,
  type AuthMeResponse,
  type AuthMethod,
  type Locale,
} from '../api/client'
import { runBrowserPasskeyAssertion } from '../composables/useWebAuthn'

export type AuthPhase = 'anonymous' | 'preauth' | 'authenticated'

export interface PreAuthState {
  availableMethods: AuthMethod[]
  emailOtpSent: boolean
  expiresAt: string
  resendAvailableAt: string | null
}

export type PasskeyAssertionRunner = (
  optionsWrapper: Record<string, unknown>,
) => Promise<Record<string, unknown>>

export function configureAuthStoreApiClient(client: ApiClient): void {
  setActiveApiClient(client)
}

export const useAuthStore = defineStore('auth', () => {
  const phase = ref<AuthPhase>('anonymous')
  const initialized = ref(false)
  const user = ref<AuthMeResponse | null>(null)
  const csrfToken = ref<string | null>(null)
  const preAuth = ref<PreAuthState | null>(null)

  let bootstrapPromise: Promise<void> | null = null

  bindDefaultCsrfTokenGetter(() => csrfToken.value)

  const isAuthenticated = computed(() => phase.value === 'authenticated' && user.value !== null)
  const isPreAuth = computed(() => phase.value === 'preauth' && preAuth.value !== null)

  function clearToAnonymous(): void {
    phase.value = 'anonymous'
    user.value = null
    csrfToken.value = null
    preAuth.value = null
  }

  function applyAuthenticatedProfile(profile: AuthMeResponse): void {
    user.value = profile
    csrfToken.value = profile.csrf_token
    preAuth.value = null
    phase.value = 'authenticated'
  }

  async function hydrateAuthenticatedSession(): Promise<AuthMeResponse> {
    const profile = await getActiveApiClient().getMe()
    applyAuthenticatedProfile(profile)
    initialized.value = true
    return profile
  }

  async function bootstrap(): Promise<void> {
    if (initialized.value) {
      return
    }
    if (bootstrapPromise) {
      return bootstrapPromise
    }
    bootstrapPromise = (async () => {
      try {
        const profile = await getActiveApiClient().getMe()
        applyAuthenticatedProfile(profile)
      } catch {
        clearToAnonymous()
      } finally {
        initialized.value = true
        bootstrapPromise = null
      }
    })()
    return bootstrapPromise
  }

  async function startLogin(email: string, password: string): Promise<void> {
    const challenge = await getActiveApiClient().login({ email, password })
    user.value = null
    csrfToken.value = null
    preAuth.value = {
      availableMethods: challenge.available_methods,
      emailOtpSent: challenge.email_otp_sent,
      expiresAt: challenge.expires_at,
      resendAvailableAt: null,
    }
    phase.value = 'preauth'
    initialized.value = true
  }

  async function completeEmailOtp(code: string): Promise<AuthMeResponse> {
    await getActiveApiClient().verifyEmailOTP({ code })
    return hydrateAuthenticatedSession()
  }

  async function resendOtp(): Promise<void> {
    try {
      const res = await getActiveApiClient().resendEmailOTP()
      if (preAuth.value) {
        preAuth.value = {
          ...preAuth.value,
          emailOtpSent: res.email_otp_sent,
          expiresAt: res.expires_at,
          resendAvailableAt: res.resend_available_at,
        }
      }
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 401) {
        clearToAnonymous()
      }
      throw err
    }
  }

  async function completePasskeyLogin(
    assertionRunner: PasskeyAssertionRunner = runBrowserPasskeyAssertion,
  ): Promise<AuthMeResponse> {
    let optionsWrapper: Record<string, unknown>
    try {
      const beginRes = await getActiveApiClient().beginPasskeyLogin()
      optionsWrapper = beginRes.options
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 401) {
        clearToAnonymous()
      }
      throw err
    }

    const credential = await assertionRunner(optionsWrapper)

    await getActiveApiClient().finishPasskeyLogin({ credential })
    return hydrateAuthenticatedSession()
  }

  function cancelPreAuth(): void {
    clearToAnonymous()
  }

  async function refreshProfile(): Promise<AuthMeResponse | null> {
    try {
      return await hydrateAuthenticatedSession()
    } catch (err) {
      if (err instanceof ApiClientError && err.status === 401) {
        clearToAnonymous()
        return null
      }
      throw err
    }
  }

  async function updateLocale(newLocale: Locale): Promise<void> {
    if (phase.value !== 'authenticated' || !user.value) {
      return
    }
    const updated = await getActiveApiClient().updatePreferences({ locale: newLocale })
    if (user.value) {
      user.value = {
        ...user.value,
        locale: updated.locale,
      }
    }
  }

  async function signOut(): Promise<void> {
    try {
      if (phase.value === 'authenticated') {
        await getActiveApiClient().logout()
      }
    } catch (err) {
      if (!(err instanceof ApiClientError && err.status === 401)) {
        throw err
      }
    } finally {
      clearToAnonymous()
    }
  }

  return {
    phase,
    initialized,
    user,
    csrfToken,
    preAuth,
    isAuthenticated,
    isPreAuth,
    bootstrap,
    startLogin,
    completeEmailOtp,
    resendOtp,
    completePasskeyLogin,
    cancelPreAuth,
    refreshProfile,
    updateLocale,
    signOut,
  }
})
