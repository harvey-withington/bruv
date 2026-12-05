import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { run } from '../../lib/agents/fixtures'
import type { AgentRun } from '../../lib/api/contract.gen'
import AgentRunRow from './AgentRunRow.svelte'

function setup(shown: AgentRun, open = false) {
  const ontoggle = vi.fn()
  render(AgentRunRow, { run: shown, open, ontoggle })
  return { ontoggle, row: screen.getByRole('button') }
}

describe('AgentRunRow', () => {
  it('says on one line how the run went, how long it took, its tools and tokens', async () => {
    const { row, ontoggle } = setup(run('r1', { tool_calls: [{ tool: 'web_search', input: {}, result: 'Searched for fares' }] }))
    expect(row).toHaveAttribute('aria-expanded', 'false')
    expect(row).toHaveTextContent('42s')
    expect(row).toHaveTextContent('1 tools')
    expect(row).toHaveTextContent(`${(1200).toLocaleString()} tok`)
    expect(row).toHaveTextContent('Bali from $85.')
    expect(screen.queryByText('Summary')).not.toBeInTheDocument()
    await userEvent.click(row)
    expect(ontoggle).toHaveBeenCalledOnce()
  })

  it('shows the summary, tokens, tools, model and cost when open', () => {
    setup(run('r1', { tool_calls: [{ tool: 'web_search', input: {} }, { tool: 'update_self', input: {} }] }), true)
    expect(screen.getByRole('button')).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByText('Summary')).toBeInTheDocument()
    expect(screen.getByText('Tokens used')).toBeInTheDocument()
    expect(screen.getByText('web_search, update_self')).toBeInTheDocument()
    expect(screen.getByText('llama3')).toBeInTheDocument()
    expect(screen.getByText('$0.0120')).toBeInTheDocument()
  })

  it('shows why a run failed, out of a JSON error too', () => {
    const { row } = setup(run('r1', { status: 'failure', summary: '', error: '{"message":"the model refused"}', tokens_used: 0, cost_usd: 0 }), true)
    expect(row).toHaveTextContent('the model refused')
    expect(screen.getByText('Error')).toBeInTheDocument()
    expect(screen.queryByText('Tokens used')).not.toBeInTheDocument()
  })

  it('says when a run left no summary', () => {
    const { row } = setup(run('r1', { summary: '', finished_at: null }))
    expect(row).toHaveTextContent('No summary')
    expect(row).toHaveTextContent('—')
  })
})
