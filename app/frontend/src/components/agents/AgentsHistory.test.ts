import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { entry } from '../../lib/agents/fixtures'
import AgentsHistory from './AgentsHistory.svelte'

describe('AgentsHistory', () => {
  it('lists the runs of every agent, each naming its card, and opens one', async () => {
    const onopen = vi.fn<(cardId: string) => void>()
    render(AgentsHistory, { runs: [entry('r2', 'News', { card_id: 'c2', summary: 'Nothing new.', tool_calls: [{ tool: 'web_search', input: {} }] }), entry('r1', 'Fares', { status: 'failure', error: 'offline' })], onopen })
    const [header, news, fares] = screen.getAllByRole('row')
    expect(header).toHaveTextContent('Card Time Duration Tools Tokens Cost Summary')
    expect(news).toHaveTextContent('News')
    expect(news).toHaveTextContent('42s')
    expect(news).toHaveTextContent('1')
    expect(news).toHaveTextContent('$0.0120 llama3')
    expect(news).toHaveTextContent('Nothing new.')
    expect(fares).toHaveTextContent('offline')
    await userEvent.click(news!)
    expect(onopen).toHaveBeenCalledExactlyOnceWith('c2')
  })

  it('says no agent has run yet', () => {
    render(AgentsHistory, { runs: [], onopen: vi.fn() })
    expect(screen.getByText('No agent runs recorded yet.')).toBeInTheDocument()
  })
})
