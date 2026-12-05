import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { run } from '../../lib/agents/fixtures'
import AgentRunRow from './AgentRunRow.svelte'

describe('AgentRunRow', () => {
  it('is one line until it is opened', async () => {
    render(AgentRunRow, { run: run('r1', { tool_calls: [{ tool: 'web_search', input: {}, result: 'Searched for fares' }] }) })
    const head = screen.getByRole('button', { name: /Succeeded/ })
    expect(head).toHaveAttribute('aria-expanded', 'false')
    expect(head).toHaveTextContent('Bali from $85.')
    expect(screen.queryByText('Took')).not.toBeInTheDocument()
    await userEvent.click(head)
    expect(head).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByText('42s')).toBeInTheDocument()
    expect(screen.getByText('llama3')).toBeInTheDocument()
    expect(screen.getByText(`${(1200).toLocaleString()} tokens · $0.01`)).toBeInTheDocument()
    expect(screen.getByText('Tools used (1)')).toBeInTheDocument()
    expect(screen.getByText('Web search: Searched for fares')).toBeInTheDocument()
  })

  it('shows why a run failed', async () => {
    render(AgentRunRow, { run: run('r1', { status: 'failure', summary: '', error: 'the model refused', tokens_used: 0, cost_usd: 0 }) })
    const head = screen.getByRole('button', { name: /Failed/ })
    expect(head).toHaveTextContent('the model refused')
    await userEvent.click(head)
    expect(screen.getByRole('alert')).toHaveTextContent('the model refused')
    expect(screen.queryByText('Used')).not.toBeInTheDocument()
  })

  it('names the card and goes to its agent where runs of several are listed', async () => {
    const onopencard = vi.fn()
    render(AgentRunRow, { run: run('r1', { summary: '' }), cardTitle: 'Fares', onopencard })
    const head = screen.getByRole('button', { name: /Fares/ })
    expect(head).toHaveTextContent('No summary')
    await userEvent.click(head)
    await userEvent.click(screen.getByRole('button', { name: 'Open the agent' }))
    expect(onopencard).toHaveBeenCalledOnce()
  })
})
