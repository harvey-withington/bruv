import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ChatMessage } from '../../lib/api/contract.gen'
import { message, said } from '../../lib/chat/fixtures'
import ChatMessageRow from './ChatMessageRow.svelte'

function setup(shown: ChatMessage, busy = false) {
  const onbookmark = vi.fn<(message: ChatMessage) => void>()
  const onsettle = vi.fn<(message: ChatMessage, accept: string[], reject: string[]) => void>()
  render(ChatMessageRow, { message: shown, busy, onbookmark, onsettle })
  return { onbookmark, onsettle }
}

describe('ChatMessageRow', () => {
  it('shows what the user wrote as it was typed', () => {
    setup(said('m1', 'Make it **bold**\nplease'))
    expect(screen.getByRole('article', { name: 'You wrote' })).toHaveTextContent('Make it **bold** please')
  })

  it('shows an answer as Markdown, with the model that wrote it and what it cost', () => {
    setup(
      message('m2', {
        content: 'Done, it is **bold** now.',
        route: { model: 'claude-opus-5', model_label: 'Opus', provider: 'anthropic', source: 'task' },
        usage: { prompt_tokens: 900, completion_tokens: 100, total_tokens: 1000, calls: 1, cost_usd: 0.02 },
      }),
    )
    const answer = screen.getByRole('article', { name: 'The AI wrote' })
    expect(answer.querySelector('strong')).toHaveTextContent('bold')
    expect(screen.getByText('Opus')).toHaveAttribute('title', 'anthropic · the model for this kind of work')
    expect(screen.getByText(`${(1000).toLocaleString()} tokens · $0.02`)).toBeInTheDocument()
  })

  it('lists what the AI did, folded away', async () => {
    setup(message('m3', { tool_actions: [{ tool: 'set_card_title', input: {}, result: 'now "Launch"' }, { tool: 'add_card_tags', input: {} }] }))
    await userEvent.click(screen.getByText('Actions: 2'))
    expect(screen.getByText('Set card title: now "Launch"')).toBeInTheDocument()
    expect(screen.getByText('Add card tags')).toBeInTheDocument()
  })

  it('says why an answer ended unusually, and where it suggests filing the card', () => {
    setup(message('m4', { content: 'Half an ans', notice: { code: 'cut_off' }, pin_suggestion: { category_id: 'todo', category_name: 'To do', breadcrumb: 'Good Egg › Apps › BRUV › To do', reason: 'It is a task', status: 'pending' } }))
    expect(screen.getByRole('note')).toHaveTextContent('The reply ran out of room and was cut off.')
    expect(screen.getByText('Suggests pinning to Good Egg › Apps › BRUV › To do')).toHaveAttribute('title', 'It is a task')
  })

  it('shows a turn that failed as a notice alone', () => {
    setup(message('m5', { role: 'system', content: '', notice: { code: 'rate_limited', retry_after: 20 } }))
    expect(screen.getByRole('note')).toHaveTextContent('The provider asked to slow down. Try again in 20 seconds.')
  })

  it('bookmarks a message, and takes the bookmark off', async () => {
    const plain = message('m6')
    const { onbookmark } = setup(plain)
    await userEvent.click(screen.getByRole('button', { name: 'Bookmark this message' }))
    expect(onbookmark).toHaveBeenCalledExactlyOnceWith(plain)
  })

  it('says a bookmarked message is one', () => {
    setup(message('m7', { bookmarked: true }))
    expect(screen.getByRole('button', { name: 'Remove the bookmark' })).toHaveAttribute('aria-pressed', 'true')
  })

  it('hands the suggested changes chosen back with the message they are on', async () => {
    const suggesting = message('m8', { pending_edits: [{ id: 'e1', tool: 'set_card_title', input: {}, label: 'Rename to Launch', detail: '', status: 'pending' }] })
    const { onsettle } = setup(suggesting)
    await userEvent.click(screen.getByRole('button', { name: 'Apply (1)' }))
    expect(onsettle).toHaveBeenCalledExactlyOnceWith(suggesting, ['e1'], [])
  })
})
