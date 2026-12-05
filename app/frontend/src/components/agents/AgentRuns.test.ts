import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { cardAgent, config, run } from '../../lib/agents/fixtures'
import type { CardAgent, RepoApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { toasts } from '../../lib/toast.svelte'
import AgentRuns from './AgentRuns.svelte'
import { openEditor } from './testing'

async function setup(agent?: CardAgent, repo: Partial<RepoApi> = {}) {
  const made = await openEditor(agent, repo)
  render(AgentRuns, { editor: made.editor })
  return made
}

const two = () => cardAgent({ runs: [run('r2', { summary: 'Bali from $80.' }), run('r1', { status: 'failure', summary: '', error: 'offline' })] })

beforeEach(() => {
  toasts.items = []
  confirmState.answer(false)
})

describe('AgentRuns', () => {
  it('lists the runs, the latest first, and says how many went which way', async () => {
    await setup(two())
    const rows = within(screen.getByRole('list', { name: 'Run History' })).getAllByRole('listitem')
    expect(rows.map((row) => row.querySelector('.run-preview')?.textContent)).toEqual(['Bali from $80.', 'offline'])
    expect(screen.getByText(/2 total runs/).closest('.runs-summary')).toHaveTextContent('2 total runs — 1 success / 1 failure')
  })

  it('opens one run at a time', async () => {
    await setup(two())
    const [first, second] = within(screen.getByRole('list', { name: 'Run History' })).getAllByRole('button', { expanded: false })
    await userEvent.click(first!)
    expect(first).toHaveAttribute('aria-expanded', 'true')
    await userEvent.click(second!)
    expect(first).toHaveAttribute('aria-expanded', 'false')
    expect(second).toHaveAttribute('aria-expanded', 'true')
  })

  it('says there are none yet, with nothing to export or clear', async () => {
    await setup()
    expect(screen.getByText('No runs yet. Enable the agent and set a schedule to get started.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Clear' })).not.toBeInTheDocument()
  })

  it('shows a live line while the agent runs', async () => {
    await setup(cardAgent({ running: true, config: config({ run_started_at: new Date().toISOString() }) }))
    expect(screen.getByRole('status')).toHaveTextContent('Running... started just now')
  })

  it('clears the history once that is confirmed', async () => {
    const { deleteAgentHistory } = await setup(two())
    await userEvent.click(screen.getByRole('button', { name: 'Clear' }))
    await waitFor(() => expect(confirmState.pending?.message).toBe('Clear all run history for this agent?'))
    confirmState.answer(true)
    await waitFor(() => expect(deleteAgentHistory).toHaveBeenCalledExactlyOnceWith('c1'))
    expect(await screen.findByText(/^No runs yet/)).toBeInTheDocument()
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(['Run history cleared']))
  })

  it('says the history could not be cleared', async () => {
    await setup(two(), { deleteAgentHistory: async () => Promise.reject(new Error('offline')) })
    await userEvent.click(screen.getByRole('button', { name: 'Clear' }))
    await waitFor(() => expect(confirmState.pending).not.toBeNull())
    confirmState.answer(true)
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't clear the run history: offline"]))
  })
})
