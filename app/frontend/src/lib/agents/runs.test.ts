import { describe, expect, it } from 'vitest'
import { entry, run } from './fixtures'
import { agentStatusLabel, costText, dailyCounts, runDuration, runStatusLabel, successRate, tokensText, usageByAgent, wallClock } from './runs'

describe('agent runs', () => {
  it('words a run’s status, and shows one it does not know as it is', () => {
    expect(runStatusLabel('success')).toBe('Succeeded')
    expect(runStatusLabel('failure')).toBe('Failed')
    expect(runStatusLabel('cancelled')).toBe('Stopped')
    expect(runStatusLabel('paused')).toBe('paused')
  })

  it('says an agent is running whatever its settings say', () => {
    expect(agentStatusLabel('idle', true)).toBe('Running')
    expect(agentStatusLabel('idle', false)).toBe('Idle')
    expect(agentStatusLabel('disabled', false)).toBe('Off')
  })

  it('says how long a run took', () => {
    expect(runDuration(run('r1'))).toBe('42s')
    expect(runDuration(run('r1', { finished_at: '2026-03-01T09:02:05Z' }))).toBe('2m 05s')
    expect(runDuration(run('r1', { finished_at: null }))).toBe('')
  })

  it('writes a cost to the cent, and a small one more finely', () => {
    expect(costText(0)).toBe('$0.00')
    expect(costText(0.0042)).toBe('$0.0042')
    expect(costText(1.5)).toBe('$1.50')
    expect(tokensText(1200)).toBe(`${(1200).toLocaleString()} tokens`)
  })

  it('shows a time as it was written, in the zone it was written in', () => {
    expect(wallClock('2026-12-07T09:00:00+10:00')).toBe('2026-12-07 09:00')
    expect(wallClock('soon')).toBe('soon')
  })

  it('works out the success rate of the runs that ended', () => {
    expect(successRate(3, 1)).toBe(75)
    expect(successRate(0, 0)).toBeNull()
  })

  it('counts the runs of each of the last days, a day with none included', () => {
    const now = new Date(2026, 2, 3, 12).getTime()
    const at = (day: number) => new Date(2026, 2, day, 9).toISOString()
    const rows = dailyCounts([run('a', { started_at: at(3) }), run('b', { started_at: at(3), status: 'failure', tokens_used: 300 }), run('c', { started_at: at(1), status: 'cancelled' }), run('d', { started_at: at(-20) })], 3, now)
    expect(rows).toEqual([
      { day: '2026-03-01', succeeded: 0, failed: 0, tokens: 1200 },
      { day: '2026-03-02', succeeded: 0, failed: 0, tokens: 0 },
      { day: '2026-03-03', succeeded: 1, failed: 1, tokens: 1500 },
    ])
  })

  it('adds up what each agent used, the heaviest first', () => {
    const rows = usageByAgent([entry('a', 'Fares'), entry('b', 'News', { card_id: 'c2', tokens_used: 5000 }), entry('c', 'Fares'), entry('d', 'Idle', { card_id: 'c3', tokens_used: 0 })])
    expect(rows).toEqual([
      { cardId: 'c2', title: 'News', runs: 1, tokens: 5000 },
      { cardId: 'c1', title: 'Fares', runs: 2, tokens: 2400 },
    ])
  })
})
