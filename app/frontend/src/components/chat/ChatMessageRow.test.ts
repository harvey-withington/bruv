import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ChatMessage } from '../../lib/api/contract.gen'
import { message, said } from '../../lib/chat/fixtures'
import { messageTime } from '../../lib/chat/labels'
import { route } from '../../lib/route.svelte'
import ChatMessageRow from './ChatMessageRow.svelte'

function setup(shown: ChatMessage, options: { busy?: boolean; project?: boolean } = {}) {
  const onsettle = vi.fn<(message: ChatMessage, accept: string[], reject: string[]) => void>()
  render(ChatMessageRow, { message: shown, onsettle, ...options })
  return { onsettle }
}

const pinned = { category_id: 'todo', category_name: 'To do', breadcrumb: 'Good Egg › Apps › BRUV › To do', reason: 'It is a task', status: 'pending' }

describe('ChatMessageRow', () => {
  it('shows what the user wrote, and when', () => {
    setup(said('m1', 'Make it **bold**'))
    const mine = screen.getByRole('article', { name: 'You wrote' })
    expect(mine).toHaveClass('chat-msg-user')
    expect(mine.querySelector('strong')).toHaveTextContent('bold')
    expect(mine).toHaveTextContent(messageTime('2027-01-01T00:00:00Z'))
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
    expect(screen.getByText('· Opus')).toHaveAttribute('title', 'anthropic · the model for this kind of work')
    expect(screen.getByText(`· ${(1000).toLocaleString()} tokens · $0.02`)).toBeInTheDocument()
  })

  it('lists what the AI did, and opens a card it made', async () => {
    const opened = vi.spyOn(route, 'openCard').mockImplementation(() => undefined)
    setup(message('m3', { tool_actions: [{ tool: 'set_card_title', input: { title: 'Launch' } }, { tool: 'create_card', input: { title: 'Fresh' }, result: "Created card 'Fresh' (ID: c9)" }] }))
    expect(screen.getByText('Title: Launch')).toBeInTheDocument()
    expect(screen.getByText('Created card: Fresh')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Open card' }))
    expect(opened).toHaveBeenCalledExactlyOnceWith('c9')
    opened.mockRestore()
  })

  it('says why an answer ended unusually, and where it suggests pinning the card', () => {
    setup(message('m4', { content: 'Half an ans', notice: { code: 'cut_off', used: 900 }, pin_suggestion: pinned }))
    expect(screen.getByRole('note')).toHaveTextContent('Ran out of room and was cut off (900 tokens).')
    expect(screen.getByText('Pin suggestion')).toBeInTheDocument()
    expect(screen.getByText('Good Egg › Apps › BRUV › To do')).toBeInTheDocument()
    expect(screen.getByText('It is a task')).toBeInTheDocument()
  })

  it('says how a pin suggestion ended, and leaves it out of a project chat', () => {
    setup(message('m4', { pin_suggestion: { ...pinned, status: 'accepted' } }))
    expect(screen.getByText('Pinned')).toBeInTheDocument()
    setup(message('m5', { pin_suggestion: pinned }), { project: true })
    expect(screen.getAllByText('Pin suggestion')).toHaveLength(1)
  })

  it('shows a turn that failed as a notice alone', () => {
    setup(message('m5', { role: 'system', content: '', notice: { code: 'rate_limited', retry_after: 20 } }))
    expect(screen.getByRole('note')).toHaveTextContent('The provider asked to slow down. Try again in 20 seconds.')
  })

  it('marks a bookmarked message', () => {
    setup(message('m7', { bookmarked: true }))
    expect(screen.getByTitle('Bookmarked')).toBeInTheDocument()
  })

  it('hands the suggested edits chosen back with the message they are on', async () => {
    const suggesting = message('m8', { pending_edits: [{ id: 'e1', tool: 'set_card_title', input: {}, label: 'Rename to Launch', detail: '', status: 'pending' }] })
    const { onsettle } = setup(suggesting)
    await userEvent.click(screen.getByRole('button', { name: 'Apply' }))
    expect(onsettle).toHaveBeenCalledExactlyOnceWith(suggesting, ['e1'], [])
  })
})
