import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { agentVault, cardAgent, config, run } from '../../lib/agents/fixtures'
import type { CardAgent, RepoApi } from '../../lib/api/contract.gen'
import { mockBackend } from '../../lib/api/mock'
import { aiServer } from '../../lib/chat/fixtures'
import { confirmState } from '../../lib/confirm.svelte'
import { ai } from '../../lib/llm/ai.svelte'
import { toasts } from '../../lib/toast.svelte'
import AgentDialog from './AgentDialog.svelte'

function setup(agent?: CardAgent, repo: Partial<RepoApi> = {}) {
  const made = agentVault(repo, { agent })
  const onclose = vi.fn()
  render(AgentDialog, { vault: made.vault, cardId: 'c1', cardTitle: 'Fares', onclose })
  return { ...made, onclose }
}

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
  ai.disconnect()
  confirmState.answer(false)
})

describe('AgentDialog', () => {
  it('shows a card’s agent, and saves what is changed', async () => {
    const { updateCardAgent } = setup()
    expect(await screen.findByRole('dialog', { name: 'Agent: Fares' })).toBeInTheDocument()
    const goal = await screen.findByRole('textbox', { name: 'Goal' })
    expect(goal).toHaveValue('Check the fares to Bali.')
    const save = screen.getByRole('button', { name: 'Save' })
    expect(save).toBeDisabled()
    await userEvent.type(goal, ' Twice.')
    expect(screen.getByText('Not saved yet')).toBeInTheDocument()
    await userEvent.click(save)
    await waitFor(() => expect(updateCardAgent).toHaveBeenCalledExactlyOnceWith('c1', config({ goal: 'Check the fares to Bali. Twice.', notify_on: [] })))
    await waitFor(() => expect(messages()).toEqual(['Agent saved']))
    expect(save).toBeDisabled()
  })

  it('says why a save was refused and keeps what was typed', async () => {
    setup(undefined, { updateCardAgent: async () => Promise.reject(new Error('goal is required')) })
    const goal = await screen.findByRole('textbox', { name: 'Goal' })
    await userEvent.clear(goal)
    await userEvent.type(goal, 'x')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(messages()).toEqual(["Couldn't save the agent: goal is required"]))
    expect(goal).toHaveValue('x')
  })

  it('goes between its tabs', async () => {
    setup(cardAgent({ runs: [run('r1')] }))
    await screen.findByRole('textbox', { name: 'Goal' })
    await userEvent.click(screen.getByRole('tab', { name: 'Schedule' }))
    expect(screen.getByRole('textbox', { name: 'Schedule' })).toHaveValue('6h')
    await userEvent.click(screen.getByRole('tab', { name: 'Permissions' }))
    expect(await screen.findByRole('checkbox', { name: /Web search/ })).toBeChecked()
    await userEvent.click(screen.getByRole('tab', { name: 'Limits' }))
    expect(screen.getByRole('spinbutton', { name: /Turns a run/ })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('tab', { name: 'Runs (1)' }))
    expect(within(screen.getByRole('list', { name: 'Runs' })).getByText('Bali from $85.')).toBeInTheDocument()
  })

  it('asks before throwing away what is not saved', async () => {
    const { onclose } = setup()
    await userEvent.type(await screen.findByRole('textbox', { name: 'Goal' }), '!')
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(confirmState.pending?.title).toBe('Discard your changes?'))
    confirmState.answer(false)
    await Promise.resolve()
    expect(onclose).not.toHaveBeenCalled()
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(confirmState.pending).not.toBeNull())
    confirmState.answer(true)
    await waitFor(() => expect(onclose).toHaveBeenCalledOnce())
  })

  it('removes the agent once that is confirmed, and has nothing to remove on a card without one', async () => {
    const { deleteCardAgent } = setup()
    await userEvent.click(await screen.findByRole('button', { name: 'Remove' }))
    await waitFor(() => expect(confirmState.pending?.title).toBe('Remove this agent?'))
    confirmState.answer(true)
    await waitFor(() => expect(deleteCardAgent).toHaveBeenCalledExactlyOnceWith('c1'))
    await waitFor(() => expect(messages()).toEqual(['Agent removed. This is a plain card again.']))
    const remove = await screen.findByRole('button', { name: 'Remove' })
    expect(remove).toBeDisabled()
    expect(remove).toHaveAttribute('title', 'This card has no agent yet')
  })

  it('says an agent could not be read, and tries again', async () => {
    let fail = true
    const getCardAgent = vi.fn<RepoApi['getCardAgent']>(async () => (fail ? Promise.reject(new Error('offline')) : cardAgent()))
    setup(undefined, { getCardAgent })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't read the agent: offline")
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
