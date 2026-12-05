import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import { stats } from '../../lib/agents/fixtures'
import AgentsStats from './AgentsStats.svelte'

const stat = (label: string) => screen.getByText(label).parentElement as HTMLElement

describe('AgentsStats', () => {
  it('adds up what the agents have done', () => {
    render(AgentsStats, { stats: stats({ tokens: 12_340 }) })
    expect(stat('Active Agents')).toHaveTextContent('1/ 2')
    expect(stat('Total Runs')).toHaveTextContent('4')
    expect(stat('Success Rate')).toHaveTextContent('75%')
    expect(stat('Total Tokens')).toHaveTextContent('12.3k')
    expect(stat('Total Cost')).toHaveTextContent('$0.05')
    expect(stat('Total Cost')).toHaveTextContent('Today: $0.01 | 7 Days: $0.04')
  })

  it('shows zeros before the figures are read', () => {
    render(AgentsStats, { stats: null })
    expect(stat('Success Rate')).toHaveTextContent('0%')
    expect(stat('Total Cost')).toHaveTextContent('$0.00')
  })
})
