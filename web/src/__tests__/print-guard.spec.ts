import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { i18n } from '../i18n'
import { ApiClientError, setActiveApiClient, type ApiClient } from '../api/client'
import RequestPrintView from '../views/RequestPrintView.vue'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/requests/:id', component: { template: '<div />' } },
      { path: '/requests/:id/print', component: RequestPrintView },
    ],
  })
}

describe('RequestPrintView decided-only guard', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('shows guard panel when request is undecided (409)', async () => {
    setActiveApiClient({
      getRequestPrint: vi
        .fn()
        .mockRejectedValue(new ApiClientError(409, 'conflict', 'not decided', [])),
    } as unknown as ApiClient)

    const router = makeRouter()
    await router.push('/requests/r-1/print')
    await router.isReady()

    const w = mount(RequestPrintView, { global: { plugins: [i18n, router] } })
    await flushPromises()
    expect(w.find('[data-testid="print-undecided-guard"]').exists()).toBe(true)
    expect(w.find('[data-testid="print-sheet"]').exists()).toBe(false)
  })

  it('renders print sheet for decided request', async () => {
    setActiveApiClient({
      getRequestPrint: vi.fn().mockResolvedValue({
        id: 'r-2',
        request_number: 42,
        request_type_id: 'rt-1',
        applicant_id: 'u-1',
        department_id: 'd-1',
        title: 'Approved Laptop',
        amount_yen: 180000,
        details: 'Workstation upgrade',
        field_values: {},
        status: 'approved',
        cycle: 1,
        decided_at: '2026-12-27T10:00:00Z',
        created_at: '2026-12-27T08:00:00Z',
        updated_at: '2026-12-27T10:00:00Z',
        steps: [
          {
            id: 's-1',
            request_id: 'r-2',
            cycle: 1,
            position: 1,
            name_ja: '部長承認',
            name_en: 'Head Approval',
            target_kind: 'role',
            assignee_user_id: 'u-2',
            status: 'approved',
            decided_at: '2026-12-27T10:00:00Z',
            created_at: '2026-12-27T08:00:00Z',
            updated_at: '2026-12-27T10:00:00Z',
          },
        ],
        watchers: [],
        comments: [],
      }),
    } as unknown as ApiClient)

    const router = makeRouter()
    await router.push('/requests/r-2/print')
    await router.isReady()

    const w = mount(RequestPrintView, { global: { plugins: [i18n, router] } })
    await flushPromises()
    expect(w.find('[data-testid="print-sheet"]').exists()).toBe(true)
    expect(w.find('[data-testid="print-undecided-guard"]').exists()).toBe(false)
    expect(w.text()).toContain('Approved Laptop')
  })
})
