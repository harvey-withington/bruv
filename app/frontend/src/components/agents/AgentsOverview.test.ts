import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { agentVault, config, run, summary } from '../../lib/agents/fixtures'
import type { AgentSummary, RepoApi } from '../../lib/api/contract.gen'
import { toasts } from '../../lib/toast.svelte'
import AgentsOverview from './AgentsOverview.svelte'

async function setup(agents: AgentSummary[], repo: Partial<RepoApi> = {}) {
  const made = agentVault(repo, { agents })
  await made.vault.agents.loadOverview()
  const onopen = vi.fn<(cardId: string) => void>()
  render(AgentsOverview, { agents: made.vault.agents, onopen })
  return { ...made, onopen }
}

const rows = () => screen.getAllByRole('row').slice(1)

beforeEach(() => {
  toasts.items = []
})

describe('AgentsOverview', () => {
  it('lists the running agents first, then those switched on, each with how it last did', async () => {
    await setup([
      summary('c3', 'Off one', { config: config({ enabled: false, status: 'disabled' }) }),
      summary('c1', 'Fares', { last_run: run('r1') }),
      summary('c2', 'News', { running: true, config: config({ schedule: '', one_shot: true }) }),
      summary('c4', 'Broken', { config: config({ status: 'failed', goal: '' }), last_run: run('r2', { status: 'failure', error: 'the model refused' }) }),
    ])
    expect(rows().map((row) => row.querySelector('.agent-title')?.textContent)).toEqual(['News', 'Broken', 'Fares', 'Off one'])
    const [news, broken, fares, off] = rows()
    expect(news).toHaveTextContent('Running')
    expect(news).toHaveTextContent('1x')
    expect(news).toHaveTextContent('-')
    expect(broken).toHaveTextContent('Failed')
    expect(fares).toHaveTextContent('Idle')
    expect(fares).toHaveTextContent('Check the fares to Bali.')
    expect(fares).toHaveTextContent('6h')
    expect(fares).toHaveTextContent((1200).toLocaleString())
    expect(off).toHaveTextContent('Disabled')
    expect(screen.getByText('the model refused')).toBeInTheDocument()
  })

  it('opens an agent from its row', async () => {
    const { onopen } = await setup([summary('c1', 'Fares')])
    await userEvent.click(rows()[0]!)
    expect(onopen).toHaveBeenCalledExactlyOnceWith('c1')
  })

  it('runs an agent switched on, and cancels one running, without opening it', async () => {
    const { onopen, createAgentRun, deleteAgentRun } = await setup([summary('c1', 'Fares'), summary('c2', 'News', { running: true })])
    await userEvent.click(screen.getByRole('button', { name: 'Run Now' }))
    await waitFor(() => expect(createAgentRun).toHaveBeenCalledExactlyOnceWith('c1'))
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    await waitFor(() => expect(deleteAgentRun).toHaveBeenCalledExactlyOnceWith('c2'))
    expect(onopen).not.toHaveBeenCalled()
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Agent triggered', 'Agent cancelled'])
  })

  it('says an agent could not be triggered', async () => {
    await setup([summary('c1', 'Fares')], { createAgentRun: async () => Promise.reject(new Error('offline')) })
    await userEvent.click(screen.getByRole('button', { name: 'Run Now' }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't trigger the agent: offline"]))
  })

  it('says no agent is configured yet', async () => {
    await setup([])
    expect(screen.getByText('No agents configured yet. Create a card and enable its agent to get started.')).toBeInTheDocument()
    expect(within(document.body).queryByRole('table')).not.toBeInTheDocument()
  })
})
