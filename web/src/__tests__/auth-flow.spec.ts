import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'
import App from '../App.vue'
import {
  ApiClientError,
  CSRF_HEADER_NAME,
  createApiClient,
  type ApiClient,
  type AuthMeResponse,
  type PasskeyItem,
} from '../api/client'
import {
  arrayBufferToBase64Url,
  base64UrlToArrayBuffer,
  parseCreationOptions,
  parseRequestOptions,
  runBrowserPasskeyAssertion,
  runBrowserPasskeyRegistration,
} from '../composables/useWebAuthn'
import { i18n } from '../i18n'
import { createAppRouter } from '../router'
import { configureAuthStoreApiClient, useAuthStore } from '../stores/auth'
import AccountSecurityView from '../views/AccountSecurityView.vue'
import LoginView from '../views/LoginView.vue'
import TwoFactorView from '../views/TwoFactorView.vue'

function sampleMe(overrides: Partial<AuthMeResponse> = {}): AuthMeResponse {
  return {
    id: '00000000-0000-4000-8000-000000000011',
    email: 'hanako@example.com',
    display_name_ja: '佐藤 花子',
    display_name_en: 'Hanako Sato',
    department_id: '00000000-0000-4000-8000-000000000021',
    department_code: 'ENG',
    department_name_ja: '技術部',
    department_name_en: 'Engineering',
    department_tier: 'employee',
    is_finance_approver: false,
    locale: 'ja',
    roles: ['applicant'],
    permissions: ['requests:create', 'requests:read_own'],
    auth_method: 'email_otp',
    passkey_count: 0,
    csrf_token: 'csrf-memory-token-123',
    ...overrides,
  }
}

function samplePasskey(overrides: Partial<PasskeyItem> = {}): PasskeyItem {
  return {
    id: '00000000-0000-4000-8000-000000000051',
    label: 'Work MacBook Touch ID',
    transports: ['internal'],
    backup_eligible: true,
    backup_state: true,
    last_used_at: null,
    created_at: '2026-12-22T04:00:00Z',
    ...overrides,
  }
}

