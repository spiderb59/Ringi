import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { i18n } from '../i18n'
import NotificationDrawer from '../components/ui/NotificationDrawer.vue'

describe('NotificationDrawer', () => {
  it('renders unread count, emits markRead and markAllRead', async () => {
    const w = mount(NotificationDrawer, {
      props: {
        open: true,
        unreadCount: 1,
        items: [
          {
            id: 'n-1',
            user_id: 'u-1',
            event_type: 'delegation.created',
            title_ja: '代理承認が設定されました',
            title_en: 'Proxy approval assigned',
            body_ja: 'テスト通知',
            body_en: 'Test notification',
            created_at: '2026-12-27T12:00:00Z',
          },
        ],
      },
      global: { plugins: [i18n] },
    })

    expect(w.get('[data-testid="notification-unread-badge"]').text()).toBe('1')
    await w.get('[data-testid="notification-read-n-1"]').trigger('click')
    expect(w.emitted('markRead')).toEqual([['n-1']])

    await w.get('[data-testid="notification-mark-all-btn"]').trigger('click')
    expect(w.emitted('markAllRead')).toHaveLength(1)
  })

  it('renders empty state when no notifications', () => {
    const w = mount(NotificationDrawer, {
      props: { open: true, unreadCount: 0, items: [] },
      global: { plugins: [i18n] },
    })
    expect(w.find('[data-testid="notification-empty"]').exists()).toBe(true)
    expect(w.find('[data-testid="notification-mark-all-btn"]').exists()).toBe(false)
  })
})
