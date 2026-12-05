import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { cardAgent, config } from '../../lib/agents/fixtures'
import type { CardAgent, RepoApi } from '../../lib/api/contract.gen'
import { toasts } from '../../lib/toast.svelte'
import AgentStatusBar from './AgentStatusBar.svelte'
import { openEditor } from './testing'

async function setup(agent?: CardAgent, repo: Partial<RepoApi> = {}) {
  const made = await openEditor(agent, repo)
  render(AgentStatusBar, { editor: made.editor })
  return made
}

const messages = () => toasts.items.map((toast) => toast.message)
const inMinutes = (minutes: number) => new Date(Date.now() + minutes * 60000 + 30000).toISOString()

beforeEach(() => {
  toasts.items = []
})

describe('AgentStatusBar', () => {
  it('says how the agent is and runs it now', async () => {
    const { createAgentRun } = await setup(cardAgent({ config: config({ next_run_at: inMinutes(42) }) }))
    expect(screen.getByRole('status')).toHaveTextContent('Idle')
    expect(screen.getByText('Next run in 42m')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Run Now' }))
    await waitFor(() => expect(createAgentRun).toHaveBeenCalledExactlyOnceWith('c1'))
    expect(messages()).toEqual(['Agent triggered'])
  })

  it('says a run is overdue', async () => {
    await setup(cardAgent({ config: config({ next_run_at: '2020-01-01T00:00:00Z' }) }))
    expect(screen.getByText('Run overdue')).toBeInTheDocument()
  })

  it('cancels a run under way', async () => {
    const { deleteAgentRun } = await setup(cardAgent({ running: true, config: config({ status: 'running', run_started_at: new Date().toISOString() }) }))
    expect(screen.getByRole('status')).toHaveTextContent('Running')
    expect(screen.queryByRole('button', { name: 'Run Now' })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    await waitFor(() => expect(deleteAgentRun).toHaveBeenCalledExactlyOnceWith('c1'))
    expect(messages()).toEqual(['Agent cancelled'])
  })

  it('saves at once as Enable Agent is ticked', async () => {
    const { updateCardAgent } = await setup(cardAgent({ config: config({ enabled: false, status: 'disabled' }) }))
    expect(screen.getByRole('status')).toHaveTextContent(/^(Off|Disabled)$/)
    await userEvent.click(screen.getByRole('checkbox', { name: 'Enable Agent' }))
    await waitFor(() => expect(updateCardAgent).toHaveBeenCalledExactlyOnceWith('c1', expect.objectContaining({ enabled: true })))
    await waitFor(() => expect(messages()).toEqual(['Agent configuration saved']))
  })

  it('shows Save and Revert only while there are changes', async () => {
    const { editor, updateCardAgent } = await setup()
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull()
    editor.draft.goal = 'Something else.'
    await userEvent.click(await screen.findByRole('button', { name: 'Save' }))
    await waitFor(() => expect(updateCardAgent).toHaveBeenCalledExactlyOnceWith('c1', expect.objectContaining({ goal: 'Something else.' })))
    await waitFor(() => expect(screen.queryByRole('button', { name: 'Save' })).toBeNull())
    editor.draft.goal = 'Again.'
    await userEvent.click(await screen.findByRole('button', { name: 'Revert' }))
    expect(editor.draft.goal).toBe('Something else.')
  })

  it('says what is missing when the agent cannot be run', async () => {
    const { editor } = await setup(cardAgent({ config: config({ enabled: false, status: 'disabled' }) }))
    expect(screen.getByRole('button', { name: 'Run Now' })).toBeDisabled()
    expect(screen.getByText('The agent is switched off. Switch it on and save to run it.')).toBeInTheDocument()
    editor.agent = cardAgent()
    editor.revert()
    await waitFor(() => expect(screen.getByRole('button', { name: 'Run Now' })).toBeEnabled())
    editor.draft.goal = 'Something else.'
    expect(await screen.findByText('Save your changes before running the agent.')).toBeInTheDocument()
    editor.agent = cardAgent({ exists: false, config: config({ goal: '' }) })
    expect(await screen.findByText('Give the agent a goal and save it before it can run.')).toBeInTheDocument()
  })

  it('says a run could not be triggered', async () => {
    await setup(undefined, { createAgentRun: async () => Promise.reject(new Error('this agent is already running')) })
    await userEvent.click(screen.getByRole('button', { name: 'Run Now' }))
    await waitFor(() => expect(messages()).toEqual(["Couldn't trigger the agent: this agent is already running"]))
  })

  it('says the settings could not be saved', async () => {
    const { editor } = await setup(undefined, { updateCardAgent: async () => Promise.reject(new Error('goal is required')) })
    editor.draft.goal = 'x'
    await userEvent.click(await screen.findByRole('button', { name: 'Save' }))
    await waitFor(() => expect(messages()).toEqual(["Couldn't save the agent configuration: goal is required"]))
    expect(editor.draft.goal).toBe('x')
  })
})