function createStubApiClient(overrides: Partial<ApiClient> = {}): ApiClient {
  return {
    getMeta: vi.fn(async () => ({
      product_name: 'Ringi',
      version: '0.2.0',
      default_locale: 'ja',
      environment: 'qa' as const,
    })),
    login: vi.fn(async () => ({
      status: '2fa_pending' as const,
      available_methods: ['email_otp', 'passkey'] as ('email_otp' | 'passkey')[],
      email_otp_sent: true,
      expires_at: '2026-12-22T05:05:00Z',
    })),
    verifyEmailOTP: vi.fn(async () => ({
      authenticated: true as const,
      auth_method: 'email_otp' as const,
    })),
    resendEmailOTP: vi.fn(async () => ({
      email_otp_sent: true,
      expires_at: '2026-12-22T05:10:00Z',
      resend_available_at: '2026-12-22T05:06:00Z',
    })),
    beginPasskeyLogin: vi.fn(async () => ({
      options: {
        publicKey: {
          challenge: arrayBufferToBase64Url(new Uint8Array([1, 2, 3, 4]).buffer),
          rpId: 'localhost',
          allowCredentials: [
            {
              type: 'public-key',
              id: arrayBufferToBase64Url(new Uint8Array([9, 8, 7, 6]).buffer),
              transports: ['internal'],
            },
          ],
        },
      },
    })),
    finishPasskeyLogin: vi.fn(async () => ({
      authenticated: true as const,
      auth_method: 'passkey' as const,
    })),
    getMe: vi.fn(async () => {
      throw new ApiClientError(401, 'unauthenticated', 'authentication required')
    }),
    logout: vi.fn(async () => undefined),
    updatePreferences: vi.fn(async ({ locale }) => ({
      locale,
      updated_at: '2026-12-22T05:00:00Z',
    })),
    updatePassword: vi.fn(async () => undefined),
    listMyPasskeys: vi.fn(async () => ({ passkeys: [] })),
    beginPasskeyRegistration: vi.fn(async () => ({
      options: {
        publicKey: {
          challenge: arrayBufferToBase64Url(new Uint8Array([11, 22, 33, 44]).buffer),
          rp: { name: 'Ringi', id: 'localhost' },
          user: {
            id: arrayBufferToBase64Url(new Uint8Array([55, 66, 77, 88]).buffer),
            name: 'hanako@example.com',
            displayName: 'Hanako Sato',
          },
          pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
        },
      },
    })),
    finishPasskeyRegistration: vi.fn(async ({ label }) => samplePasskey({ label })),
    updateMyPasskeyLabel: vi.fn(async (id, { label }) => samplePasskey({ id, label })),
    deleteMyPasskey: vi.fn(async () => undefined),
    listAdminDepartments: vi.fn(async () => ({ departments: [], total: 0, limit: 20, offset: 0 })),
    createDepartment: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    updateDepartment: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    deleteDepartment: vi.fn(async () => undefined),
    getTierLabels: vi.fn(async () => ({
      version: 1,
      employee: {
        label: { ja: '一般社員', en: 'Employee' },
        default: { ja: '一般社員', en: 'Employee' },
        overridden: false,
      },
      manager: {
        label: { ja: '課長', en: 'Manager' },
        default: { ja: '課長', en: 'Manager' },
        overridden: false,
      },
      department_head: {
        label: { ja: '部長', en: 'Department Head' },
        default: { ja: '部長', en: 'Department Head' },
        overridden: false,
      },
    })),
    updateTierLabels: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    listUserDirectory: vi.fn(async () => ({ users: [], total: 0, limit: 20, offset: 0 })),
    listAdminUsers: vi.fn(async () => ({ users: [], total: 0, limit: 20, offset: 0 })),
    createAdminUser: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    updateAdminUser: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    deactivateAdminUser: vi.fn(async () => undefined),
    replaceUserRoles: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    revokeUserSessions: vi.fn(async () => ({ revoked_count: 0 })),
    resetUserPasskeys: vi.fn(async () => ({ revoked_count: 0 })),
    listPermissions: vi.fn(async () => ({ permissions: [] })),
    listRoles: vi.fn(async () => ({ roles: [], total: 0, limit: 20, offset: 0 })),
    createRole: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    updateRole: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    deleteRole: vi.fn(async () => undefined),
    listAdminRequestTypes: vi.fn(async () => ({
      request_types: [],
      total: 0,
      limit: 20,
      offset: 0,
    })),
    getAdminRequestType: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    createRequestType: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    updateRequestType: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    deleteRequestType: vi.fn(async () => undefined),
    getRequestTypeSteps: vi.fn(async () => ({ steps: [] })),
    replaceRequestTypeSteps: vi.fn(async () => ({ steps: [] })),
    listRequestTypes: vi.fn(async () => ({ request_types: [], total: 0, limit: 20, offset: 0 })),
    previewRequestTypeChain: vi.fn(async (typeId) => ({ request_type_id: typeId, steps: [] })),
    listPendingDashboard: vi.fn(async () => ({ requests: [], total: 0, limit: 20, offset: 0 })),
    listMyRequests: vi.fn(async () => ({ requests: [], total: 0, limit: 20, offset: 0 })),
    listWatchedRequests: vi.fn(async () => ({ requests: [], total: 0, limit: 20, offset: 0 })),
    listDepartmentRequests: vi.fn(async () => ({ requests: [], total: 0, limit: 20, offset: 0 })),
    getRequestDetail: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    getRequestPrint: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    createRequestDraft: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    updateRequestDraft: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    deleteRequestDraft: vi.fn(async () => undefined),
    submitRequest: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    resubmitRequest: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    withdrawRequest: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    approveRequestStep: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    returnRequestStep: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    rejectRequestStep: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    listRequestWatchers: vi.fn(async () => ({ watchers: [] })),
    addRequestWatcher: vi.fn(async () => ({ watchers: [] })),
    removeRequestWatcher: vi.fn(async () => undefined),
    listRequestComments: vi.fn(async () => ({ comments: [] })),
    createRequestComment: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    listDelegations: vi.fn(async () => ({ delegations: [], total: 0, limit: 20, offset: 0 })),
    createDelegation: vi.fn(async () => {
      throw new Error('unimplemented in auth-flow stub')
    }),
    revokeDelegation: vi.fn(async () => undefined),
    listNotifications: vi.fn(async () => ({ notifications: [], total: 0, limit: 20, offset: 0 })),
    getUnreadNotificationCount: vi.fn(async () => ({ unread_count: 0 })),
    markNotificationRead: vi.fn(async () => undefined),
    markAllNotificationsRead: vi.fn(async () => ({ unread_count: 0 })),
    listAuditEvents: vi.fn(async () => ({ events: [], total: 0, limit: 20, offset: 0 })),
    getOpsSummary: vi.fn(async () => ({
      in_review_requests: 0,
      stale_steps: 0,
      departments_missing_leaders: 0,
      active_users: 0,
      audit_event_count: 0,
    })),
    triggerReminderSweep: vi.fn(async () => ({ dispatched: 0 })),
    listAdminDocs: vi.fn(async () => ({ docs: [] })),
    getAdminDocContent: vi.fn(async (lang, path) => ({ lang, path, content: '' })),
    ...overrides,
  }
}

