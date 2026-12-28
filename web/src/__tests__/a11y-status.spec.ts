import fs from 'node:fs'
import path from 'node:path'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import DepartmentTable from '../components/admin/departments/DepartmentTable.vue'
import RequestTypeTable from '../components/admin/request-types/RequestTypeTable.vue'
import UserTable from '../components/admin/users/UserTable.vue'
import DecisionModal from '../components/ui/DecisionModal.vue'
import NotificationDrawer from '../components/ui/NotificationDrawer.vue'
import StatusBadge, { type WorkflowStatus } from '../components/ui/StatusBadge.vue'
import ToastRegion from '../components/ui/ToastRegion.vue'
import { useToast } from '../composables/useToast'
import { i18n } from '../i18n'

function parseCssVars(css: string): Map<string, string> {
  const vars = new Map<string, string>()
  for (const match of css.matchAll(/(--[a-z0-9-]+)\s*:\s*([^;]+);/gi)) {
    const name = match[1]
    const value = match[2]?.trim()
    if (name && value) vars.set(name, value)
  }
  return vars
}

function resolveColorHex(vars: Map<string, string>, token: string, depth = 0): string {
  if (depth > 8) throw new Error(`cyclic CSS var resolution for ${token}`)
  const raw = vars.get(token)
  if (!raw) throw new Error(`missing CSS token ${token}`)
  const varMatch = raw.match(/^var\((--[a-z0-9-]+)\)$/i)
  if (varMatch?.[1]) {
    return resolveColorHex(vars, varMatch[1], depth + 1)
  }
  return raw
}

function relativeLuminance(hex: string): number {
  const clean = hex.replace('#', '')
  if (clean.length !== 6) throw new Error(`expected 6-digit hex color, got ${hex}`)
  const channels = [0, 2, 4].map((offset) => {
    const c = Number.parseInt(clean.slice(offset, offset + 2), 16) / 255
    return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4)
  })
  return 0.2126 * (channels[0] ?? 0) + 0.7152 * (channels[1] ?? 0) + 0.0722 * (channels[2] ?? 0)
}

function contrastRatio(fgHex: string, bgHex: string): number {
  const l1 = relativeLuminance(fgHex)
  const l2 = relativeLuminance(bgHex)
  const lighter = Math.max(l1, l2)
  const darker = Math.min(l1, l2)
  return (lighter + 0.05) / (darker + 0.05)
}

