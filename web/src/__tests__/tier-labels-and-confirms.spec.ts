import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import {
  createApiClient,
  type AdminDepartmentDetail,
  type AdminUserDetail,
  type AuthMeResponse,
  type TierLabelsResponse,
} from '../api/client'
import TierLabelsForm from '../components/admin/departments/TierLabelsForm.vue'
import UserForm from '../components/admin/users/UserForm.vue'
import { i18n } from '../i18n'
import { createAppRouter } from '../router'
import { configureAuthStoreApiClient, useAuthStore } from '../stores/auth'
import UsersView from '../views/admin/UsersView.vue'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const sampleTierLabels: TierLabelsResponse = {
  version: 1,
  employee: {
    label: { ja: '一般社員', en: 'Employee' },
    default: { ja: '一般社員', en: 'Employee' },
    overridden: false,
  },
  manager: {
    label: { ja: 'チーム長', en: 'Manager' },
    default: { ja: '課長', en: 'Manager' },
    overridden: true,
  },
  department_head: {
    label: { ja: '部長', en: 'Department Head' },
    default: { ja: '部長', en: 'Department Head' },
    overridden: false,
  },
}

const adminProfile: AuthMeResponse = {
  id: '00000000-0000-4000-8000-000000000001',
  email: 'admin@ringi.local',
  display_name_ja: '管理 太郎',
  display_name_en: 'Admin Taro',
  department_id: '00000000-0000-4000-8000-000000000010',
  department_code: 'HQ',
  department_name_ja: '本社',
  department_name_en: 'Headquarters',
  department_tier: 'department_head',
  is_finance_approver: false,
  locale: 'en',
  auth_method: 'email_otp',
  roles: ['admin'],
  permissions: ['departments:manage', 'users:manage', 'users:manage_2fa', 'rbac:manage'],
  passkey_count: 1,
  csrf_token: 'csrf-admin-test-token',
}

const sampleDept: AdminDepartmentDetail = {
  id: '00000000-0000-4000-8000-000000000010',
  code: 'HQ',
  name_ja: '本社',
  name_en: 'Headquarters',
  is_active: true,
  member_count: 1,
  department_heads: [],
  created_at: '2026-12-01T00:00:00Z',
  updated_at: '2026-12-01T00:00:00Z',
}

const sampleUser: AdminUserDetail = {
  id: '00000000-0000-4000-8000-000000000020',
  email: 'bob@ringi.local',
  display_name_ja: '鈴木 ボブ',
  display_name_en: 'Bob Suzuki',
  department_id: sampleDept.id,
  department_tier: 'employee',
  is_finance_approver: false,
  locale: 'en',
  is_active: true,
  roles: ['applicant'],
  passkey_count: 2,
  manageable: true,
  created_at: '2026-12-01T00:00:00Z',
  updated_at: '2026-12-01T00:00:00Z',
}

describe('TierLabelsForm', () => {
  beforeEach(() => {
    i18n.global.locale.value = 'en'
  })

  it('renders defaults, overridden text indicator, disables save when unchanged, and shows 422 error', () => {
    const wrapper = mount(TierLabelsForm, {
      props: {
        tierLabels: sampleTierLabels,
        saving: false,
        error: 'must be at most 40 characters',
        notice: null,
      },
      global: { plugins: [i18n] },
    })

    expect(wrapper.find('[data-testid="tier-default-manager-ja"]').text()).toContain('課長')
    expect(wrapper.find('[data-testid="tier-overridden-manager"]').text()).toContain('Overridden')
    expect(wrapper.find('[data-testid="tier-overridden-employee"]').exists()).toBe(false)
    expect(
      (wrapper.find('[data-testid="tier-labels-submit"]').element as HTMLButtonElement).disabled,
    ).toBe(true)
    const errEl = wrapper.find('[data-testid="tier-labels-error"]')
    expect(errEl.text()).toContain('must be at most 40 characters')
    expect(errEl.attributes('aria-live')).toBe('assertive')

    const resetButtons = [
      wrapper.find('[data-testid="tier-reset-employee"]'),
      wrapper.find('[data-testid="tier-reset-manager"]'),
      wrapper.find('[data-testid="tier-reset-department_head"]'),
    ]
    const ariaLabels = resetButtons.map((btn) => btn.attributes('aria-label') ?? '')
    expect(new Set(ariaLabels).size).toBe(3)
    for (let i = 0; i < resetButtons.length; i += 1) {
      expect(ariaLabels[i]).toContain(resetButtons[i].text().trim())
    }
  })

  it('emits only changed non-default tiers with empty string for default-equal language', async () => {
    const wrapper = mount(TierLabelsForm, {
      props: {
        tierLabels: {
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
        },
        saving: false,
        error: null,
        notice: null,
      },
      global: { plugins: [i18n] },
    })

    await wrapper.find('[data-testid="tier-input-manager-en"]').setValue('Team Lead')
    await wrapper.find('[data-testid="tier-labels-form"]').trigger('submit')

    expect(wrapper.emitted('save')).toEqual([
      [{ version: 1, manager: { ja: '', en: 'Team Lead' } }],
    ])
  })

  it('reset-to-default clears an overridden tier from the emitted payload', async () => {
    const wrapper = mount(TierLabelsForm, {
      props: {
        tierLabels: sampleTierLabels,
        saving: false,
        error: null,
        notice: null,
      },
      global: { plugins: [i18n] },
    })

    await wrapper.find('[data-testid="tier-reset-manager"]').trigger('click')
    await wrapper.find('[data-testid="tier-labels-form"]').trigger('submit')

    expect(wrapper.emitted('save')).toEqual([[{ version: 1 }]])
  })
})

