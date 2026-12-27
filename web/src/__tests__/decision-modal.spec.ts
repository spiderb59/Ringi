import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { i18n } from '../i18n'
import DecisionModal from '../components/ui/DecisionModal.vue'
import StatusBadge from '../components/ui/StatusBadge.vue'

describe('StatusBadge', () => {
  it('renders distinct non-colour glyphs for every workflow status', () => {
    const statuses = [
      'draft',
      'in_review',
      'returned',
      'approved',
      'rejected',
      'withdrawn',
    ] as const
    const glyphs = new Set<string>()
    for (const st of statuses) {
      const w = mount(StatusBadge, {
        props: { status: st },
        global: { plugins: [i18n] },
      })
      const g = w.find('.glyph').text()
      expect(g.length).toBeGreaterThan(0)
      glyphs.add(g)
    }
    expect(glyphs.size).toBe(statuses.length)
  })
})

describe('DecisionModal', () => {
  it('blocks return/reject/withdraw below 10 trimmed UTF-8 runes and allows >= 10 Japanese runes', async () => {
    const w = mount(DecisionModal, {
      props: { open: true, action: 'return', title: 'Cloud Server' },
      global: { plugins: [i18n] },
    })
    const btn = w.get('[data-testid="decision-confirm-btn"]')
    const input = w.get('[data-testid="decision-comment-input"]')

    expect((btn.element as HTMLButtonElement).disabled).toBe(true)
    await input.setValue('  あいうえおかきくけ  ')
    expect((btn.element as HTMLButtonElement).disabled).toBe(true)

    await input.setValue('  見積明細を追記してください  ')
    expect((btn.element as HTMLButtonElement).disabled).toBe(false)

    await w.get('form').trigger('submit')
    expect(w.emitted('confirm')).toEqual([['見積明細を追記してください']])
  })

  it('allows approve with empty comment', async () => {
    const w = mount(DecisionModal, {
      props: { open: true, action: 'approve', title: 'Cloud Server' },
      global: { plugins: [i18n] },
    })
    const btn = w.get('[data-testid="decision-confirm-btn"]')
    expect((btn.element as HTMLButtonElement).disabled).toBe(false)
    await w.get('form').trigger('submit')
    expect(w.emitted('confirm')).toEqual([['']])
  })
})
