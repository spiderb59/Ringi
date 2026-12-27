import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  createApiClient,
  type AdminDepartmentDetail,
  type AdminUserDetail,
  type AuthMeResponse,
  type RoleDetail,
} from '../api/client'
import { i18n } from '../i18n'
import { createAppRouter } from '../router'
import { configureAuthStoreApiClient, useAuthStore } from '../stores/auth'
import DepartmentsView from '../views/admin/DepartmentsView.vue'
import DepartmentEditView from '../views/admin/DepartmentEditView.vue'
import TierLabelsView from '../views/admin/TierLabelsView.vue'
import RolesView from '../views/admin/RolesView.vue'
import RoleEditView from '../views/admin/RoleEditView.vue'
import UsersView from '../views/admin/UsersView.vue'
import { clearToasts, useToast } from '../composables/useToast'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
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

const applicantProfile: AuthMeResponse = {
  ...adminProfile,
  id: '00000000-0000-4000-8000-000000000002',
  email: 'staff@ringi.local',
  roles: ['applicant'],
  permissions: [],
}

const sampleDept: AdminDepartmentDetail = {
  id: '00000000-0000-4000-8000-000000000010',
  code: 'HQ',
  name_ja: '本社',
  name_en: 'Headquarters',
  is_active: true,
  member_count: 2,
  department_heads: [],
  created_at: '2026-12-01T00:00:00Z',
  updated_at: '2026-12-01T00:00:00Z',
}

const sampleUser: AdminUserDetail = {
  id: '00000000-0000-4000-8000-000000000020',
  email: 'alice@ringi.local',
  display_name_ja: '山田 アリス',
  display_name_en: 'Alice Yamada',
  department_id: sampleDept.id,
  department_tier: 'employee',
  is_finance_approver: false,
  locale: 'en',
  is_active: true,
  roles: ['applicant'],
  passkey_count: 1,
  manageable: true,
  created_at: '2026-12-01T00:00:00Z',
  updated_at: '2026-12-01T00:00:00Z',
}

const sampleRoles: RoleDetail[] = [
  {
    id: '00000000-0000-4000-8000-000000000030',
    code: 'admin',
    name_ja: 'システム管理者',
    name_en: 'System Admin',
    description_ja: '組込管理者',
    description_en: 'Built-in admin',
    is_system: true,
    permissions: ['departments:manage', 'users:manage', 'rbac:manage'],
    user_count: 1,
    created_at: '2026-12-01T00:00:00Z',
    updated_at: '2026-12-01T00:00:00Z',
  },
  {
    id: '00000000-0000-4000-8000-000000000031',
    code: 'custom_auditor',
    name_ja: '監査閲覧',
    name_en: 'Audit Viewer',
    description_ja: '',
    description_en: '',
    is_system: false,
    permissions: ['audit:read'],
    user_count: 0,
    created_at: '2026-12-01T00:00:00Z',
    updated_at: '2026-12-01T00:00:00Z',
  },
]

