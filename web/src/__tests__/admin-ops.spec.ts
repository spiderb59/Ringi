import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { i18n } from '../i18n'
import { setActiveApiClient, type ApiClient } from '../api/client'
import OpsDashboardView from '../views/admin/OpsDashboardView.vue'
import AuditExplorerView from '../views/admin/AuditExplorerView.vue'
import DesignDocsView from '../views/admin/DesignDocsView.vue'

describe('Unit 7 admin ops & docs views', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('renders ops summary metrics and triggers reminder sweep', async () => {
    const sweep = vi.fn().mockResolvedValue({ dispatched: 2 })
    setActiveApiClient({
      getOpsSummary: vi.fn().mockResolvedValue({
        in_review_requests: 5,
        stale_steps: 2,
        departments_missing_leaders: 1,
        active_users: 12,
        audit_event_count: 99,
      }),
      triggerReminderSweep: sweep,
    } as unknown as ApiClient)

    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/admin', component: OpsDashboardView },
        { path: '/admin/audit', component: { template: '<div />' } },
      ],
    })
    await router.push('/admin')
    await router.isReady()

    const w = mount(OpsDashboardView, { global: { plugins: [i18n, router] } })
    await flushPromises()
    expect(w.text()).toContain('99')
    await w.get('[data-testid="ops-sweep-btn"]').trigger('click')
    await flushPromises()
    expect(sweep).toHaveBeenCalledTimes(1)
  })

  it('switches language and renders formatted Markdown in embedded docs viewer', async () => {
    const listAdminDocs = vi
      .fn()
      .mockImplementation(async (lang: 'en' | 'jp') => ({ docs: [{ lang, path: 'README.md' }] }))
    const getAdminDocContent = vi
      .fn()
      .mockImplementation(async (lang: 'en' | 'jp', path: string) => ({
        lang,
        path,
        content:
          lang === 'jp'
            ? '# 日本語'
            : '---\nscreen_id: TEST\n---\n# English\n\n| Col |\n| --- |\n| Val |\n\n[bad](javascript:alert(1))\n\n<script>alert(1)</script>',
      }))
    setActiveApiClient({ listAdminDocs, getAdminDocContent } as unknown as ApiClient)

    const w = mount(DesignDocsView, { global: { plugins: [i18n] } })
    await flushPromises()
    await w.get('[data-testid="docs-lang-en"]').trigger('click')
    await flushPromises()
    const content = w.get('[data-testid="docs-content"]')
    expect(content.get('h1').text()).toBe('English')
    expect(content.get('table td').text()).toBe('Val')
    expect(content.html()).not.toContain('<script')
    expect(content.html()).not.toContain('javascript:')
    expect(content.text()).not.toContain('screen_id: TEST')
  })

  it('paginates audit explorer via PaginationBar update:page event', async () => {
    const listAuditEvents = vi.fn().mockResolvedValue({
      events: [
        {
          public_id: '00000000-0000-4000-8000-000000000099',
          event_type: 'request.submitted',
          actor_kind: 'user',
          entity_type: 'request',
          occurred_at: '2026-12-28T00:00:00Z',
        },
      ],
      total: 45,
      limit: 20,
      offset: 0,
    })
    setActiveApiClient({ listAuditEvents } as unknown as ApiClient)

    const w = mount(AuditExplorerView, { global: { plugins: [i18n] } })
    await flushPromises()
    expect(listAuditEvents).toHaveBeenLastCalledWith({
      event_type: undefined,
      limit: 20,
      offset: 0,
    })

    await w.get('[data-testid="pagination-next"]').trigger('click')
    await flushPromises()
    expect(listAuditEvents).toHaveBeenLastCalledWith({
      event_type: undefined,
      limit: 20,
      offset: 20,
    })
  })
})
