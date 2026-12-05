import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { entry, stats } from '../../lib/agents/fixtures'
import AgentsAnalytics from './AgentsAnalytics.svelte'

const NOW = new Date(2026, 2, 3, 12).getTime()
const at = (day: number) => new Date(2026, 2, day, 9).toISOString()
const chart = (title: string) => screen.getByText(title).closest('.chart-card') as HTMLElement

describe('AgentsAnalytics', () => {
  it('charts the runs and tokens of each of the last fourteen days', () => {
    render(AgentsAnalytics, { runs: [entry('a', 'Fares', { started_at: at(3) }), entry('b', 'Fares', { started_at: at(3), status: 'failure', tokens_used: 300 }), entry('c', 'News', { card_id: 'c2', started_at: at(1) })], stats: stats(), onopen: vi.fn(), now: NOW })
    const days = chart('Daily Runs (14 days)').querySelectorAll<HTMLElement>('.bar-col')
    expect(days).toHaveLength(14)
    expect(days[13]).toHaveAttribute('title', '2026-03-03: 1 ok, 1 failed')
    expect(days[13]).toHaveTextContent('03')
    expect([...days[13]!.querySelectorAll<HTMLElement>('.bar')].map((bar) => bar.style.height)).toEqual(['50%', '50%'])
    expect(chart('Daily Runs (14 days)')).toHaveTextContent('Success')
    const tokens = chart('Daily Token Usage').querySelectorAll<HTMLElement>('.bar-col')
    expect(tokens[13]).toHaveAttribute('title', `2026-03-03: ${(1500).toLocaleString()} tokens`)
  })

  it('says what each agent used, and opens one, and what each model cost', async () => {
    const onopen = vi.fn<(cardId: string) => void>()
    render(AgentsAnalytics, { runs: [entry('a', 'Fares', { started_at: at(3) }), entry('c', 'News', { card_id: 'c2', started_at: at(1), tokens_used: 4800 })], stats: stats(), onopen, now: NOW })
    const rows = [...chart('Token Usage by Agent').querySelectorAll<HTMLElement>('.breakdown-row')]
    expect(rows.map((row) => row.querySelector('.breakdown-title')?.textContent)).toEqual(['News', 'Fares'])
    expect(rows[0]).toHaveTextContent('1 runs')
    expect(rows[0]).toHaveTextContent('4.8k')
    expect(rows[1]!.querySelector<HTMLElement>('.breakdown-bar')?.style.width).toBe('25%')
    await userEvent.click(rows[0]!)
    expect(onopen).toHaveBeenCalledExactlyOnceWith('c2')
    expect(chart('Cost by Model')).toHaveTextContent('llama3')
    expect(chart('Cost by Model')).toHaveTextContent('$0.0500')
  })

  it('says no token usage is recorded yet', () => {
    render(AgentsAnalytics, { runs: [], stats: null, onopen: vi.fn(), now: NOW })
    expect(screen.getAllByText('No token usage data recorded yet.')).toHaveLength(2)
  })
})
