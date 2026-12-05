import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { agentVault, config, entry, summary } from '../../lib/agents/fixtures'
import type { AgentRunEntry, AgentScheduler, AgentSummary, RepoApi } from '../../lib/api/contract.gen'
import { toasts } from '../../lib/toast.svelte'
import AgentsPage from './AgentsPage.svelte'

function setup(agents: AgentSummary[] = [summary('c1', 'Fares')], runs: AgentRunEntry[] = [entry('r1', 'Fares')], repo: Partial<RepoApi> = {}, scheduler?: AgentScheduler) {
  const made = agentVault(repo, { agents, runs, scheduler })
  const onopen = vi.fn<(cardId: string) => void>()
  render(AgentsPage, { vault: made.vault, onopen })
  return { ...made, onopen }
}

beforeEach(() => {
  toasts.items = []
  localStorage.clear()
})

describe('AgentsPage', () => {
  it('shows the totals, every agent over the analytics, and goes to one', async () => {
    const { onopen } = setup()
    expect(await screen.findByText('Total Runs')).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: 'Overview' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByText('Token Usage by Agent')).toBeInTheDocument()
    expect(screen.getByRole('slider', { name: 'Resize the analytics' })).toHaveAttribute('aria-orientation', 'horizontal')
    await userEvent.click(screen.getAllByRole('row')[1]!)
    expect(onopen).toHaveBeenCalledExactlyOnceWith('c1')
  })

  it('lists the runs of them all on Run History', async () => {
    const { onopen } = setup([summary('c1', 'Fares'), summary('c2', 'News')], [entry('r2', 'News', { card_id: 'c2', summary: 'Nothing new.' }), entry('r1', 'Fares')])
    await userEvent.click(await screen.findByRole('tab', { name: 'Run History' }))
    const rows = screen.getAllByRole('row').slice(1)
    expect(rows.map((row) => row.querySelector('.rh-card')?.textContent)).toEqual(['News', 'Fares'])
    await userEvent.click(rows[0]!)
    expect(onopen).toHaveBeenCalledExactlyOnceWith('c2')
  })

  it('says how many agents are running or failed', async () => {
    setup([summary('c1', 'Fares', { running: true }), summary('c2', 'Broken', { config: config({ status: 'failed' }) })])
    expect(await screen.findByText('1 running')).toBeInTheDocument()
    expect(screen.getByText('1 failed')).toBeInTheDocument()
  })

  it('pauses every agent, and resumes them', async () => {
    const { updateAgentScheduler } = setup()
    await userEvent.click(await screen.findByRole('button', { name: 'Pause All' }))
    await waitFor(() => expect(updateAgentScheduler).toHaveBeenCalledExactlyOnceWith(true))
    await userEvent.click(await screen.findByRole('button', { name: 'Resume All' }))
    await waitFor(() => expect(updateAgentScheduler).toHaveBeenLastCalledWith(false))
    expect(toasts.items.map((toast) => toast.message)).toEqual(['All agents paused', 'All agents resumed'])
  })

  it('says the scheduler could not be toggled', async () => {
    setup(undefined, undefined, { updateAgentScheduler: async () => Promise.reject(new Error('offline')) })
    await userEvent.click(await screen.findByRole('button', { name: 'Pause All' }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't toggle the scheduler: offline"]))
  })

  it('says the agents could not be loaded, and tries again', async () => {
    let fail = true
    const listAgents = vi.fn<RepoApi['listAgents']>(async () => (fail ? Promise.reject(new Error('offline')) : [summary('c1', 'Fares')]))
    setup([], [], { listAgents })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load agents: offline")
    fail = false
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('Fares', { selector: '.agent-title' })).toBeInTheDocument()
  })
})
