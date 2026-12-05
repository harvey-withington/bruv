import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Card } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { CHAT_DEFAULT, MAIN_DEFAULT, cardSplit } from '../lib/cardSplit.svelte'
import { VaultStore } from '../lib/vault.svelte'
import CardChat from './CardChat.svelte'

const card: Card = { id: 'c1', type: '', title: 'Buy eggs', description: '', created_at: '2026-12-25T10:00:00Z', updated_at: '2026-12-25T10:00:00Z', context_level: 'project', due_date: null, tags: [], blocks: [] }

function setup() {
  const vault = new VaultStore('r1', mockBackend({ repo: { getChat: async () => ({ chat: { kind: 'card', id: 'c1' }, messages: [], turn: null, model: '', engine: 'builtin' }) } }).repo('r1'))
  const onclose = vi.fn()
  render(CardChat, { vault, detail: { card, category_ids: [] }, onclose })
  return { onclose }
}

beforeEach(() => {
  localStorage.clear()
  cardSplit.reset()
})

describe('CardChat', () => {
  it('chats about the card, and its close button closes the card', async () => {
    const { onclose } = setup()
    expect(await screen.findByText('Nothing said yet. Ask about this card, or have the AI fill it in.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Close card detail' }))
    expect(onclose).toHaveBeenCalledOnce()
  })

  it('shares the width with the card from its edge, and keeps the share', async () => {
    setup()
    const edge = screen.getByRole('slider', { name: 'Resize the card and its chat' })
    expect(edge).toHaveAttribute('max', String(MAIN_DEFAULT + CHAT_DEFAULT - 300))
    await fireEvent.input(edge, { target: { value: String(CHAT_DEFAULT + 100) } })
    expect([cardSplit.main, cardSplit.chat]).toEqual([MAIN_DEFAULT - 100, CHAT_DEFAULT + 100])
    await fireEvent.change(edge)
    expect(localStorage.getItem('bruv-card-chat-width')).toBe(String(CHAT_DEFAULT + 100))
  })
})
