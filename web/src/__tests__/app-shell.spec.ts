import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import App from '../App.vue'
import { createApiClient, type AuthMeResponse } from '../api/client'
import ConfirmDialog from '../components/ui/ConfirmDialog.vue'
import ToastRegion from '../components/ui/ToastRegion.vue'
import { clearToasts, useToast } from '../composables/useToast'
import { i18n } from '../i18n'
import { createAppRouter } from '../router'
import { configureAuthStoreApiClient, useAuthStore } from '../stores/auth'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const adminProfile: AuthMeResponse = {
  id: '00000000-0000-0000-0000-000000000001',
  email: 'admin@qa.local',
  display_name_ja: '管理者',
  display_name_en: 'Admin User',
  department_id: '00000000-0000-0000-0000-000000000010',
  department_code: 'QA',
  department_name_ja: 'QA部門',
  department_name_en: 'QA',
  department_tier: 'department_head',
  is_finance_approver: false,
  locale: 'en',
  auth_method: 'email_otp',
  passkey_count: 0,
  roles: ['admin'],
  permissions: ['departments:manage', 'users:manage', 'rbac:manage', 'users:manage_2fa'],
  csrf_token: 'csrf-token',
}

const applicantProfile: AuthMeResponse = {
  ...adminProfile,
  id: '00000000-0000-0000-0000-000000000002',
  email: 'applicant@qa.local',
  roles: ['applicant'],
  permissions: [],
}

function stubMetaFetch() {
  const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input)
    if (url === '/api/v1/meta') {
      return jsonResponse({
        product_name: 'Ringi',
        environment: 'qa',
        version: '0.1.0',
        default_locale: 'ja',
      })
    }
    if (url === '/api/v1/auth/me/passkeys') {
      return jsonResponse({ passkeys: [] })
    }
    if (url.startsWith('/api/v1/requests/department')) {
      return jsonResponse({ requests: [], total: 0, limit: 20, offset: 0 })
    }
    return jsonResponse({}, 404)
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

