import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { turn } from '../../lib/chat/fixtures'
import ChatTurnStatus from './ChatTurnStatus.svelte'

afterEach(() => vi.useRealTimers())

describe('ChatTurnStatus', () => {
  it('says the AI is thinking, for how long, and stops when asked', async () => {
    const onstop = vi.fn()
    render(ChatTurnStatus, { turn: turn({ started_at: new Date(Date.now() - 8000).toISOString() }), onstop })
    const status = screen.getByRole('status', { name: 'The AI is answering' })
    expect(status).toHaveTextContent('Thinking…')
    expect(status).toHaveTextContent('8s')
    await userEvent.click(screen.getByRole('button', { name: 'Stop' }))
    expect(onstop).toHaveBeenCalledTimes(1)
  })

  it('shows what has been written so far and how much of the budget it took', () => {
    render(ChatTurnStatus, { turn: turn({ call: 2, text: 'Renaming the card', used: 1200, budget: 2000 }), onstop: vi.fn() })
    expect(screen.getByText('Renaming the card')).toBeInTheDocument()
    expect(screen.getByText('Working…')).toBeInTheDocument()
    expect(screen.getByText(`${(1200).toLocaleString()} of ${(2000).toLocaleString()} tokens`)).toBeInTheDocument()
  })

  it('counts what was used when there is no budget', () => {
    render(ChatTurnStatus, { turn: turn({ used: 340 }), onstop: vi.fn() })
    expect(screen.getByText('340 tokens')).toBeInTheDocument()
  })

  it('keeps the time moving', async () => {
    vi.useFakeTimers({ now: new Date('2027-01-01T00:00:05Z') })
    render(ChatTurnStatus, { turn: turn(), onstop: vi.fn() })
    expect(screen.getByRole('status')).toHaveTextContent('5s')
    await vi.advanceTimersByTimeAsync(2000)
    expect(screen.getByRole('status')).toHaveTextContent('7s')
  })
})
