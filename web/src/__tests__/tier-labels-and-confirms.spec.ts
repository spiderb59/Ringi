import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  createApiClient,
  type AdminDepartmentDetail,
  type AdminUserDetail,
  type AuthMeResponse,
  type TierLabelsResponse,
} from '../api/client'
import TierLabelsForm from '../components/admin/departments/TierLabelsForm.vue'
import { i18n } from '../i18n'
import { configureAuthStoreApiClient, useAuthStore } from '../stores/auth'
import UsersView from '../views/admin/UsersView.vue'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const sampleTierLabels: TierLabelsResponse = {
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
  })

  it('emits only changed non-default tiers with empty string for default-equal language', async () => {
    const wrapper = mount(TierLabelsForm, {
      props: {
        tierLabels: {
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

    expect(wrapper.emitted('save')).toEqual([[{ manager: { ja: '', en: 'Team Lead' } }]])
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

    expect(wrapper.emitted('save')).toEqual([[{}]])
  })
})

describe('UsersView confirmations and autocomplete', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    i18n.global.locale.value = 'en'
  })

  it('requires confirmation before revoke/reset, cancels cleanly, and sets autocomplete=new-password', async () => {
    const mutatingCalls: string[] = []
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = (init?.method ?? 'GET').toUpperCase()
      if (method !== 'GET') mutatingCalls.push(`${method} ${url}`)

      if (url === '/api/v1/admin/departments') return jsonResponse({ departments: [sampleDept] })
      if (url === '/api/v1/admin/rbac/roles') return jsonResponse({ roles: [] })
      if (url.startsWith('/api/v1/admin/users') && method === 'GET') {
        return jsonResponse({ users: [sampleUser] })
      }
      if (url.endsWith('/sessions') || url.endsWith('/passkeys')) {
        return jsonResponse({ revoked_count: 1 })
      }
      return jsonResponse({}, 404)
    })

    const auth = useAuthStore()
    auth.user = adminProfile
    auth.csrfToken = adminProfile.csrf_token
    auth.phase = 'authenticated'
    auth.initialized = true
    configureAuthStoreApiClient(
      createApiClient({ fetchImpl: fetchMock as typeof fetch, getCsrfToken: () => auth.csrfToken }),
    )

    const wrapper = mount(UsersView, { global: { plugins: [i18n] } })
    await flushPromises()

    expect(wrapper.find('[data-testid="user-input-password"]').attributes('autocomplete')).toBe(
      'new-password',
    )

    // Cancel revoke -> zero API calls
    await wrapper.find(`[data-testid="user-revoke-sessions-${sampleUser.email}"]`).trigger('click')
    expect(mutatingCalls).toHaveLength(0)
    await wrapper
      .find(`[data-testid="user-cancel-revoke-sessions-${sampleUser.email}"]`)
      .trigger('click')
    expect(mutatingCalls).toHaveLength(0)

    // Confirm revoke -> exactly one API call
    await wrapper.find(`[data-testid="user-revoke-sessions-${sampleUser.email}"]`).trigger('click')
    expect(mutatingCalls).toHaveLength(0)
    await wrapper
      .find(`[data-testid="user-confirm-revoke-sessions-${sampleUser.email}"]`)
      .trigger('click')
    await flushPromises()
    expect(mutatingCalls).toEqual([`DELETE /api/v1/admin/users/${sampleUser.id}/sessions`])

    // Cancel reset -> no new call; confirm reset -> exactly one new call
    await wrapper.find(`[data-testid="user-reset-passkeys-${sampleUser.email}"]`).trigger('click')
    await wrapper
      .find(`[data-testid="user-cancel-reset-passkeys-${sampleUser.email}"]`)
      .trigger('click')
    expect(mutatingCalls).toHaveLength(1)

    await wrapper.find(`[data-testid="user-reset-passkeys-${sampleUser.email}"]`).trigger('click')
    await wrapper
      .find(`[data-testid="user-confirm-reset-passkeys-${sampleUser.email}"]`)
      .trigger('click')
    await flushPromises()
    expect(mutatingCalls).toEqual([
      `DELETE /api/v1/admin/users/${sampleUser.id}/sessions`,
      `DELETE /api/v1/admin/users/${sampleUser.id}/passkeys`,
    ])
  })
})
