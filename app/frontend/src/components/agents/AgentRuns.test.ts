import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { cardAgent, run } from '../../lib/agents/fixtures'
import type { CardAgent, RepoApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import * as download from '../../lib/download'
import { toasts } from '../../lib/toast.svelte'
import AgentRuns from './AgentRuns.svelte'
import { openEditor } from './testing'

async function setup(agent?: CardAgent, repo: Partial<RepoApi> = {}) {
  const made = await openEditor(agent, repo)
  render(AgentRuns, { editor: made.editor, cardTitle: 'Fares: Bali' })
  return made
}

const two = () => cardAgent({ runs: [run('r2', { summary: 'Bali from $80.' }), run('r1')] })

beforeEach(() => {
  toasts.items = []
  confirmState.answer(false)
})

describe('AgentRuns', () => {
  it('lists the runs, the latest first', async () => {
    await setup(two())
    const rows = within(screen.getByRole('list', { name: 'Runs' })).getAllByRole('listitem')
    expect(rows.map((row) => row.querySelector('.line')?.textContent)).toEqual(['Bali from $80.', 'Bali from $85.'])
  })

  it('says there are none yet, with nothing to export or clear', async () => {
    await setup()
    expect(screen.getByText('No runs yet. Switch the agent on and give it a schedule, or press Run now.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Export' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Clear' })).toBeDisabled()
  })

  it('saves the history as a file named after the card', async () => {
    const saved = vi.spyOn(download, 'downloadText').mockImplementation(() => undefined)
    await setup(two())
    await userEvent.click(screen.getByRole('button', { name: 'Export' }))
    expect(saved).toHaveBeenCalledOnce()
    const [name, text] = saved.mock.calls[0]!
    expect(name).toBe('Fares- Bali-runs.json')
    expect(JSON.parse(text).map((each: { id: string }) => each.id)).toEqual(['r2', 'r1'])
    saved.mockRestore()
  })

  it('clears the history once that is confirmed', async () => {
    const { deleteAgentHistory } = await setup(two())
    await userEvent.click(screen.getByRole('button', { name: 'Clear' }))
    await waitFor(() => expect(confirmState.pending?.message).toBe("2 runs are deleted. The agent's settings stay."))
    confirmState.answer(true)
    await waitFor(() => expect(deleteAgentHistory).toHaveBeenCalledExactlyOnceWith('c1'))
    expect(await screen.findByText(/^No runs yet/)).toBeInTheDocument()
  })

  it('says the history could not be cleared', async () => {
    await setup(two(), { deleteAgentHistory: async () => Promise.reject(new Error('offline')) })
    await userEvent.click(screen.getByRole('button', { name: 'Clear' }))
    await waitFor(() => expect(confirmState.pending).not.toBeNull())
    confirmState.answer(true)
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't clear the run history: offline"]))
  })
})
