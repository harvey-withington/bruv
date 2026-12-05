import { render, screen, within } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import { entry, stats } from '../../lib/agents/fixtures'
import AgentsAnalytics from './AgentsAnalytics.svelte'

const NOW = new Date(2026, 2, 3, 12).getTime()
const at = (day: number) => new Date(2026, 2, day, 9).toISOString()

describe('AgentsAnalytics', () => {
  it('charts the runs and tokens of each of the last fourteen days', () => {
    render(AgentsAnalytics, { runs: [entry('a', 'Fares', { started_at: at(3) }), entry('b', 'Fares', { started_at: at(3), status: 'failure', tokens_used: 300 }), entry('c', 'News', { card_id: 'c2', started_at: at(1) })], stats: stats(), now: NOW })
    const runs = within(screen.getByRole('list', { name: 'Runs a day, last 14 days' })).getAllByRole('listitem')
    expect(runs).toHaveLength(14)
    expect(runs.at(-1)).toHaveAccessibleName('2026-03-03: 1 succeeded, 1 failed')
    expect(runs.at(-2)).toHaveAccessibleName('2026-03-02: 0 succeeded, 0 failed')
    const bars = runs.at(-1)!.querySelectorAll<HTMLElement>('.bar')
    expect([...bars].map((bar) => bar.style.height)).toEqual(['50%', '50%'])
    const tokens = within(screen.getByRole('list', { name: 'Tokens a day, last 14 days' })).getAllByRole('listitem')
    expect(tokens.at(-1)).toHaveAccessibleName(`2026-03-03: ${(1500).toLocaleString()} tokens`)
  })

  it('says what each agent used and what each model cost', () => {
    render(AgentsAnalytics, { runs: [entry('a', 'Fares', { started_at: at(3) }), entry('c', 'News', { card_id: 'c2', started_at: at(1), tokens_used: 4800 })], stats: stats(), now: NOW })
    const rows = within(screen.getByRole('list', { name: 'Tokens by agent' })).getAllByRole('listitem')
    expect(rows.map((row) => row.querySelector('.who')?.textContent)).toEqual(['News', 'Fares'])
    expect(rows[0]).toHaveTextContent(`${(4800).toLocaleString()} tokens in 1 runs`)
    expect(rows[1]!.querySelector<HTMLElement>('.fill')?.style.width).toBe('25%')
    expect(within(screen.getByRole('list', { name: 'Cost by model' })).getByRole('listitem')).toHaveTextContent('llama3')
  })

  it('says no agent has run yet', () => {
    render(AgentsAnalytics, { runs: [], stats: null })
    expect(screen.getByText('No agent has run yet.')).toBeInTheDocument()
  })

  it('says no tokens were counted when the runs used none', () => {
    render(AgentsAnalytics, { runs: [entry('a', 'Fares', { started_at: at(3), tokens_used: 0 })], stats: null, now: NOW })
    expect(screen.getByText('No tokens have been counted yet.')).toBeInTheDocument()
    expect(screen.queryByRole('list', { name: 'Cost by model' })).not.toBeInTheDocument()
  })
})
