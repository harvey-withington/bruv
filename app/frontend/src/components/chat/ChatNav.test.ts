import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ChatMessage } from '../../lib/api/contract.gen'
import { message, said } from '../../lib/chat/fixtures'
import ChatNav from './ChatNav.svelte'

/** A list holding a bubble per message, as ChatPanel's does. */
function listOf(messages: ChatMessage[]): HTMLElement {
  const list = document.createElement('div')
  for (const each of messages) {
    const bubble = document.createElement('article')
    bubble.className = `chat-msg chat-msg-${each.role}`
    bubble.dataset.msgId = each.id
    list.append(bubble)
  }
  document.body.append(list)
  return list
}

function setup(messages: ChatMessage[], clearable = true) {
  const onbookmark = vi.fn<(message: ChatMessage) => void>()
  const onclear = vi.fn()
  const list = listOf(messages)
  render(ChatNav, { list, messages, clearable, onbookmark, onclear })
  return { onbookmark, onclear, list }
}

beforeEach(() => {
  Element.prototype.scrollIntoView = vi.fn()
})

describe('ChatNav', () => {
  it('steps between the questions', async () => {
    const { list } = setup([said('q1', 'First'), message('a1'), said('q2', 'Second')])
    await userEvent.click(screen.getByRole('button', { name: 'Previous question' }))
    expect(Element.prototype.scrollIntoView).toHaveBeenCalledWith({ behavior: 'smooth', block: 'start' })
    expect(vi.mocked(Element.prototype.scrollIntoView).mock.contexts[0]).toBe(list.firstElementChild)
  })

  it('steps to a bookmarked question, or the last when none is left', async () => {
    const { list } = setup([{ ...said('q1', 'First'), bookmarked: true }, said('q2', 'Second')])
    await userEvent.click(screen.getByRole('button', { name: 'Next bookmark (or last question)' }))
    expect(vi.mocked(Element.prototype.scrollIntoView).mock.contexts[0]).toBe(list.lastElementChild)
  })

  it('bookmarks the question at the top of the view', async () => {
    // Nothing is laid out here, so every question starts at the top: the last of them is the one at it.
    const second = said('q2', 'Second')
    const { onbookmark } = setup([said('q1', 'First'), message('a1'), second])
    await userEvent.click(screen.getByRole('button', { name: 'Bookmark this question' }))
    expect(onbookmark).toHaveBeenCalledExactlyOnceWith(second)
  })

  it('clears the chat, offered only when there is something to clear', async () => {
    const { onclear } = setup([said('q1', 'First')])
    await userEvent.click(screen.getByRole('button', { name: 'Clear chat history' }))
    expect(onclear).toHaveBeenCalledTimes(1)
  })

  it('has no Clear on an empty chat', () => {
    setup([], false)
    expect(screen.queryByRole('button', { name: 'Clear chat history' })).toBeNull()
  })
})
