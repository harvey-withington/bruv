import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { agentVault, cardAgent, config, run } from '../../lib/agents/fixtures'
import type { CardAgent as Agent, RepoApi } from '../../lib/api/contract.gen'
import { mockBackend } from '../../lib/api/mock'
import { aiServer } from '../../lib/chat/fixtures'
import { confirmState } from '../../lib/confirm.svelte'
import { ai } from '../../lib/llm/ai.svelte'
import { toasts } from '../../lib/toast.svelte'
import CardAgent from './CardAgent.svelte'

vi.mock('../../lib/download', async (actual) => ({ ...(await actual<typeof import('../../lib/download')>()), downloadText: vi.fn() }))

function setup(agent?: Agent, repo: Partial<RepoApi> = {}, view: 'agent' | 'runs' = 'agent') {
  const made = agentVault(repo, { agent })
  const editor = made.vault.agents.edit('c1')
  render(CardAgent, { vault: made.vault, editor, cardTitle: 'Fares', view })
  return { ...made, editor }
}

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
  ai.disconnect()
  confirmState.answer(false)
})

describe('CardAgent', () => {
  it('shows a card’s agent, and saves what is changed from the header', async () => {
    const { updateCardAgent } = setup()
    const goal = await screen.findByRole('textbox', { name: 'Goal' })
    expect(goal).toHaveValue('Check the fares to Bali.')
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull()
    await userEvent.type(goal, ' Twice.')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(updateCardAgent).toHaveBeenCalledExactlyOnceWith('c1', config({ goal: 'Check the fares to Bali. Twice.', notify_on: [] })))
    await waitFor(() => expect(messages()).toEqual(['Agent configuration saved']))
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull()
  })

  it('goes between its three numbered steps', async () => {
    setup()
    await screen.findByRole('textbox', { name: 'Goal' })
    expect(screen.getAllByRole('tab').map((tab) => tab.textContent)).toEqual(['1 Setup', '2 Schedule', '3 Permissions'])
    await userEvent.click(screen.getByRole('tab', { name: /Schedule/ }))
    expect(screen.getByRole('textbox', { name: 'Schedule' })).toHaveValue('6h')
    await userEvent.click(screen.getByRole('tab', { name: /Permissions/ }))
    expect(screen.getByText('Allowed Tools')).toBeInTheDocument()
    expect(await screen.findByRole('checkbox', { name: /Web Search/ })).toBeChecked()
    expect(screen.getByText('Safety & Limits')).toBeInTheDocument()
    expect(screen.getByRole('spinbutton', { name: /Max Turns/ })).toBeInTheDocument()
    expect(screen.getByText('Notifications')).toBeInTheDocument()
  })

  it('shows the runs on the Runs view', async () => {
    setup(cardAgent({ runs: [run('r1')] }), {}, 'runs')
    expect(within(await screen.findByRole('list', { name: 'Run History' })).getByText('Bali from $85.')).toBeInTheDocument()
    expect(screen.queryByRole('textbox', { name: 'Goal' })).toBeNull()
  })

  it('removes the agent once that is confirmed, and has nothing to remove on a card without one', async () => {
    const { deleteCardAgent } = setup()
    await userEvent.click(await screen.findByRole('button', { name: 'Remove' }))
    await waitFor(() => expect(confirmState.pending?.message).toMatch(/^Remove this agent\? Its configuration and entire run history/))
    confirmState.answer(true)
    await waitFor(() => expect(deleteCardAgent).toHaveBeenCalledExactlyOnceWith('c1'))
    await waitFor(() => expect(messages()).toEqual(['Agent removed — this is a plain card again']))
    const remove = await screen.findByRole('button', { name: 'Remove' })
    expect(remove).toBeDisabled()
    expect(remove).toHaveAttribute('title', 'This card has no agent yet')
    expect(screen.getByRole('button', { name: 'Export history' })).toBeDisabled()
  })

  it('exports the run history beside Remove', async () => {
    const { downloadText } = await import('../../lib/download')
    setup(cardAgent({ runs: [run('r1')] }))
    await userEvent.click(await screen.findByRole('button', { name: 'Export history' }))
    expect(downloadText).toHaveBeenCalledWith('Fares-runs.json', expect.stringContaining('Bali from $85.'))
    expect(messages()).toEqual(['Run history exported'])
  })

  it('says an agent could not be read, and tries again', async () => {
    let fail = true
    const getCardAgent = vi.fn<RepoApi['getCardAgent']>(async () => (fail ? Promise.reject(new Error('offline')) : cardAgent()))
    setup(undefined, { getCardAgent })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load the agent configuration: offline")
    fail = false
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('textbox', { name: 'Goal' })).toBeInTheDocument()
  })

  it('says no agent can run while no model is set up', async () => {
    const backend = mockBackend({ server: aiServer({ getLLMStatus: async () => ({ configured: false, key_storage: 'keychain' }) }) })
    ai.connect(backend.server)
    setup()
    expect(await screen.findByText("No AI model is set up, so an agent can't run. Add one in Settings, AI.")).toBeInTheDocument()
  })
})
