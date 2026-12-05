import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { agentVault, entry, summary } from '../../lib/agents/fixtures'
import type { AgentRunEntry, AgentSummary, RepoApi } from '../../lib/api/contract.gen'
import AgentsDialog from './AgentsDialog.svelte'

function setup(agents: AgentSummary[] = [summary('c1', 'Fares')], runs: AgentRunEntry[] = [entry('r1', 'Fares')], repo: Partial<RepoApi> = {}) {
  const made = agentVault(repo, { agents, runs })
  const onclose = vi.fn()
  const onopen = vi.fn<(cardId: string) => void>()
  render(AgentsDialog, { vault: made.vault, onclose, onopen })
  return { ...made, onclose, onopen }
}

describe('AgentsDialog', () => {
  it('shows every agent in the vault, and goes to one', async () => {
    const { onopen } = setup()
    expect(await screen.findByRole('dialog', { name: 'Agents' })).toBeInTheDocument()
    await userEvent.click(await screen.findByRole('button', { name: 'Fares' }))
    expect(onopen).toHaveBeenCalledExactlyOnceWith('c1')
  })

  it('lists the runs of them all, each naming its card', async () => {
    const { onopen } = setup([summary('c1', 'Fares'), summary('c2', 'News')], [entry('r2', 'News', { card_id: 'c2', summary: 'Nothing new.' }), entry('r1', 'Fares')])
    await userEvent.click(await screen.findByRole('tab', { name: 'Run history' }))
    const rows = within(screen.getByRole('list', { name: 'Run history' })).getAllByRole('listitem')
    expect(rows.map((row) => row.querySelector('.card')?.textContent)).toEqual(['News', 'Fares'])
    await userEvent.click(within(rows[0]!).getByRole('button', { name: /News/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Open the agent' }))
    expect(onopen).toHaveBeenCalledExactlyOnceWith('c2')
  })

  it('says no agent has run yet, in the history and the analytics', async () => {
    setup([summary('c1', 'Fares')], [])
    await userEvent.click(await screen.findByRole('tab', { name: 'Run history' }))
    expect(screen.getByText('No agent has run yet.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('tab', { name: 'Analytics' }))
    expect(screen.getByText('No agent has run yet.')).toBeInTheDocument()
  })

  it('says the agents could not be read, and tries again', async () => {
    let fail = true
    const listAgents = vi.fn<RepoApi['listAgents']>(async () => (fail ? Promise.reject(new Error('offline')) : [summary('c1', 'Fares')]))
    setup([], [], { listAgents })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't read the agents: offline")
    fail = false
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('button', { name: 'Fares' })).toBeInTheDocument()
  })
})