function installMockWebAuthn(options?: {
  onCreate?: () => Promise<Credential | null>
  onGet?: () => Promise<Credential | null>
}) {
  const rawBytes = new Uint8Array([10, 20, 30, 40]).buffer
  const defaultCreate = vi.fn(async () => ({
    id: arrayBufferToBase64Url(rawBytes),
    rawId: rawBytes,
    type: 'public-key',
    authenticatorAttachment: 'platform',
    response: {
      clientDataJSON: new Uint8Array([1, 2, 3]).buffer,
      attestationObject: new Uint8Array([4, 5, 6]).buffer,
      getTransports: () => ['internal'],
    },
  }))
  const defaultGet = vi.fn(async () => ({
    id: arrayBufferToBase64Url(rawBytes),
    rawId: rawBytes,
    type: 'public-key',
    authenticatorAttachment: 'platform',
    response: {
      clientDataJSON: new Uint8Array([7, 8, 9]).buffer,
      authenticatorData: new Uint8Array([10, 11, 12]).buffer,
      signature: new Uint8Array([13, 14, 15]).buffer,
      userHandle: null,
    },
  }))

  Object.defineProperty(window, 'PublicKeyCredential', {
    configurable: true,
    writable: true,
    value: function PublicKeyCredentialStub() {},
  })
  Object.defineProperty(navigator, 'credentials', {
    configurable: true,
    writable: true,
    value: {
      create: options?.onCreate ?? defaultCreate,
      get: options?.onGet ?? defaultGet,
    },
  })

  return { createSpy: options?.onCreate ?? defaultCreate, getSpy: options?.onGet ?? defaultGet }
}

