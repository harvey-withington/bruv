import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { agentVault, config, run, summary } from '../../lib/agents/fixtures'
import type { AgentScheduler, AgentSummary, RepoApi } from '../../lib/api/contract.gen'
import { toasts } from '../../lib/toast.svelte'
import AgentsOverview from './AgentsOverview.svelte'

async function setup(agents: AgentSummary[], scheduler?: AgentScheduler, repo: Partial<RepoApi> = {}) {
  const made = agentVault(repo, { agents, scheduler })
  await made.vault.agents.loadOverview()
  const onopen = vi.fn<(cardId: string) => void>()
  render(AgentsOverview, { agents: made.vault.agents, onopen })
  return { ...made, onopen }
}

beforeEach(() => {
  toasts.items = []
})

describe('AgentsOverview', () => {
  it('adds up what the agents have done', async () => {
    await setup([summary('c1', 'Fares')])
    const stat = (name: string) => screen.getByText(name).parentElement as HTMLElement
    expect(stat('Agents on')).toHaveTextContent('1 of 2')
    expect(stat('Runs')).toHaveTextContent('4')
    expect(stat('Success rate')).toHaveTextContent('75%')
    expect(stat('Cost')).toHaveTextContent('$0.05')
    expect(stat('Cost')).toHaveTextContent('$0.01 today · $0.04 in 7 days')
  })

  it('lists each agent with its schedule and how it last did', async () => {
    const { onopen } = await setup([summary('c1', 'Fares', { last_run: run('r1') }), summary('c2', 'News', { running: true, config: config({ schedule: '' }) }), summary('c3', 'Broken', { config: config({ status: 'failed' }), last_run: run('r2', { status: 'failure', summary: '', error: 'the model refused' }) })])
    const rows = within(screen.getByRole('list', { name: 'Agents' })).getAllByRole('listitem')
    expect(rows[0]).toHaveTextContent('Idle')
    expect(rows[0]).toHaveTextContent('6h')
    expect(rows[0]).toHaveTextContent('Bali from $85.')
    expect(rows[1]).toHaveTextContent('Running')
    expect(rows[1]).toHaveTextContent('On request')
    expect(rows[1]).toHaveTextContent('Has not run yet')
    expect(rows[2]).toHaveTextContent('Failed')
    expect(rows[2]).toHaveTextContent('the model refused')
    await userEvent.click(within(rows[1]!).getByRole('button', { name: 'News' }))
    expect(onopen).toHaveBeenCalledExactlyOnceWith('c2')
  })

  it('says no card has an agent yet', async () => {
    await setup([])
    expect(screen.getByText('No card has an agent yet. Open a card and press Agent to give it one.')).toBeInTheDocument()
  })

  it('holds the scheduled runs back, and says how many are under way', async () => {
    const { updateAgentScheduler } = await setup([summary('c1', 'Fares')], { paused: false, running: 2 })
    expect(screen.getByRole('status')).toHaveTextContent('2 running or waiting')
    const pause = screen.getByRole('switch', { name: 'Pause scheduled runs' })
    expect(pause).toHaveAttribute('aria-checked', 'false')
    await userEvent.click(pause)
    await waitFor(() => expect(updateAgentScheduler).toHaveBeenCalledExactlyOnceWith(true))
    await waitFor(() => expect(pause).toHaveAttribute('aria-checked', 'true'))
    expect(screen.getByText(/^Scheduled runs are held back/)).toBeInTheDocument()
  })

  it('says the schedule could not be paused', async () => {
    await setup([summary('c1', 'Fares')], undefined, { updateAgentScheduler: async () => Promise.reject(new Error('offline')) })
    await userEvent.click(screen.getByRole('switch', { name: 'Pause scheduled runs' }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't change the schedule: offline"]))
  })
})
