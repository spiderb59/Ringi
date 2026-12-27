import { describe, expect, it } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'
import { createAppRouter } from '../router'
import {
  landingRoute,
  loginRedirectLocation,
  postLoginLocation,
  sanitizeRedirect,
} from '../router/navigation'
import { useAuthStore } from '../stores/auth'
import { clearToasts, useToast } from '../composables/useToast'

describe('navigation helpers (P9)', () => {
  it('accepts safe internal paths and rejects open-redirect vectors', () => {
    expect(sanitizeRedirect('/admin/departments')).toBe('/admin/departments')
    expect(sanitizeRedirect('/admin/users?limit=10')).toBe('/admin/users?limit=10')

    expect(sanitizeRedirect('//evil.com')).toBeNull()
    expect(sanitizeRedirect('https://evil.com/path')).toBeNull()
    expect(sanitizeRedirect('/\\evil.com')).toBeNull()
    expect(sanitizeRedirect('/login')).toBeNull()
    expect(sanitizeRedirect('/login/2fa')).toBeNull()
    expect(sanitizeRedirect('/login?redirect=/admin/users')).toBeNull()
    expect(sanitizeRedirect('')).toBeNull()
    expect(sanitizeRedirect(undefined)).toBeNull()
  })

  it('computes role-aware landing routes', () => {
    expect(landingRoute({ permissions: ['departments:manage', 'users:manage'] })).toEqual({
      name: 'admin-departments',
    })
    expect(landingRoute({ permissions: ['users:manage'] })).toEqual({
      name: 'admin-users',
    })
    expect(landingRoute({ permissions: ['rbac:manage'] })).toEqual({
      name: 'admin-roles',
    })
    expect(landingRoute({ permissions: ['requests:create'] })).toEqual({
      name: 'account-security',
    })
    expect(landingRoute(null)).toEqual({ name: 'account-security' })
  })

  it('preserves safe redirect through loginRedirectLocation and postLoginLocation', () => {
    expect(loginRedirectLocation({ fullPath: '/admin/roles' })).toEqual({
      name: 'login',
      query: { redirect: '/admin/roles' },
    })
    expect(loginRedirectLocation({ fullPath: '/' })).toEqual({ name: 'login' })
    expect(loginRedirectLocation({ fullPath: '//evil.com' })).toEqual({ name: 'login' })

    expect(postLoginLocation('/admin/users', { permissions: ['requests:create'] })).toBe(
      '/admin/users',
    )
    expect(postLoginLocation('//evil.com', { permissions: ['departments:manage'] })).toEqual({
      name: 'admin-departments',
    })
  })
})

describe('router navigation guards (P9)', () => {
  it('preserves deep link across anonymous -> preauth -> authenticated', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const auth = useAuthStore()
    auth.initialized = true
    auth.phase = 'anonymous'

    const router = createAppRouter(createMemoryHistory())
    await router.push('/admin/departments')
    expect(router.currentRoute.value.name).toBe('login')
    expect(router.currentRoute.value.query.redirect).toBe('/admin/departments')

    auth.phase = 'preauth'
    await router.push('/admin/departments')
    expect(router.currentRoute.value.name).toBe('two-factor')
    expect(router.currentRoute.value.query.redirect).toBe('/admin/departments')

    auth.phase = 'authenticated'
    auth.user = {
      id: 'u1',
      email: 'admin@qa.local',
      display_name_ja: '管理者',
      display_name_en: 'Admin',
      department_id: 'd1',
      department_code: 'QA',
      department_name_ja: 'QA部門',
      department_name_en: 'QA',
      department_tier: 'department_head',
      is_finance_approver: false,
      locale: 'ja',
      roles: ['admin'],
      permissions: ['departments:manage'],
      auth_method: 'email_otp',
      passkey_count: 0,
      csrf_token: 'csrf',
    }
    await router.push(postLoginLocation(router.currentRoute.value.query.redirect, auth.user))
    expect(router.currentRoute.value.fullPath).toBe('/admin/departments')
  })

  it('redirects unauthorized users to landing route with localized denied toast', async () => {
    clearToasts()
    const pinia = createPinia()
    setActivePinia(pinia)
    const auth = useAuthStore()
    auth.initialized = true
    auth.phase = 'authenticated'
    auth.user = {
      id: 'u2',
      email: 'user@qa.local',
      display_name_ja: '一般',
      display_name_en: 'User',
      department_id: 'd1',
      department_code: 'QA',
      department_name_ja: 'QA部門',
      department_name_en: 'QA',
      department_tier: 'employee',
      is_finance_approver: false,
      locale: 'en',
      roles: ['applicant'],
      permissions: ['requests:create'],
      auth_method: 'email_otp',
      passkey_count: 0,
      csrf_token: 'csrf',
    }

    const router = createAppRouter(createMemoryHistory())
    await router.push('/admin/departments')
    expect(router.currentRoute.value.name).toBe('account-security')
    expect(useToast().toasts.value.some((toast) => toast.kind === 'error')).toBe(true)
  })
})
