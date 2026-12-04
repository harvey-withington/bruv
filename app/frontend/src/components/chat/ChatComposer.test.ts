import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ChatRef } from '../../lib/api/contract.gen'
import { CARD, PROJECT, chatOf, chatVault, turn } from '../../lib/chat/fixtures'
import { chatPanel } from '../../lib/chat/panel.svelte'
import type { SendOptions } from '../../lib/chat/session.svelte'
import { viewport } from '../../lib/viewport.svelte'
import ChatComposer from './ChatComposer.svelte'

async function setup(ref: ChatRef = CARD, options: { blocked?: string; running?: boolean } = {}) {
  const { vault } = chatVault(chatOf([], { chat: ref, turn: options.running ? turn() : null }))
  const session = vault.chats.session(ref)
  await session.load()
  const onsend = vi.fn<(options: SendOptions) => void>()
  render(ChatComposer, { session, blocked: options.blocked, onsend })
  return { session, onsend, field: screen.getByRole('textbox', { name: 'Message' }) }
}

beforeEach(() => {
  localStorage.clear()
  chatPanel.reset()
  viewport.layout = 'wide'
})

describe('ChatComposer', () => {
  it('sends on Enter, and keeps Shift+Enter for a new line', async () => {
    const { session, onsend, field } = await setup()
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
    await userEvent.type(field, 'First line{Shift>}{Enter}{/Shift}second')
    expect(onsend).not.toHaveBeenCalled()
    expect(session.draft).toBe('First line\nsecond')
    await userEvent.type(field, '{Enter}')
    expect(onsend).toHaveBeenCalledExactlyOnceWith({})
  })

  it('leaves Enter for a new line on a phone, where the button sends', async () => {
    viewport.layout = 'phone'
    const { session, onsend, field } = await setup()
    await userEvent.type(field, 'Hello{Enter}')
    expect(onsend).not.toHaveBeenCalled()
    expect(session.draft).toBe('Hello\n')
    await userEvent.click(screen.getByRole('button', { name: 'Send' }))
    expect(onsend).toHaveBeenCalledTimes(1)
  })

  it('has the AI fill a card in from what was typed', async () => {
    const { onsend, field } = await setup()
    const create = screen.getByRole('button', { name: 'Create with AI' })
    expect(create).toBeDisabled()
    await userEvent.type(field, 'A launch party for the beta testers')
    await userEvent.click(create)
    expect(onsend).toHaveBeenCalledExactlyOnceWith({ populate: true })
  })

  it('tells a project chat how much of the board to read, and remembers the choice', async () => {
    const { onsend, field } = await setup(PROJECT)
    expect(screen.queryByRole('button', { name: 'Create with AI' })).toBeNull()
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Board' }), 'Card titles only')
    expect(chatPanel.contextLevel).toBe('metadata')
    await userEvent.type(field, 'What is left to do?{Enter}')
    expect(onsend).toHaveBeenCalledExactlyOnceWith({ contextLevel: 'metadata' })
  })

  it('stays visible but off when the chat cannot be used, and says why', async () => {
    const { field } = await setup(CARD, { blocked: 'No AI model is set up yet.' })
    expect(field).toBeDisabled()
    expect(field).toHaveAccessibleDescription('No AI model is set up yet.')
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
  })

  it('lets the next message be typed while the AI answers, but not sent', async () => {
    const { session, onsend, field } = await setup(CARD, { running: true })
    await userEvent.type(field, 'And then{Enter}')
    expect(session.draft).toBe('And then')
    expect(onsend).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
  })
})
