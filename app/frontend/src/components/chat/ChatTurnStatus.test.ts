import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { turn } from '../../lib/chat/fixtures'
import ChatTurnStatus from './ChatTurnStatus.svelte'

afterEach(() => vi.useRealTimers())

describe('ChatTurnStatus', () => {
  it('says how long the AI has been thinking, and stops when asked', async () => {
    const onstop = vi.fn()
    render(ChatTurnStatus, { turn: turn({ started_at: new Date(Date.now() - 8000).toISOString() }), onstop })
    const status = screen.getByRole('status', { name: 'Thinking…' })
    expect(status).toHaveTextContent('0:08')
    await userEvent.click(screen.getByRole('button', { name: 'Stop' }))
    expect(onstop).toHaveBeenCalledTimes(1)
  })

  it('shows what has been written so far and the tokens it took', () => {
    render(ChatTurnStatus, { turn: turn({ call: 2, text: 'Renaming the card', used: 1200 }), onstop: vi.fn() })
    expect(screen.getByText('Renaming the card')).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent(`~${(1200).toLocaleString()} tokens`)
  })

  it('warns once the answer is over its budget', () => {
    render(ChatTurnStatus, { turn: turn({ used: 2400, budget: 2000, over_budget: true }), onstop: vi.fn() })
    expect(screen.getByText(`Over your ${(2000).toLocaleString()}-token budget. Keep waiting or press Stop.`)).toBeInTheDocument()
  })

  it('says it is stopping, and is not pressed twice', () => {
    render(ChatTurnStatus, { turn: turn(), stopping: true, onstop: vi.fn() })
    expect(screen.getByRole('button', { name: 'Stopping…' })).toBeDisabled()
  })

  it('keeps the time moving', async () => {
    vi.useFakeTimers({ now: new Date('2027-01-01T00:00:05Z') })
    render(ChatTurnStatus, { turn: turn(), onstop: vi.fn() })
    expect(screen.getByRole('status')).toHaveTextContent('0:05')
    await vi.advanceTimersByTimeAsync(2000)
    expect(screen.getByRole('status')).toHaveTextContent('0:07')
  })
})