describe('U2-C10 admin RBAC views and route guards', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    i18n.global.locale.value = 'en'
  })

  it('redirects authenticated users without admin permissions away from /admin/*', async () => {
    const fetchMock = vi.fn(async () => jsonResponse(applicantProfile))
    configureAuthStoreApiClient(createApiClient({ fetchImpl: fetchMock as typeof fetch }))

    const router = createAppRouter(createMemoryHistory())
    await router.push('/admin/departments')
    await router.isReady()
    expect(router.currentRoute.value.name).toBe('account-security')

    await router.push('/admin/users')
    expect(router.currentRoute.value.name).toBe('account-security')

    await router.push('/admin/roles')
    expect(router.currentRoute.value.name).toBe('account-security')
  })

  it('allows admins into /admin/departments, /admin/users, and /admin/roles', async () => {
    const fetchMock = vi.fn(async () => jsonResponse(adminProfile))
    configureAuthStoreApiClient(createApiClient({ fetchImpl: fetchMock as typeof fetch }))

    const router = createAppRouter(createMemoryHistory())
    await router.push('/admin/departments')
    await router.isReady()
    expect(router.currentRoute.value.name).toBe('admin-departments')

    await router.push('/admin/users')
    expect(router.currentRoute.value.name).toBe('admin-users')

    await router.push('/admin/roles')
    expect(router.currentRoute.value.name).toBe('admin-roles')
  })

  it('lists departments, creates a department, saves tier labels, and shows delete conflict error', async () => {
    const calls: Array<{ method: string; url: string; body?: unknown }> = []
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = (init?.method ?? 'GET').toUpperCase()
      const body = init?.body ? JSON.parse(String(init.body)) : undefined
      calls.push({ method, url, body })

      if (url.startsWith('/api/v1/admin/departments') && method === 'GET') {
        return jsonResponse({ departments: [sampleDept], total: 1, limit: 20, offset: 0 })
      }
      if (url.startsWith('/api/v1/users/directory')) {
        return jsonResponse({ users: [], total: 0, limit: 100, offset: 0 })
      }
      if (url === '/api/v1/tier-labels' && method === 'GET') {
        return jsonResponse({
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
        })
      }
      if (url === '/api/v1/admin/departments' && method === 'POST') {
        return jsonResponse({ ...sampleDept, id: 'dept-new', code: body.code }, 201)
      }
      if (url === '/api/v1/admin/tier-labels' && method === 'PUT') {
        return jsonResponse({
          version: (body.version ?? 1) + 1,
          employee: {
            label: {
              ja: body.employee?.ja || '一般社員',
              en: body.employee?.en || 'Employee',
            },
            default: { ja: '一般社員', en: 'Employee' },
            overridden: Boolean(body.employee?.ja || body.employee?.en),
          },
          manager: {
            label: {
              ja: body.manager?.ja || '課長',
              en: body.manager?.en || 'Manager',
            },
            default: { ja: '課長', en: 'Manager' },
            overridden: Boolean(body.manager?.ja || body.manager?.en),
          },
          department_head: {
            label: {
              ja: body.department_head?.ja || '部長',
              en: body.department_head?.en || 'Department Head',
            },
            default: { ja: '部長', en: 'Department Head' },
            overridden: Boolean(body.department_head?.ja || body.department_head?.en),
          },
        })
      }
      if (url === `/api/v1/admin/departments/${sampleDept.id}` && method === 'DELETE') {
        return jsonResponse(
          {
            error: {
              code: 'conflict',
              reason: 'department_in_use',
              message: 'department still has members',
            },
          },
          409,
        )
      }
      return jsonResponse({}, 404)
    })

    clearToasts()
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
    await router.push('/admin/departments')
    await router.isReady()

    const listWrapper = mount(DepartmentsView, { global: { plugins: [pinia, router, i18n] } })
    await flushPromises()
    expect(listWrapper.find('[data-testid="dept-row-HQ"]').exists()).toBe(true)
    expect(listWrapper.find('[data-testid="pagination-bar"]').exists()).toBe(true)

    await listWrapper.find('[data-testid="dept-delete-HQ"]').trigger('click')
    await listWrapper.find('[data-testid="dept-confirm-delete-HQ"]').trigger('click')
    await flushPromises()
    expect(
      useToast().toasts.value.some(
        (toast) =>
          toast.message.includes('cannot be deleted while users belong to it') &&
          !toast.message.includes('department still has members'),
      ),
    ).toBe(true)
    listWrapper.unmount()

    await router.push('/admin/departments/new')
    const editWrapper = mount(DepartmentEditView, { global: { plugins: [pinia, router, i18n] } })
    await flushPromises()
    await editWrapper.find('[data-testid="dept-input-code"]').setValue('ENG')
    await editWrapper.find('[data-testid="dept-input-name-ja"]').setValue('開発部')
    await editWrapper.find('[data-testid="dept-input-name-en"]').setValue('Engineering')
    await editWrapper.find('[data-testid="department-form"]').trigger('submit')
    await flushPromises()
    expect(calls.some((c) => c.method === 'POST' && c.url === '/api/v1/admin/departments')).toBe(
      true,
    )
    editWrapper.unmount()

    await router.push('/admin/departments/tier-labels')
    const tierWrapper = mount(TierLabelsView, { global: { plugins: [pinia, router, i18n] } })
    await flushPromises()
    await tierWrapper.find('[data-testid="tier-input-manager-en"]').setValue('Team Lead')
    await tierWrapper.find('[data-testid="tier-labels-form"]').trigger('submit')
    await flushPromises()
    expect(calls.some((c) => c.method === 'PUT' && c.url === '/api/v1/admin/tier-labels')).toBe(
      true,
    )
    tierWrapper.unmount()
  })

  it('lists users, revokes sessions, resets passkeys, and deactivates with confirmation', async () => {
    const calls: string[] = []
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = (init?.method ?? 'GET').toUpperCase()
      calls.push(`${method} ${url}`)

      if (url.startsWith('/api/v1/admin/departments') && method === 'GET') {
        return jsonResponse({ departments: [sampleDept], total: 1, limit: 100, offset: 0 })
      }
      if (url.startsWith('/api/v1/admin/rbac/roles') && method === 'GET') {
        return jsonResponse({
          roles: sampleRoles,
          total: sampleRoles.length,
          limit: 100,
          offset: 0,
        })
      }
      if (url.startsWith('/api/v1/admin/users') && method === 'GET') {
        return jsonResponse({ users: [sampleUser], total: 1, limit: 20, offset: 0 })
      }
      if (url.endsWith('/sessions') && method === 'DELETE') {
        return jsonResponse({ revoked_count: 2 })
      }
      if (url.endsWith('/passkeys') && method === 'DELETE') {
        return jsonResponse({ revoked_count: 1 })
      }
      if (url === `/api/v1/admin/users/${sampleUser.id}` && method === 'DELETE') {
        return jsonResponse(undefined, 204)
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

    const wrapper = mount(UsersView, { global: { plugins: [pinia, router, i18n] } })
    await flushPromises()

    expect(wrapper.find(`[data-testid="user-row-${sampleUser.email}"]`).exists()).toBe(true)
    expect(wrapper.find('[data-testid="pagination-bar"]').exists()).toBe(true)

    await wrapper.find(`[data-testid="user-actions-${sampleUser.email}"]`).trigger('click')
    await wrapper.find(`[data-testid="user-revoke-sessions-${sampleUser.email}"]`).trigger('click')
    await wrapper
      .find(`[data-testid="user-confirm-revoke-sessions-${sampleUser.email}"]`)
      .trigger('click')
    await flushPromises()
    expect(calls).toContain(`DELETE /api/v1/admin/users/${sampleUser.id}/sessions`)

    await wrapper.find(`[data-testid="user-actions-${sampleUser.email}"]`).trigger('click')
    await wrapper.find(`[data-testid="user-reset-passkeys-${sampleUser.email}"]`).trigger('click')
    await wrapper
      .find(`[data-testid="user-confirm-reset-passkeys-${sampleUser.email}"]`)
      .trigger('click')
    await flushPromises()
    expect(calls).toContain(`DELETE /api/v1/admin/users/${sampleUser.id}/passkeys`)

    await wrapper.find(`[data-testid="user-actions-${sampleUser.email}"]`).trigger('click')
    await wrapper.find(`[data-testid="user-deactivate-${sampleUser.email}"]`).trigger('click')
    await wrapper
      .find(`[data-testid="user-confirm-deactivate-${sampleUser.email}"]`)
      .trigger('click')
    await flushPromises()
    expect(calls).toContain(`DELETE /api/v1/admin/users/${sampleUser.id}`)
  })

  it('protects system roles from delete and creates a custom role with permissions', async () => {
    const calls: Array<{ method: string; url: string; body?: unknown }> = []
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      const method = (init?.method ?? 'GET').toUpperCase()
      const body = init?.body ? JSON.parse(String(init.body)) : undefined
      calls.push({ method, url, body })

      if (url.startsWith('/api/v1/admin/rbac/roles') && method === 'GET') {
        return jsonResponse({ roles: sampleRoles, total: sampleRoles.length, limit: 20, offset: 0 })
      }
      if (url === '/api/v1/admin/rbac/permissions') {
        return jsonResponse({
          permissions: [
            { code: 'audit:read', description_ja: '監査閲覧', description_en: 'Read audit log' },
          ],
        })
      }
      if (url === '/api/v1/admin/rbac/roles' && method === 'POST') {
        return jsonResponse({ ...sampleRoles[1], id: 'role-new', code: body.code }, 201)
      }
      if (url === `/api/v1/admin/rbac/roles/${sampleRoles[1].id}` && method === 'DELETE') {
        return jsonResponse(undefined, 204)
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
    await router.push('/admin/roles')
    await router.isReady()

    const listWrapper = mount(RolesView, { global: { plugins: [pinia, router, i18n] } })
    await flushPromises()
    expect(listWrapper.find('[data-testid="role-delete-admin"]').exists()).toBe(false)
    expect(listWrapper.find('[data-testid="role-delete-custom_auditor"]').exists()).toBe(true)
    expect(listWrapper.find('[data-testid="pagination-bar"]').exists()).toBe(true)

    await listWrapper.find('[data-testid="role-delete-custom_auditor"]').trigger('click')
    await listWrapper.find('[data-testid="role-confirm-delete-custom_auditor"]').trigger('click')
    await flushPromises()
    expect(
      calls.some(
        (c) => c.method === 'DELETE' && c.url === `/api/v1/admin/rbac/roles/${sampleRoles[1].id}`,
      ),
    ).toBe(true)
    listWrapper.unmount()

    await router.push('/admin/roles/new')
    const editWrapper = mount(RoleEditView, { global: { plugins: [pinia, router, i18n] } })
    await flushPromises()
    expect(editWrapper.find('[data-testid="role-permission-matrix"]').exists()).toBe(true)
    expect(editWrapper.find('[data-testid="role-perm-group-audit"]').exists()).toBe(true)

    await editWrapper.find('[data-testid="role-input-code"]').setValue('ops_reader')
    await editWrapper.find('[data-testid="role-input-name-ja"]').setValue('運用閲覧')
    await editWrapper.find('[data-testid="role-input-name-en"]').setValue('Ops Reader')
    await editWrapper.find('[data-testid="role-perm-audit:read"]').setValue(true)
    expect(editWrapper.find('[data-testid="role-selected-count"]').text()).toContain('1')
    await editWrapper.find('[data-testid="role-form"]').trigger('submit')
    await flushPromises()
    expect(calls.some((c) => c.method === 'POST' && c.url === '/api/v1/admin/rbac/roles')).toBe(
      true,
    )
    editWrapper.unmount()
  })
})