describe('U8-C3 WCAG AA contrast, keyboard focus, and non-colour status badges', () => {
  afterEach(() => {
    useToast().clear()
    document.body.innerHTML = ''
  })

  it('renders both non-colour glyph (aria-hidden) and localized text for every StatusBadge status in JA and EN', () => {
    const statuses: readonly WorkflowStatus[] = [
      'draft',
      'in_review',
      'returned',
      'approved',
      'rejected',
      'withdrawn',
      'pending',
      'waiting',
      'active',
      'cancelled',
    ]

    for (const loc of ['ja', 'en'] as const) {
      i18n.global.locale.value = loc
      for (const status of statuses) {
        const w = mount(StatusBadge, {
          props: { status },
          global: { plugins: [i18n] },
        })
        const glyph = w.get('.glyph')
        expect(glyph.attributes('aria-hidden')).toBe('true')
        expect(glyph.text().trim().length).toBeGreaterThan(0)
        const text = w.text().replace(glyph.text(), '').trim()
        expect(text.length, `${loc} status.${status} must render visible label`).toBeGreaterThan(0)
        w.unmount()
      }
    }
  })

  it('renders non-colour glyphs and proper live regions for success and error toasts', async () => {
    const toast = useToast()
    const w = mount(ToastRegion, { global: { plugins: [i18n] } })
    toast.showSuccess('Saved cleanly')
    toast.showError('Action failed')
    await flushPromises()

    const ok = w.get('[data-testid="toast-success"]')
    expect(ok.attributes('role')).toBe('status')
    expect(ok.attributes('aria-live')).toBe('polite')
    expect(ok.get('.toast-glyph').attributes('aria-hidden')).toBe('true')
    expect(ok.get('.toast-glyph').text()).toBe('●')

    const err = w.get('[data-testid="toast-error"]')
    expect(err.attributes('role')).toBe('alert')
    expect(err.attributes('aria-live')).toBe('assertive')
    expect(err.get('.toast-glyph').attributes('aria-hidden')).toBe('true')
    expect(err.get('.toast-glyph').text()).toBe('▲')
    w.unmount()
  })

  it('renders non-colour glyphs alongside active/inactive status text in admin tables', () => {
    i18n.global.locale.value = 'en'

    const deptW = mount(DepartmentTable, {
      props: {
        departments: [
          {
            id: 'd-1',
            code: 'ENG',
            name_ja: '技術部',
            name_en: 'Engineering',
            is_active: true,
            member_count: 3,
            department_heads: [],
            created_at: '2026-12-01T00:00:00Z',
            updated_at: '2026-12-01T00:00:00Z',
          },
          {
            id: 'd-2',
            code: 'OLD',
            name_ja: '旧部署',
            name_en: 'Legacy',
            is_active: false,
            member_count: 0,
            department_heads: [],
            created_at: '2026-12-01T00:00:00Z',
            updated_at: '2026-12-01T00:00:00Z',
          },
        ],
        sort: 'code',
        deletingId: null,
        hasSearch: false,
      },
      global: { plugins: [i18n] },
    })
    const deptPills = deptW.findAll('.status-pill')
    expect(deptPills[0]?.get('.status-glyph').text()).toBe('●')
    expect(deptPills[0]?.text()).toContain('Active')
    expect(deptPills[1]?.get('.status-glyph').text()).toBe('○')
    expect(deptPills[1]?.text()).toContain('Inactive')
    deptW.unmount()

    const rtW = mount(RequestTypeTable, {
      props: {
        requestTypes: [
          {
            id: 'rt-1',
            code: 'EXPENSE',
            name_ja: '経費精算',
            name_en: 'Expense',
            description_ja: '',
            description_en: '',
            amount_policy: 'required',
            field_defs: [],
            is_active: false,
            step_count: 2,
            created_at: '2026-12-01T00:00:00Z',
            updated_at: '2026-12-01T00:00:00Z',
          },
        ],
        sort: 'code',
        deletingId: null,
        hasSearch: false,
      },
      global: { plugins: [i18n] },
    })
    expect(rtW.get('.status-pill .status-glyph').text()).toBe('○')
    expect(rtW.get('.status-pill').text()).toContain('Inactive')
    rtW.unmount()

    const userW = mount(UserTable, {
      props: {
        users: [
          {
            id: 'u-1',
            email: 'a@ringi.local',
            display_name_ja: '山田 太郎',
            display_name_en: 'Taro Yamada',
            department_id: 'd-1',
            department_tier: 'employee',
            is_finance_approver: false,
            locale: 'en',
            is_active: true,
            roles: ['applicant'],
            passkey_count: 0,
            manageable: true,
            created_at: '2026-12-01T00:00:00Z',
            updated_at: '2026-12-01T00:00:00Z',
          },
        ],
        departments: [],
        sort: 'email',
        busyUserId: null,
        canManageUsers: true,
        canManage2FA: true,
        hasFilters: false,
      },
      global: { plugins: [i18n] },
    })
    expect(userW.get('.status-pill .status-glyph').text()).toBe('●')
    expect(userW.get('.status-pill').text()).toContain('Active')
    userW.unmount()
  })

  it('meets WCAG 2.1 AA contrast (>= 4.5:1) for all semantic foreground/background pairs in tokens.css', () => {
    const tokensPath = path.resolve(__dirname, '..', 'styles', 'tokens.css')
    const vars = parseCssVars(fs.readFileSync(tokensPath, 'utf-8'))

    const pairs: Array<[string, string]> = [
      ['--color-text-primary', '--color-bg-surface'],
      ['--color-text-primary', '--color-bg-canvas'],
      ['--color-text-primary', '--color-bg-subtle'],
      ['--color-text-accent', '--color-bg-surface'],
      ['--color-text-accent', '--color-bg-canvas'],
      ['--color-text-accent', '--color-bg-subtle'],
      ['--color-text-muted', '--color-bg-surface'],
      ['--color-text-muted', '--color-bg-canvas'],
      ['--color-text-muted', '--color-bg-subtle'],
      ['--color-status-ok', '--color-bg-surface'],
      ['--color-status-ok', '--color-bg-subtle'],
      ['--color-status-alert', '--color-bg-surface'],
      ['--color-status-alert', '--color-bg-canvas'],
      ['--color-status-alert', '--color-bg-subtle'],
      ['--color-text-on-accent', '--button-primary-bg'],
      ['--qa-banner-fg', '--qa-banner-bg'],
    ]

    for (const [fgToken, bgToken] of pairs) {
      const fg = resolveColorHex(vars, fgToken)
      const bg = resolveColorHex(vars, bgToken)
      const ratio = contrastRatio(fg, bg)
      expect(
        ratio,
        `WCAG AA contrast failed for ${fgToken} (${fg}) on ${bgToken} (${bg}): ${ratio.toFixed(2)}:1`,
      ).toBeGreaterThanOrEqual(4.5)
    }
  })

  it('traps Tab/Shift+Tab focus inside DecisionModal and restores focus to trigger on close', async () => {
    const trigger = document.createElement('button')
    trigger.textContent = 'Open decision'
    document.body.appendChild(trigger)
    trigger.focus()
    expect(document.activeElement).toBe(trigger)

    const w = mount(DecisionModal, {
      attachTo: document.body,
      props: { open: false, action: 'approve', title: 'Server Purchase' },
      global: { plugins: [i18n] },
    })

    await w.setProps({ open: true })
    await flushPromises()

    const dialog = w.get('[data-testid="decision-modal"]')
    expect(dialog.attributes('aria-modal')).toBe('true')
    expect(dialog.attributes('aria-labelledby')).toBe('decision-modal-title')
    expect(dialog.attributes('aria-describedby')).toBe('decision-modal-subtitle')

    const textarea = w.get('[data-testid="decision-comment-input"]').element as HTMLTextAreaElement
    const confirmBtn = w.get('[data-testid="decision-confirm-btn"]').element as HTMLButtonElement
    expect(document.activeElement).toBe(textarea)

    // Shift+Tab from first focusable wraps to last focusable.
    document.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, cancelable: true }),
    )
    expect(document.activeElement).toBe(confirmBtn)

    // Tab from last focusable wraps back to first focusable.
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', cancelable: true }))
    expect(document.activeElement).toBe(textarea)

    // Escape emits cancel, and closing restores focus to trigger.
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', cancelable: true }))
    expect(w.emitted('cancel')).toHaveLength(1)

    await w.setProps({ open: false })
    await flushPromises()
    expect(document.activeElement).toBe(trigger)
    w.unmount()
  })

  it('closes NotificationDrawer on Escape and restores focus to trigger', async () => {
    const trigger = document.createElement('button')
    trigger.textContent = 'Notifications'
    document.body.appendChild(trigger)
    trigger.focus()

    const w = mount(NotificationDrawer, {
      attachTo: document.body,
      props: { open: false, unreadCount: 0, items: [] },
      global: { plugins: [i18n] },
    })

    await w.setProps({ open: true })
    await flushPromises()
    expect(document.activeElement).toBe(w.get('[data-testid="notification-close-btn"]').element)

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', cancelable: true }))
    expect(w.emitted('close')).toHaveLength(1)

    await w.setProps({ open: false })
    await flushPromises()
    expect(document.activeElement).toBe(trigger)
    w.unmount()
  })
})
