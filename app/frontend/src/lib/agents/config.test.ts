import { describe, expect, it } from 'vitest'
import { channelsOf, editable, sameSettings, toggled, untilNextRun, wholeNumber, withServerFacts } from './config'
import { config } from './fixtures'

describe('agent settings', () => {
  it('starts a card with no agent blank and switched off', () => {
    expect(editable(null)).toEqual({ enabled: false, goal: '', schedule: '', allowed_tools: [], status: 'disabled' })
  })

  it('copies the lists, so editing the copy leaves what was read alone', () => {
    const read = config()
    const copy = editable(read)
    copy.allowed_tools.push('notify')
    expect(read.allowed_tools).toEqual(['web_search', 'update_self'])
  })

  it('compares what is asked for, not what the server has noted or how nothing is written', () => {
    expect(sameSettings(config(), config({ status: 'running', last_run_at: '2026-03-01T09:00:00Z', cost_spent_usd: 3, retry_count: 1 }))).toBe(true)
    expect(sameSettings(config(), config({ notify_on: [], max_turns: 0, timezone: '', one_shot: false, end_date: null }))).toBe(true)
    expect(sameSettings(config(), config({ allowed_tools: ['update_self', 'web_search'] }))).toBe(true)
    expect(sameSettings(config(), config({ goal: 'Something else.' }))).toBe(false)
    expect(sameSettings(config(), config({ allowed_tools: ['web_search'] }))).toBe(false)
    expect(sameSettings(config(), config({ max_turns: 10 }))).toBe(false)
  })

  it('keeps what was typed and takes the server’s facts', () => {
    const next = withServerFacts(config({ goal: 'Typed.' }), config({ status: 'failed', cost_spent_usd: 1.5, next_run_at: '2026-03-02T00:00:00Z' }))
    expect(next).toMatchObject({ goal: 'Typed.', status: 'failed', cost_spent_usd: 1.5, next_run_at: '2026-03-02T00:00:00Z' })
  })

  it('reads a list of channels, in-app left out as it is always on', () => {
    expect(channelsOf(' system, in-app ,email')).toEqual(['system', 'email'])
    expect(channelsOf(undefined)).toEqual([])
  })

  it('puts an entry in a list or takes it out', () => {
    expect(toggled(['a'], 'b', true)).toEqual(['a', 'b'])
    expect(toggled(['a', 'b'], 'a', true)).toEqual(['b', 'a'])
    expect(toggled(['a', 'b'], 'a', false)).toEqual(['b'])
  })

  it('reads a limit as a whole number, and anything else as the default', () => {
    expect(wholeNumber('12')).toBe(12)
    expect(wholeNumber('12.9')).toBe(12)
    expect(wholeNumber('')).toBe(0)
    expect(wholeNumber('-3')).toBe(0)
    expect(wholeNumber('lots')).toBe(0)
  })
})

describe('untilNextRun', () => {
  const now = Date.parse('2026-03-01T09:00:00Z')
  it('says how long until the next run as 1.0 did', () => {
    expect(untilNextRun('2026-03-01T08:59:00Z', now)).toEqual({ overdue: true })
    expect(untilNextRun('2026-03-01T09:42:30Z', now)).toEqual({ overdue: false, time: '42m' })
    expect(untilNextRun('2026-03-01T12:05:00Z', now)).toEqual({ overdue: false, time: '3h 5m' })
    expect(untilNextRun('2026-03-04T09:00:00Z', now)).toEqual({ overdue: false, time: new Date('2026-03-04T09:00:00Z').toLocaleDateString() })
  })
})
