import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { cardAgent, config } from '../../lib/agents/fixtures'
import type { CardAgent, RepoApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { toasts } from '../../lib/toast.svelte'
import AgentLimits from './AgentLimits.svelte'
import { openEditor } from './testing'

async function setup(agent?: CardAgent, repo: Partial<RepoApi> = {}) {
  const made = await openEditor(agent, repo)
  render(AgentLimits, { editor: made.editor })
  return made
}

beforeEach(() => {
  toasts.items = []
  confirmState.answer(false)
})

describe('AgentLimits', () => {
  it('shows each limit, the default as its placeholder, and takes a new one', async () => {
    const { editor } = await setup(cardAgent({ config: config({ max_turns: 10 }) }))
    const turns = screen.getByRole('spinbutton', { name: /^Turns a run/ })
    expect(turns).toHaveValue(10)
    const tokens = screen.getByRole('spinbutton', { name: /^Tokens a run/ })
    expect(tokens).toHaveValue(null)
    expect(tokens).toHaveAttribute('placeholder', '50000')
    await userEvent.type(tokens, '20000')
    await userEvent.tab()
    expect(editor.draft.max_tokens_budget).toBe(20000)
    await userEvent.clear(turns)
    await userEvent.tab()
    expect(editor.draft.max_turns).toBe(0)
    const budget = screen.getByRole('spinbutton', { name: /^Cost budget/ })
    await userEvent.type(budget, '2.5')
    await userEvent.tab()
    expect(editor.draft.cost_budget_usd).toBe(2.5)
  })

  it('resets what the agent has spent once that is confirmed', async () => {
    const { updateCardAgent } = await setup(cardAgent({ config: config({ cost_spent_usd: 1.25 }) }))
    expect(screen.getByText('Spent so far: $1.25')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Reset' }))
    await waitFor(() => expect(confirmState.pending?.message).toBe('$1.25 spent so far goes back to $0.00. The run history is kept.'))
    confirmState.answer(true)
    await waitFor(() => expect(updateCardAgent).toHaveBeenCalledExactlyOnceWith('c1', config({ cost_spent_usd: 0 })))
    expect(await screen.findByText('Spent so far: $0.00')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Reset' })).toBeDisabled()
  })

  it('says the cost could not be reset', async () => {
    await setup(cardAgent({ config: config({ cost_spent_usd: 1.25 }) }), { updateCardAgent: async () => Promise.reject(new Error('offline')) })
    await userEvent.click(screen.getByRole('button', { name: 'Reset' }))
    await waitFor(() => expect(confirmState.pending).not.toBeNull())
    confirmState.answer(true)
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't reset the cost: offline"]))
  })
})