async function mountAppAt(path: string, user: AuthMeResponse | null) {
  const fetchMock = stubMetaFetch()
  const pinia = createPinia()
  setActivePinia(pinia)
  i18n.global.locale.value = 'en'

  const auth = useAuthStore()
  if (user) {
    auth.user = user
    auth.csrfToken = user.csrf_token
    auth.phase = 'authenticated'
  } else {
    auth.user = null
    auth.csrfToken = ''
    auth.phase = 'anonymous'
  }
  auth.initialized = true

  configureAuthStoreApiClient(
    createApiClient({
      fetchImpl: fetchMock as typeof fetch,
      getCsrfToken: () => auth.csrfToken,
    }),
  )

  const router = createAppRouter(createMemoryHistory())
  await router.push(path)
  await router.isReady()

  const wrapper = mount(App, {
    attachTo: document.body,
    global: { plugins: [pinia, router, i18n] },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('App shell, navigation, toasts, and confirm dialog', () => {
  beforeEach(() => {
    clearToasts()
  })

  afterEach(() => {
    clearToasts()
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('renders centered auth shell without sidebar on /login', async () => {
    const { wrapper } = await mountAppAt('/login', null)
    try {
      expect(wrapper.find('[data-testid="auth-shell"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="app-sidebar"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="qa-banner"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="auth-status-line"]').text()).toContain('qa')
    } finally {
      wrapper.unmount()
    }
  })

  it('renders sidebar shell with permission-gated admin links and compact status line for admin', async () => {
    const { wrapper } = await mountAppAt('/account/security', adminProfile)
    try {
      expect(wrapper.find('[data-testid="authenticated-shell"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="app-sidebar"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="nav-admin-section"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="nav-admin-departments"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="nav-admin-users"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="nav-admin-roles"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="sidebar-user-email"]').text()).toBe(adminProfile.email)
      expect(wrapper.find('[data-testid="sidebar-status-line"]').text()).toContain('v0.1.0')
      expect(wrapper.find('.status-card').exists()).toBe(false)
      expect(wrapper.find('[data-testid="nav-account-security"]').attributes('aria-current')).toBe(
        'page',
      )
    } finally {
      wrapper.unmount()
    }
  })

  it('hides Administration section and all admin links for non-admin users', async () => {
    const { wrapper } = await mountAppAt('/account/security', applicantProfile)
    try {
      expect(wrapper.find('[data-testid="app-sidebar"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="nav-admin-section"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="nav-admin-departments"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="nav-admin-users"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="nav-admin-roles"]').exists()).toBe(false)
    } finally {
      wrapper.unmount()
    }
  })

  it('unlocks Department Requests nav and route strictly for canonical requests:read_department_subordinates', async () => {
    const approverProfile: AuthMeResponse = {
      ...applicantProfile,
      roles: ['approver'],
      permissions: ['steps:act_assigned', 'requests:read_department_subordinates'],
    }
    const { wrapper } = await mountAppAt('/requests/department', approverProfile)
    try {
      expect(wrapper.find('[data-testid="nav-requests-department"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="requests-list-department"]').exists()).toBe(true)
    } finally {
      wrapper.unmount()
    }
  })

  it('toggles mobile navigation drawer with aria-expanded and closes on Escape returning focus', async () => {
    const { wrapper } = await mountAppAt('/account/security', adminProfile)
    try {
      const toggle = wrapper.find('[data-testid="nav-toggle"]')
      expect(toggle.attributes('aria-expanded')).toBe('false')

      await toggle.trigger('click')
      await flushPromises()
      expect(toggle.attributes('aria-expanded')).toBe('true')
      expect(wrapper.find('[data-testid="nav-backdrop"]').exists()).toBe(true)

      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
      await flushPromises()
      expect(toggle.attributes('aria-expanded')).toBe('false')
      expect(document.activeElement).toBe(toggle.element)
    } finally {
      wrapper.unmount()
    }
  })

  it('renders NotFoundView for unknown authenticated routes', async () => {
    const { wrapper } = await mountAppAt('/does-not-exist', adminProfile)
    try {
      expect(wrapper.find('[data-testid="not-found-view"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="not-found-back"]').exists()).toBe(true)
    } finally {
      wrapper.unmount()
    }
  })

  it('queues, announces, manually dismisses, and auto-dismisses toasts', async () => {
    vi.useFakeTimers()
    const wrapper = mount(ToastRegion, { global: { plugins: [i18n] } })
    const toast = useToast()

    toast.showSuccess('First saved')
    toast.showError('Action failed')
    toast.showSuccess('Third saved')
    toast.showSuccess('Queued fourth')
    await flushPromises()

    expect(wrapper.findAll('[data-testid="toast-success"]')).toHaveLength(2)
    expect(wrapper.findAll('[data-testid="toast-error"]')).toHaveLength(1)
    expect(wrapper.find('[data-testid="toast-success"]').attributes('aria-live')).toBe('polite')
    expect(wrapper.find('[data-testid="toast-error"]').attributes('aria-live')).toBe('assertive')
    expect(wrapper.text()).not.toContain('Queued fourth')

    await wrapper.find('[data-testid="toast-dismiss"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Queued fourth')

    vi.advanceTimersByTime(5000)
    await flushPromises()
    expect(wrapper.findAll('.toast-item')).toHaveLength(0)
    wrapper.unmount()
  })

  it('ConfirmDialog traps focus, dismisses on Escape and backdrop, and restores trigger focus', async () => {
    const trigger = document.createElement('button')
    trigger.textContent = 'Trigger'
    document.body.appendChild(trigger)
    trigger.focus()

    const wrapper = mount(ConfirmDialog, {
      attachTo: document.body,
      global: { plugins: [i18n] },
      props: {
        open: false,
        title: 'Revoke sessions',
        message: 'Revoke all sessions for admin@qa.local?',
        tone: 'danger',
      },
    })

    try {
      await wrapper.setProps({ open: true })
      await flushPromises()

      const cancelBtn = wrapper.find('[data-testid="confirm-dialog-cancel"]')
      const confirmBtn = wrapper.find('[data-testid="confirm-dialog-confirm"]')
      expect(document.activeElement).toBe(cancelBtn.element)

      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true }))
      await flushPromises()
      expect(document.activeElement).toBe(confirmBtn.element)

      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
      await flushPromises()
      expect(wrapper.emitted('cancel')).toHaveLength(1)

      await wrapper.find('[data-testid="confirm-dialog-backdrop"]').trigger('click')
      expect(wrapper.emitted('cancel')).toHaveLength(2)

      await confirmBtn.trigger('click')
      expect(wrapper.emitted('confirm')).toHaveLength(1)

      await wrapper.setProps({ open: false })
      await flushPromises()
      expect(document.activeElement).toBe(trigger)
    } finally {
      wrapper.unmount()
      trigger.remove()
    }
  })
})