beforeEach(() => {
  setActivePinia(createPinia())
  i18n.global.locale.value = 'en'
  document.cookie = ''
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('typed API client CSRF injection and error mapping', () => {
  it('sends same-origin credentials, injects X-CSRF-Token only on mutating calls, and handles 204', async () => {
    const calls: Array<{ url: string; init: RequestInit | undefined }> = []
    let csrfToken: string | null = null

    const fetchMock: typeof fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      calls.push({ url, init })
      if (url === '/api/v1/auth/session') {
        return new Response(null, { status: 204 })
      }
      return new Response(
        JSON.stringify({
          locale: 'en',
          updated_at: '2026-12-22T05:00:00Z',
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )
    }) as typeof fetch

    const client = createApiClient({
      fetchImpl: fetchMock,
      getCsrfToken: () => csrfToken,
    })

    // Safe GET does not inject X-CSRF-Token even when present.
    csrfToken = 'csrf-secret-xyz'
    await client.updatePreferences({ locale: 'en' })
    await client.logout()

    expect(calls).toHaveLength(2)
    expect(calls[0]?.init?.credentials).toBe('same-origin')
    const putHeaders = calls[0]?.init?.headers as Record<string, string>
    expect(putHeaders[CSRF_HEADER_NAME]).toBe('csrf-secret-xyz')

    const deleteHeaders = calls[1]?.init?.headers as Record<string, string>
    expect(deleteHeaders[CSRF_HEADER_NAME]).toBe('csrf-secret-xyz')
  })

  it('omits X-CSRF-Token on pre-auth mutations when CSRF token is null and maps ErrorResponse payloads', async () => {
    const seenHeaders: Array<Record<string, string>> = []
    const fetchMock: typeof fetch = (async (_input: RequestInfo | URL, init?: RequestInit) => {
      seenHeaders.push((init?.headers ?? {}) as Record<string, string>)
      return new Response(
        JSON.stringify({
          error: {
            code: 'validation_error',
            message: 'invalid code: must be 6 digits',
            details: [{ field: 'code', message: 'must be 6 digits' }],
          },
        }),
        { status: 422, headers: { 'Content-Type': 'application/json' } },
      )
    }) as typeof fetch

    const client = createApiClient({
      fetchImpl: fetchMock,
      getCsrfToken: () => null,
    })

    await expect(client.verifyEmailOTP({ code: 'bad' })).rejects.toMatchObject({
      name: 'ApiClientError',
      status: 422,
      code: 'validation_error',
      details: [{ field: 'code', message: 'must be 6 digits' }],
    })
    expect(seenHeaders[0]?.[CSRF_HEADER_NAME]).toBeUndefined()
  })
})

describe('native WebAuthn helpers and error classification', () => {
  it('round-trips Base64URL and decodes/serializes registration and assertion options', async () => {
    const sample = new Uint8Array([0, 255, 254, 128, 63, 62, 1]).buffer
    const encoded = arrayBufferToBase64Url(sample)
    expect(encoded).not.toContain('=')
    expect(encoded).not.toContain('+')
    expect(encoded).not.toContain('/')
    expect(new Uint8Array(base64UrlToArrayBuffer(encoded))).toEqual(new Uint8Array(sample))

    const creation = parseCreationOptions({
      publicKey: {
        challenge: encoded,
        rp: { name: 'Ringi', id: 'localhost' },
        user: { id: encoded, name: 'hanako@example.com', displayName: 'Hanako' },
        pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
        excludeCredentials: [{ type: 'public-key', id: encoded, transports: ['internal'] }],
      },
    })
    expect(creation.challenge).toBeInstanceOf(ArrayBuffer)
    expect(creation.user.id).toBeInstanceOf(ArrayBuffer)
    expect(creation.excludeCredentials?.[0]?.id).toBeInstanceOf(ArrayBuffer)

    const request = parseRequestOptions({
      publicKey: {
        challenge: encoded,
        rpId: 'localhost',
        allowCredentials: [{ type: 'public-key', id: encoded }],
      },
    })
    expect(request.challenge).toBeInstanceOf(ArrayBuffer)
    expect(request.allowCredentials?.[0]?.id).toBeInstanceOf(ArrayBuffer)

    installMockWebAuthn()
    const regPayload = await runBrowserPasskeyRegistration({
      publicKey: {
        challenge: encoded,
        rp: { name: 'Ringi', id: 'localhost' },
        user: { id: encoded, name: 'hanako@example.com', displayName: 'Hanako' },
        pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
      },
    })
    expect(regPayload.type).toBe('public-key')
    expect((regPayload.response as Record<string, unknown>).transports).toEqual(['internal'])

    const assertPayload = await runBrowserPasskeyAssertion({
      publicKey: { challenge: encoded, rpId: 'localhost' },
    })
    expect(assertPayload.type).toBe('public-key')
    expect(typeof (assertPayload.response as Record<string, unknown>).signature).toBe('string')
  })

  it('classifies NotAllowedError as cancelled and InvalidStateError as already_registered', async () => {
    const encoded = arrayBufferToBase64Url(new Uint8Array([1, 2, 3, 4]).buffer)
    installMockWebAuthn({
      onGet: async () => {
        const err = new Error('User cancelled')
        err.name = 'NotAllowedError'
        throw err
      },
      onCreate: async () => {
        const err = new Error('Already registered')
        err.name = 'InvalidStateError'
        throw err
      },
    })

    await expect(
      runBrowserPasskeyAssertion({ publicKey: { challenge: encoded } }),
    ).rejects.toMatchObject({
      kind: 'cancelled',
    })

    await expect(
      runBrowserPasskeyRegistration({
        publicKey: {
          challenge: encoded,
          rp: { name: 'Ringi', id: 'localhost' },
          user: { id: encoded, name: 'a@b.c', displayName: 'A' },
          pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
        },
      }),
    ).rejects.toMatchObject({
      kind: 'already_registered',
    })
  })
})

describe('auth Pinia store state machine & router guards', () => {
  it('transitions anonymous -> preauth -> authenticated -> anonymous in memory without touching web storage or cookies', async () => {
    const localSetItem = vi.fn()
    const sessionSetItem = vi.fn()
    Object.defineProperty(window, 'localStorage', {
      configurable: true,
      value: {
        setItem: localSetItem,
        getItem: vi.fn(() => null),
        removeItem: vi.fn(),
        clear: vi.fn(),
        length: 0,
      },
    })
    Object.defineProperty(window, 'sessionStorage', {
      configurable: true,
      value: {
        setItem: sessionSetItem,
        getItem: vi.fn(() => null),
        removeItem: vi.fn(),
        clear: vi.fn(),
        length: 0,
      },
    })

    let loggedIn = false
    const stub = createStubApiClient({
      getMe: vi.fn(async () => {
        if (!loggedIn) {
          throw new ApiClientError(401, 'unauthenticated', 'unauthenticated')
        }
        return sampleMe()
      }),
      verifyEmailOTP: vi.fn(async () => {
        loggedIn = true
        return { authenticated: true as const, auth_method: 'email_otp' as const }
      }),
      logout: vi.fn(async () => {
        loggedIn = false
      }),
    })
    configureAuthStoreApiClient(stub)

    const auth = useAuthStore()
    await auth.bootstrap()
    expect(auth.phase).toBe('anonymous')
    expect(auth.csrfToken).toBeNull()

    await auth.startLogin('hanako@example.com', 'correct-horse-battery-staple')
    expect(auth.phase).toBe('preauth')
    expect(auth.isAuthenticated).toBe(false)
    expect(auth.csrfToken).toBeNull()

    await auth.completeEmailOtp('123456')
    expect(auth.phase).toBe('authenticated')
    expect(auth.user?.email).toBe('hanako@example.com')
    expect(auth.csrfToken).toBe('csrf-memory-token-123')

    // Verify zero secrets or session state written to localStorage, sessionStorage, or document.cookie.
    expect(localSetItem).not.toHaveBeenCalled()
    expect(sessionSetItem).not.toHaveBeenCalled()
    expect(document.cookie).toBe('')

    await auth.signOut()
    expect(auth.phase).toBe('anonymous')
    expect(auth.user).toBeNull()
    expect(auth.csrfToken).toBeNull()
  })

  it('enforces router guards across anonymous, preauth, and authenticated phases and recovers session on reload', async () => {
    let serverHasSession = false
    const stub = createStubApiClient({
      getMe: vi.fn(async () => {
        if (!serverHasSession) {
          throw new ApiClientError(401, 'unauthenticated', 'unauthenticated')
        }
        return sampleMe()
      }),
      verifyEmailOTP: vi.fn(async () => {
        serverHasSession = true
        return { authenticated: true as const, auth_method: 'email_otp' as const }
      }),
    })
    configureAuthStoreApiClient(stub)

    const router = createAppRouter(createMemoryHistory())
    const auth = useAuthStore()

    // Anonymous user attempting protected route or 2FA route -> /login.
    await router.push('/account/security')
    await router.isReady()
    expect(router.currentRoute.value.name).toBe('login')

    await router.push('/login/2fa')
    expect(router.currentRoute.value.name).toBe('login')

    // Pre-auth user is confined strictly to /login/2fa.
    await auth.startLogin('hanako@example.com', 'correct-horse-battery-staple')
    await router.push('/account/security')
    expect(router.currentRoute.value.name).toBe('two-factor')

    await router.push('/login')
    expect(router.currentRoute.value.name).toBe('two-factor')

    // Upgrade to authenticated -> /login and /login/2fa redirect away to /account/security.
    await auth.completeEmailOtp('123456')
    await router.push('/login')
    expect(router.currentRoute.value.name).toBe('account-security')
    await router.push('/login/2fa')
    expect(router.currentRoute.value.name).toBe('account-security')

    // Simulate page reload (fresh Pinia store) while httpOnly cookie remains valid on backend.
    setActivePinia(createPinia())
    configureAuthStoreApiClient(stub)
    const reloadedRouter = createAppRouter(createMemoryHistory())
    await reloadedRouter.push('/login')
    await reloadedRouter.isReady()
    expect(reloadedRouter.currentRoute.value.name).toBe('account-security')
  })
})

describe('LoginView, TwoFactorView, AccountSecurityView, and App QA shell', () => {
  it('renders non-enumerating errors, disables submit while pending, and advances from LoginView to /login/2fa', async () => {
    let resolveLogin: () => void = () => {}
    const stub = createStubApiClient({
      login: vi
        .fn()
        .mockRejectedValueOnce(new ApiClientError(401, 'unauthenticated', 'user not found'))
        .mockImplementationOnce(
          () =>
            new Promise((resolve) => {
              resolveLogin = () =>
                resolve({
                  status: '2fa_pending' as const,
                  available_methods: ['email_otp', 'passkey'] as ('email_otp' | 'passkey')[],
                  email_otp_sent: true,
                  expires_at: '2026-12-22T05:05:00Z',
                })
            }),
        ),
    })
    configureAuthStoreApiClient(stub)

    const router = createAppRouter(createMemoryHistory())
    await router.push('/login')
    await router.isReady()

    const wrapper = mount(LoginView, {
      global: { plugins: [i18n, router] },
      attachTo: document.body,
    })

    const emailInput = wrapper.get('input[name="email"]')
    const passwordInput = wrapper.get('input[name="password"]')
    expect(emailInput.attributes('autocomplete')).toBe('username')
    expect(passwordInput.attributes('autocomplete')).toBe('current-password')

    // 1. Failed login shows generic non-enumerating message in aria-live region.
    await emailInput.setValue('unknown@example.com')
    await passwordInput.setValue('wrong-password')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const errorRegion = wrapper.get('[data-testid="login-error"]')
    expect(errorRegion.attributes('aria-live')).toBe('assertive')
    expect(errorRegion.text()).toContain(
      'The email address or password is incorrect, or sign-in is unavailable for this account.',
    )
    expect(errorRegion.text()).not.toContain('user not found')

    // 2. Pending login disables submit button until resolved, then navigates to /login/2fa.
    await passwordInput.setValue('correct-horse-battery-staple')
    await wrapper.get('form').trigger('submit')
    expect(wrapper.get('[data-testid="login-submit"]').attributes('disabled')).toBeDefined()

    resolveLogin()
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('two-factor')
    wrapper.unmount()
  })

  it('supports Email OTP verification/resend and Passkey 2FA switching in TwoFactorView', async () => {
    installMockWebAuthn()
    let sessionActive = false
    const stub = createStubApiClient({
      getMe: vi.fn(async () => {
        if (!sessionActive) {
          throw new ApiClientError(401, 'unauthenticated', 'unauthenticated')
        }
        return sampleMe({ auth_method: 'passkey', passkey_count: 1 })
      }),
      resendEmailOTP: vi
        .fn()
        .mockResolvedValueOnce({
          email_otp_sent: true,
          expires_at: '2026-12-22T05:10:00Z',
          resend_available_at: '2026-12-22T05:06:00Z',
        })
        .mockRejectedValueOnce(new ApiClientError(429, 'rate_limited', 'cooldown active')),
      finishPasskeyLogin: vi.fn(async () => {
        sessionActive = true
        return { authenticated: true as const, auth_method: 'passkey' as const }
      }),
    })
    configureAuthStoreApiClient(stub)

    const auth = useAuthStore()
    const router = createAppRouter(createMemoryHistory())
    await auth.startLogin('hanako@example.com', 'correct-horse-battery-staple')
    await router.push('/login/2fa')
    await router.isReady()

    const wrapper = mount(TwoFactorView, {
      global: { plugins: [i18n, router] },
      attachTo: document.body,
    })

    const otpInput = wrapper.get('[data-testid="otp-input"]')
    expect(otpInput.attributes('inputmode')).toBe('numeric')
    expect(otpInput.attributes('autocomplete')).toBe('one-time-code')

    // Invalid format check before hitting server.
    await otpInput.setValue('12ab')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.get('[data-testid="two-factor-error"]').text()).toContain('6-digit')

    // Resend OTP -> polite notice, then 429 rate-limit error.
    await wrapper.get('[data-testid="resend-otp-button"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="two-factor-notice"]').text()).toContain(
      'fresh verification code',
    )

    await wrapper.get('[data-testid="resend-otp-button"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="two-factor-error"]').text()).toContain('Too many')

    // Switch to Passkey mode and complete WebAuthn assertion via mocked navigator.credentials.get.
    const passkeyTab = wrapper.get('[data-testid="mode-passkey"]')
    await passkeyTab.trigger('click')
    expect(passkeyTab.attributes('aria-pressed')).toBe('true')

    await wrapper.get('[data-testid="passkey-verify-button"]').trigger('click')
    await flushPromises()

    expect(stub.beginPasskeyLogin).toHaveBeenCalledTimes(1)
    expect(stub.finishPasskeyLogin).toHaveBeenCalledTimes(1)
    expect(auth.phase).toBe('authenticated')
    expect(router.currentRoute.value.name).toBe('account-security')
    wrapper.unmount()
  })

  it('manages passkey list/register/rename/delete, load errors, and password updates in AccountSecurityView', async () => {
    const { createSpy } = installMockWebAuthn()
    const items: PasskeyItem[] = []
    const stub = createStubApiClient({
      getMe: vi.fn(async () => sampleMe({ passkey_count: items.length })),
      listMyPasskeys: vi
        .fn()
        .mockRejectedValueOnce(new ApiClientError(500, 'internal_error', 'temporary failure'))
        .mockImplementation(async () => ({ passkeys: [...items] })),
      finishPasskeyRegistration: vi.fn(async ({ label }) => {
        const created = samplePasskey({ label })
        items.push(created)
        return created
      }),
      updateMyPasskeyLabel: vi.fn(async (id, { label }) => {
        const updated = samplePasskey({ id, label })
        const idx = items.findIndex((p) => p.id === id)
        if (idx >= 0) {
          items[idx] = updated
        }
        return updated
      }),
      deleteMyPasskey: vi.fn(async (id) => {
        const idx = items.findIndex((p) => p.id === id)
        if (idx >= 0) {
          items.splice(idx, 1)
        }
      }),
    })
    configureAuthStoreApiClient(stub)

    const auth = useAuthStore()
    await auth.bootstrap()
    expect(auth.phase).toBe('authenticated')

    const wrapper = mount(AccountSecurityView, {
      global: { plugins: [i18n] },
      attachTo: document.body,
    })

    // First load fails -> shows error state and Retry button.
    await flushPromises()
    expect(wrapper.text()).toContain('Unable to load registered passkeys.')

    // Retry -> shows empty state.
    await wrapper.get('[data-testid="retry-passkeys"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="passkeys-empty"]').text()).toContain(
      'No passkeys registered yet.',
    )

    // Register a passkey via mocked navigator.credentials.create.
    await wrapper.get('[data-testid="new-passkey-label"]').setValue('Office YubiKey 5C')
    await wrapper.get('form.inline-form').trigger('submit')
    await flushPromises()

    expect(createSpy).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-testid="passkey-list"]').text()).toContain('Office YubiKey 5C')
    expect(auth.user?.passkey_count).toBe(1)

    // Rename the passkey.
    await wrapper.get('[data-testid="rename-passkey-button"]').trigger('click')
    await wrapper.get('[data-testid="rename-passkey-input"]').setValue('Primary MacBook Key')
    await wrapper.get('[data-testid="save-rename-button"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="passkey-list"]').text()).toContain('Primary MacBook Key')

    // Delete the passkey via confirmation.
    await wrapper.get('[data-testid="delete-passkey-button"]').trigger('click')
    await wrapper.get('[data-testid="confirm-delete-passkey"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="passkeys-empty"]').exists()).toBe(true)
    expect(auth.user?.passkey_count).toBe(0)

    // Password change validation + success.
    await wrapper.get('#current-password').setValue('old-password-123')
    await wrapper.get('#new-password').setValue('short')
    await wrapper.get('#confirm-password').setValue('short')
    const forms = wrapper.findAll('form')
    await forms[1]?.trigger('submit')
    await flushPromises()
    expect(wrapper.get('[data-testid="password-error"]').text()).toContain('at least 12 characters')

    await wrapper.get('#new-password').setValue('updated-strong-passphrase-2026')
    await wrapper.get('#confirm-password').setValue('updated-strong-passphrase-2026')
    await forms[1]?.trigger('submit')
    await flushPromises()
    expect(stub.updatePassword).toHaveBeenCalledWith({
      current_password: 'old-password-123',
      new_password: 'updated-strong-passphrase-2026',
    })
    expect(wrapper.get('[data-testid="password-notice"]').text()).toContain('Password updated')
    wrapper.unmount()
  })

  it('preserves QA banner and (QA) title in App.vue and hides authenticated controls until 2FA completes', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation(async (input) => {
      const url = String(input)
      if (url === '/api/v1/meta') {
        return new Response(
          JSON.stringify({
            product_name: 'Ringi',
            version: '0.2.0',
            default_locale: 'ja',
            environment: 'qa',
          }),
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        )
      }
      return new Response(
        JSON.stringify({ error: { code: 'unauthenticated', message: 'unauthenticated' } }),
        { status: 401, headers: { 'Content-Type': 'application/json' } },
      )
    })

    configureAuthStoreApiClient(
      createApiClient({
        fetchImpl: globalThis.fetch,
      }),
    )

    const router = createAppRouter(createMemoryHistory())
    await router.push('/')
    await router.isReady()

    const wrapper = mount(App, {
      global: { plugins: [i18n, router] },
    })
    await flushPromises()

    expect(fetchSpy).toHaveBeenCalled()
    expect(wrapper.get('[data-testid="qa-banner"]').text()).toContain('QA ENVIRONMENT')
    expect(document.title).toBe('サインイン | Ringi (QA)')
    expect(wrapper.find('[data-testid="login-shell"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="signout-button"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="account-security-view"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows localized 429 message and disables submit when login is rate limited', async () => {
    const mockFetch = vi.fn<typeof fetch>(async () => {
      return new Response(
        JSON.stringify({ error: { code: 'rate_limited', message: 'too many requests' } }),
        { status: 429, headers: { 'Content-Type': 'application/json', 'Retry-After': '10' } },
      )
    })

    setActivePinia(createPinia())
    configureAuthStoreApiClient(createApiClient({ fetchImpl: mockFetch }))
    i18n.global.locale.value = 'en'
    const router = createAppRouter(createMemoryHistory())
    await router.push('/login')
    await router.isReady()

    const wrapper = mount(LoginView, {
      global: { plugins: [i18n, router] },
    })

    await wrapper.get('#login-email').setValue('user@ringi.local')
    await wrapper.get('#login-password').setValue('SomePassword123!')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.get('[data-testid="login-error"]').text()).toContain('Too many sign-in attempts')
    expect(
      (wrapper.get('[data-testid="login-submit"]').element as HTMLButtonElement).disabled,
    ).toBe(true)
    expect(wrapper.get('#login-password').attributes('maxlength')).toBe('256')
    wrapper.unmount()
  })
})
