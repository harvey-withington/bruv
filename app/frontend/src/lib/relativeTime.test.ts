import { describe, expect, it } from 'vitest'
import { fullTime, relativeTime } from './relativeTime'

const NOW = Date.parse('2027-01-10T12:00:00Z')
const ago = (ms: number) => new Date(NOW - ms).toISOString()

describe('relativeTime', () => {
  it('counts in the largest unit that fits', () => {
    expect(relativeTime(ago(20_000), NOW)).toBe('just now')
    expect(relativeTime(ago(5 * 60_000), NOW)).toBe('5m ago')
    expect(relativeTime(ago(2 * 3_600_000 + 5), NOW)).toBe('2h ago')
    expect(relativeTime(ago(3 * 86_400_000), NOW)).toBe('3d ago')
  })

  it('gives the date once it is over a week', () => {
    expect(relativeTime('2026-12-25T10:00:00Z', NOW)).toMatch(/2026/)
  })

  it('treats a time in the future as now, and no time as nothing', () => {
    expect(relativeTime(ago(-60_000), NOW)).toBe('just now')
    expect(relativeTime('', NOW)).toBe('')
    expect(fullTime('nonsense')).toBe('')
    expect(fullTime('2026-12-25T10:00:00Z')).toMatch(/2026/)
  })
})
