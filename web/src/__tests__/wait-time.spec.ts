import { describe, expect, it } from 'vitest'
import { countTrimmedRunes, formatWaitTime, sortOldestWaitingFirst } from '../utils/waitTime'

describe('waitTime utilities', () => {
  const now = new Date('2026-12-27T12:00:00Z')

  it('formats elapsed boundaries across JA and EN', () => {
    const s59 = new Date(now.getTime() - 59_000).toISOString()
    expect(formatWaitTime(s59, 'en', now)).toMatchObject({ label: '< 1m', stale: false })
    expect(formatWaitTime(s59, 'ja', now)).toMatchObject({ label: '1分未満', stale: false })

    const m59 = new Date(now.getTime() - 59 * 60_000).toISOString()
    expect(formatWaitTime(m59, 'en', now)).toMatchObject({ label: '59m', stale: false })
    expect(formatWaitTime(m59, 'ja', now)).toMatchObject({ label: '59分', stale: false })

    const h23 = new Date(now.getTime() - 23 * 3600_000).toISOString()
    expect(formatWaitTime(h23, 'en', now)).toMatchObject({ label: '23h', stale: false })
    expect(formatWaitTime(h23, 'ja', now)).toMatchObject({ label: '23時間', stale: false })

    const h72 = new Date(now.getTime() - 72 * 3600_000).toISOString()
    expect(formatWaitTime(h72, 'en', now)).toMatchObject({ label: '3d (72h)', stale: true })
    expect(formatWaitTime(h72, 'ja', now)).toMatchObject({ label: '3日 (72時間)', stale: true })
  })

  it('sorts oldest waiting first with id tiebreaker', () => {
    const items = [
      { id: 'c', activated_at: '2026-12-27T10:00:00Z' },
      { id: 'b', activated_at: '2026-12-27T08:00:00Z' },
      { id: 'a', activated_at: '2026-12-27T08:00:00Z' },
    ]
    expect(sortOldestWaitingFirst(items).map((i) => i.id)).toEqual(['a', 'b', 'c'])
  })

  it('counts trimmed UTF-8 runes including Japanese characters', () => {
    expect(countTrimmedRunes('   ')).toBe(0)
    expect(countTrimmedRunes('  あいうえおかきくけ  ')).toBe(9)
    expect(countTrimmedRunes('  あいうえおかきくけこ  ')).toBe(10)
  })
})
