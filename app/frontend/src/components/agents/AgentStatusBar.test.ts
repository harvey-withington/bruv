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

beforeEach(() => {
  toasts.items = []
})

describe('AgentStatusBar', () => {
  it('says how the agent is and runs it now', async () => {
    const { createAgentRun } = await setup(cardAgent({ config: config({ next_run_at: '2026-03-01T12:00:00Z' }) }))
    expect(screen.getByRole('status')).toHaveTextContent('Idle')
    expect(screen.getByText(/^Next run: /)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Run now' }))
    await waitFor(() => expect(createAgentRun).toHaveBeenCalledExactlyOnceWith('c1'))
    expect(messages()).toEqual(['Agent started'])
  })

  it('stops a run under way', async () => {
    const { deleteAgentRun } = await setup(cardAgent({ running: true, config: config({ status: 'running', run_started_at: new Date().toISOString() }) }))
    expect(screen.getByRole('status')).toHaveTextContent('Running')
    expect(screen.queryByRole('button', { name: 'Run now' })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Stop' }))
    await waitFor(() => expect(deleteAgentRun).toHaveBeenCalledExactlyOnceWith('c1'))
    expect(messages()).toEqual(['Agent stopped'])
  })

  it('says what is missing when the agent cannot be run', async () => {
    const { editor } = await setup(cardAgent({ config: config({ enabled: false, status: 'disabled' }) }))
    expect(screen.getByRole('status')).toHaveTextContent('Off')
    expect(screen.getByRole('button', { name: 'Run now' })).toBeDisabled()
    expect(screen.getByText('The agent is switched off. Switch it on and save to run it.')).toBeInTheDocument()
    editor.agent = cardAgent()
    editor.revert()
    await waitFor(() => expect(screen.getByRole('button', { name: 'Run now' })).toBeEnabled())
    editor.draft.goal = 'Something else.'
    expect(await screen.findByText('Save your changes before running the agent.')).toBeInTheDocument()
    editor.agent = cardAgent({ exists: false, config: config({ goal: '' }) })
    expect(await screen.findByText('Give the agent a goal and save it before it can run.')).toBeInTheDocument()
  })

  it('says a run could not be started', async () => {
    await setup(undefined, { createAgentRun: async () => Promise.reject(new Error('this agent is already running')) })
    await userEvent.click(screen.getByRole('button', { name: 'Run now' }))
    await waitFor(() => expect(messages()).toEqual(["Couldn't start the agent: this agent is already running"]))
  })
})
