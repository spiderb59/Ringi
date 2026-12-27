import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  setActiveApiClient,
  type ApiClient,
  type RequestTypeDetail,
} from '../api/client'
import { i18n } from '../i18n'
import { createAppRouter } from '../router'
import { useAuthStore } from '../stores/auth'
import ChainBuilderView from '../views/admin/ChainBuilderView.vue'
import RequestTypesView from '../views/admin/RequestTypesView.vue'

const sampleType: RequestTypeDetail = {
  id: '11111111-1111-4111-8111-111111111111',
  code: 'EXPENSE',
  name_ja: '経費申請',
  name_en: 'Expense Request',
  description_ja: '説明',
  description_en: 'Desc',
  amount_policy: 'required',
  field_defs: [],
  is_active: true,
  step_count: 1,
  created_at: '2026-12-27T00:00:00Z',
  updated_at: '2026-12-27T00:00:00Z',
  steps: [
    {
      id: '22222222-2222-4222-8222-222222222222',
      request_type_id: '11111111-1111-4111-8111-111111111111',
      position: 1,
      name_ja: '課長承認',
      name_en: 'Chief Approval',
      target_kind: 'role',
      target_role: 'applicant_section_chief',
      min_amount_yen: null,
      created_at: '2026-12-27T00:00:00Z',
      updated_at: '2026-12-27T00:00:00Z',
    },
  ],
}

describe('Admin Request Types and Chain Builder', () => {
  beforeEach(() => {
    i18n.global.locale.value = 'en'
  })

  it('lists request types and deletes after modal confirmation', async () => {
    const deleteRequestType = vi.fn().mockResolvedValue(undefined)
    const listAdminRequestTypes = vi.fn().mockResolvedValue({
      request_types: [sampleType],
      total: 1,
      limit: 20,
      offset: 0,
    })
    setActiveApiClient({
      listAdminRequestTypes,
      deleteRequestType,
    } as unknown as ApiClient)

    const pinia = createPinia()
    setActivePinia(pinia)
    const auth = useAuthStore()
    auth.$patch({
      phase: 'authenticated',
      initialized: true,
      csrfToken: 'csrf-test',
      user: {
        id: 'u-1',
        email: 'admin@qa.local',
        display_name_ja: '管理者',
        display_name_en: 'Admin',
        department_id: 'd-1',
        department_code: 'QA',
        department_name_ja: 'QA部門',
        department_name_en: 'QA',
        department_tier: 'department_head',
        locale: 'en',
        is_finance_approver: false,
        auth_method: 'email_otp',
        roles: ['admin'],
        permissions: ['catalog:manage'],
        csrf_token: 'csrf-test',
      },
    })
    const router = createAppRouter(createMemoryHistory())
    await router.push('/admin/request-types')
    await router.isReady()

    const wrapper = mount(RequestTypesView, {
      global: { plugins: [pinia, i18n, router] },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="request-type-row-EXPENSE"]').exists()).toBe(true)
    await wrapper.find('[data-testid="request-type-delete-EXPENSE"]').trigger('click')
    expect(deleteRequestType).not.toHaveBeenCalled()

    await wrapper.find('[data-testid="request-type-confirm-delete"]').trigger('click')
    await flushPromises()
    expect(deleteRequestType).toHaveBeenCalledWith(sampleType.id)
  })

  it('adds a threshold step and saves the ordered chain', async () => {
    const replaceRequestTypeSteps = vi.fn().mockResolvedValue({ steps: sampleType.steps })
    setActiveApiClient({
      getAdminRequestType: vi.fn().mockResolvedValue(sampleType),
      listUserDirectory: vi.fn().mockResolvedValue({ users: [], total: 0, limit: 100, offset: 0 }),
      replaceRequestTypeSteps,
    } as unknown as ApiClient)

    const pinia = createPinia()
    setActivePinia(pinia)
    const auth = useAuthStore()
    auth.$patch({
      phase: 'authenticated',
      initialized: true,
      csrfToken: 'csrf-test',
      user: {
        id: 'u-1',
        email: 'admin@qa.local',
        display_name_ja: '管理者',
        display_name_en: 'Admin',
        department_id: 'd-1',
        department_code: 'QA',
        department_name_ja: 'QA部門',
        department_name_en: 'QA',
        department_tier: 'department_head',
        locale: 'en',
        is_finance_approver: false,
        auth_method: 'email_otp',
        roles: ['admin'],
        permissions: ['catalog:manage'],
        csrf_token: 'csrf-test',
      },
    })
    const router = createAppRouter(createMemoryHistory())
    await router.push(`/admin/request-types/${sampleType.id}/chain`)
    await router.isReady()

    const wrapper = mount(ChainBuilderView, {
      global: { plugins: [pinia, i18n, router] },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="chain-step-row-0"]').exists()).toBe(true)
    await wrapper.find('[data-testid="chain-add-step"]').trigger('click')
    await wrapper.find('[data-testid="chain-step-name-ja-1"]').setValue('部長承認')
    await wrapper.find('[data-testid="chain-step-name-en-1"]').setValue('Head Approval')
    await wrapper.find('[data-testid="chain-step-role-1"]').setValue('applicant_department_head')
    await wrapper.find('[data-testid="chain-step-min-yen-1"]').setValue('100000')
    await wrapper.find('[data-testid="chain-builder-form"]').trigger('submit')
    await flushPromises()

    expect(replaceRequestTypeSteps).toHaveBeenCalledWith(sampleType.id, {
      steps: [
        {
          name_ja: '課長承認',
          name_en: 'Chief Approval',
          target_kind: 'role',
          target_user_id: null,
          target_role: 'applicant_section_chief',
          min_amount_yen: null,
        },
        {
          name_ja: '部長承認',
          name_en: 'Head Approval',
          target_kind: 'role',
          target_user_id: null,
          target_role: 'applicant_department_head',
          min_amount_yen: 100000,
        },
      ],
    })
  })
})
