/**
 * Elapsed wait-time formatting and stale-step threshold utilities.
 */

export const STALE_THRESHOLD_MS = 72 * 60 * 60 * 1000 // 72 hours

export interface WaitTimeInfo {
  label: string
  stale: boolean
  elapsedMs: number
}

/**
 * Formats the elapsed duration since `activatedAt` for Japanese or English display.
 * Steps waiting >= 72 hours are flagged `stale: true`.
 */
export function formatWaitTime(
  activatedAt: string | null | undefined,
  locale: 'ja' | 'en',
  now: Date = new Date(),
): WaitTimeInfo {
  if (!activatedAt) {
    return { label: '—', stale: false, elapsedMs: 0 }
  }
  const started = new Date(activatedAt).getTime()
  if (Number.isNaN(started)) {
    return { label: '—', stale: false, elapsedMs: 0 }
  }
  const elapsedMs = Math.max(0, now.getTime() - started)
  const stale = elapsedMs >= STALE_THRESHOLD_MS
  const totalSeconds = Math.floor(elapsedMs / 1000)
  const totalMinutes = Math.floor(totalSeconds / 60)
  const totalHours = Math.floor(totalMinutes / 60)
  const totalDays = Math.floor(totalHours / 24)

  if (totalSeconds < 60) {
    return {
      label: locale === 'ja' ? '1分未満' : '< 1m',
      stale,
      elapsedMs,
    }
  }
  if (totalMinutes < 60) {
    return {
      label: locale === 'ja' ? `${totalMinutes}分` : `${totalMinutes}m`,
      stale,
      elapsedMs,
    }
  }
  if (totalHours < 72) {
    return {
      label: locale === 'ja' ? `${totalHours}時間` : `${totalHours}h`,
      stale,
      elapsedMs,
    }
  }
  return {
    label:
      locale === 'ja' ? `${totalDays}日 (${totalHours}時間)` : `${totalDays}d (${totalHours}h)`,
    stale,
    elapsedMs,
  }
}

/**
 * Sorts items ascending by `activated_at` (oldest-waiting first), with stable `id` tiebreaker.
 */
export function sortOldestWaitingFirst<T extends { id: string; activated_at?: string | null }>(
  items: readonly T[],
): T[] {
  return [...items].sort((a, b) => {
    const ta = a.activated_at ? new Date(a.activated_at).getTime() : Number.POSITIVE_INFINITY
    const tb = b.activated_at ? new Date(b.activated_at).getTime() : Number.POSITIVE_INFINITY
    if (ta !== tb) return ta - tb
    return a.id.localeCompare(b.id)
  })
}

/**
 * Counts Unicode code points (runes) after trimming leading and trailing whitespace.
 * Matches backend `utf8.RuneCountInString(strings.TrimSpace(s))`.
 */
export function countTrimmedRunes(value: string): number {
  const trimmed = value.trim()
  if (!trimmed) return 0
  return Array.from(trimmed).length
}
