import { describe, expect, it } from 'vitest'
import { formatWhen, remaining } from './countdown'

describe('remaining', () => {
  it('shows minutes and seconds, counting a part of a second as one', () => {
    expect(remaining(5 * 60_000)).toBe('5:00')
    expect(remaining(65_000)).toBe('1:05')
    expect(remaining(900)).toBe('0:01')
    expect(remaining(0)).toBe('0:00')
    expect(remaining(-5000)).toBe('0:00')
  })
})

describe('formatWhen', () => {
  it("formats a moment, and is empty for the server's never and for nonsense", () => {
    expect(formatWhen('2027-01-02T10:30:00Z')).toContain('2027')
    expect(formatWhen('0001-01-01T00:00:00Z')).toBe('')
    expect(formatWhen('soon')).toBe('')
  })
})