describe('UsersView confirmations and autocomplete', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    i18n.global.locale.value = 'en'
  })

  async function mountUsersView(mutatingCalls: string[], users: AdminUserDetail[] = [sampleUser]) {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = (init?.method ?? 'GET').toUpperCase()
      if (method !== 'GET') mutatingCalls.push(`${method} ${url}`)

      if (url.startsWith('/api/v1/admin/departments') && method === 'GET') {
        return jsonResponse({ departments: [sampleDept], total: 1, limit: 100, offset: 0 })
      }
      if (url.startsWith('/api/v1/admin/rbac/roles') && method === 'GET') {
        return jsonResponse({ roles: [], total: 0, limit: 100, offset: 0 })
      }
      if (url.startsWith('/api/v1/admin/users') && method === 'GET') {
        return jsonResponse({ users, total: users.length, limit: 20, offset: 0 })
      }
      if (url.endsWith('/sessions') || url.endsWith('/passkeys')) {
        return jsonResponse({ revoked_count: 1 })
      }
      return jsonResponse({}, 404)
    })

    const pinia = createPinia()
    setActivePinia(pinia)
    const auth = useAuthStore()
    auth.user = adminProfile
    auth.csrfToken = adminProfile.csrf_token
    auth.phase = 'authenticated'
    auth.initialized = true
    configureAuthStoreApiClient(
      createApiClient({ fetchImpl: fetchMock as typeof fetch, getCsrfToken: () => auth.csrfToken }),
    )

    const router = createAppRouter(createMemoryHistory())
    await router.push('/admin/users')
    await router.isReady()

    return mount(UsersView, {
      attachTo: document.body,
      global: { plugins: [pinia, router, i18n] },
    })
  }

  it('sets autocomplete=new-password and toggles visibility on admin create-user password input', async () => {
    const wrapper = mount(UserForm, {
      global: { plugins: [i18n] },
      props: {
        editingUser: null,
        users: [],
        departments: [sampleDept],
        roles: [],
        saving: false,
        canManageUsers: true,
        canManageRBAC: false,
      },
    })
    try {
      const pwInput = wrapper.find('[data-testid="user-input-password"]')
      expect(pwInput.attributes('autocomplete')).toBe('new-password')
      expect(pwInput.attributes('type')).toBe('password')

      await wrapper.find('[data-testid="user-toggle-password"]').trigger('click')
      expect(pwInput.attributes('type')).toBe('text')
    } finally {
      wrapper.unmount()
    }
  })

  it('supports keyboard navigation, Escape close, and focus return on row actions menu', async () => {
    const mutatingCalls: string[] = []
    const wrapper = await mountUsersView(mutatingCalls)
    try {
      await flushPromises()

      const menuTrigger = wrapper.find(`[data-testid="user-actions-${sampleUser.email}"]`)
      expect(menuTrigger.attributes('aria-haspopup')).toBe('menu')
      expect(menuTrigger.attributes('aria-expanded')).toBe('false')
      ;(menuTrigger.element as HTMLButtonElement).focus()
      await menuTrigger.trigger('click')
      await flushPromises()
      expect(menuTrigger.attributes('aria-expanded')).toBe('true')

      const revokeItem = wrapper.find(`[data-testid="user-revoke-sessions-${sampleUser.email}"]`)
      const resetItem = wrapper.find(`[data-testid="user-reset-passkeys-${sampleUser.email}"]`)
      expect(document.activeElement).toBe(revokeItem.element)

      await revokeItem.trigger('keydown', { key: 'ArrowDown' })
      expect(document.activeElement).toBe(resetItem.element)

      await resetItem.trigger('keydown', { key: 'ArrowUp' })
      expect(document.activeElement).toBe(revokeItem.element)

      await revokeItem.trigger('keydown', { key: 'Escape' })
      await flushPromises()
      expect(menuTrigger.attributes('aria-expanded')).toBe('false')
      expect(document.activeElement).toBe(menuTrigger.element)
      expect(mutatingCalls).toHaveLength(0)
    } finally {
      wrapper.unmount()
    }
  })

  it('requires confirmation and manages focus for revoke sessions', async () => {
    const mutatingCalls: string[] = []
    const wrapper = await mountUsersView(mutatingCalls)
    try {
      await flushPromises()

      const menuTriggerSelector = `[data-testid="user-actions-${sampleUser.email}"]`
      const triggerSelector = `[data-testid="user-revoke-sessions-${sampleUser.email}"]`
      const confirmSelector = `[data-testid="user-confirm-revoke-sessions-${sampleUser.email}"]`
      const cancelSelector = `[data-testid="user-cancel-revoke-sessions-${sampleUser.email}"]`

      await wrapper.find(menuTriggerSelector).trigger('click')
      await flushPromises()
      await wrapper.find(triggerSelector).trigger('click')
      await flushPromises()
      expect(mutatingCalls).toHaveLength(0)
      expect(document.activeElement).toBe(wrapper.find(cancelSelector).element)

      await wrapper.find(cancelSelector).trigger('click')
      await flushPromises()
      expect(mutatingCalls).toHaveLength(0)
      expect(document.activeElement).toBe(wrapper.find(menuTriggerSelector).element)

      await wrapper.find(menuTriggerSelector).trigger('click')
      await flushPromises()
      await wrapper.find(triggerSelector).trigger('click')
      await flushPromises()
      expect(mutatingCalls).toHaveLength(0)
      expect(document.activeElement).toBe(wrapper.find(cancelSelector).element)

      await wrapper.find(confirmSelector).trigger('click')
      await flushPromises()
      expect(mutatingCalls).toEqual([`DELETE /api/v1/admin/users/${sampleUser.id}/sessions`])
    } finally {
      wrapper.unmount()
    }
  })

  it('requires confirmation and manages focus for reset passkeys', async () => {
    const mutatingCalls: string[] = []
    const wrapper = await mountUsersView(mutatingCalls)
    try {
      await flushPromises()

      const menuTriggerSelector = `[data-testid="user-actions-${sampleUser.email}"]`
      const triggerSelector = `[data-testid="user-reset-passkeys-${sampleUser.email}"]`
      const confirmSelector = `[data-testid="user-confirm-reset-passkeys-${sampleUser.email}"]`
      const cancelSelector = `[data-testid="user-cancel-reset-passkeys-${sampleUser.email}"]`

      await wrapper.find(menuTriggerSelector).trigger('click')
      await flushPromises()
      await wrapper.find(triggerSelector).trigger('click')
      await flushPromises()
      expect(mutatingCalls).toHaveLength(0)
      expect(document.activeElement).toBe(wrapper.find(cancelSelector).element)

      await wrapper.find(cancelSelector).trigger('click')
      await flushPromises()
      expect(mutatingCalls).toHaveLength(0)
      expect(document.activeElement).toBe(wrapper.find(menuTriggerSelector).element)

      await wrapper.find(menuTriggerSelector).trigger('click')
      await flushPromises()
      await wrapper.find(triggerSelector).trigger('click')
      await flushPromises()
      expect(mutatingCalls).toHaveLength(0)
      expect(document.activeElement).toBe(wrapper.find(cancelSelector).element)

      await wrapper.find(confirmSelector).trigger('click')
      await flushPromises()
      expect(mutatingCalls).toEqual([`DELETE /api/v1/admin/users/${sampleUser.id}/passkeys`])
    } finally {
      wrapper.unmount()
    }
  })

  it('hides destructive overflow actions when manageable is false', async () => {
    const wrapper = await mountUsersView([], [{ ...sampleUser, manageable: false }])
    try {
      await flushPromises()
      expect(wrapper.find(`[data-testid="user-row-${sampleUser.email}"]`).exists()).toBe(true)
      expect(wrapper.find(`[data-testid="user-actions-${sampleUser.email}"]`).exists()).toBe(false)
    } finally {
      wrapper.unmount()
    }
  })
})
