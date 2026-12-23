import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { AIMode, ChatRef } from '../../lib/api/contract.gen'
import { enterKey } from '../../lib/chat/enterKey.svelte'
import { CARD, PROJECT, chatOf, chatVault, turn } from '../../lib/chat/fixtures'
import { chatPanel } from '../../lib/chat/panel.svelte'
import type { SendOptions } from '../../lib/chat/session.svelte'
import { viewport } from '../../lib/viewport.svelte'
import ChatComposer from './ChatComposer.svelte'

async function setup(ref: ChatRef = CARD, options: { blocked?: boolean; running?: boolean; mode?: AIMode } = {}) {
  const { vault } = chatVault(chatOf([], { chat: ref, turn: options.running ? turn() : null }))
  const session = vault.chats.session(ref)
  await session.load()
  const onsend = vi.fn<(options: SendOptions) => void>()
  const onmode = vi.fn()
  render(ChatComposer, { session, mode: options.mode ?? 'edit', blocked: options.blocked, describedby: 'why', onsend, onmode })
  return { session, onsend, onmode, field: screen.getByRole('textbox', { name: 'Message' }) }
}

beforeEach(() => {
  localStorage.clear()
  enterKey.reload()
  chatPanel.reset()
  viewport.layout = 'wide'
})

describe('ChatComposer', () => {
  it('starts a new line on Enter when the device chose that, and sends on Ctrl+Enter', async () => {
    enterKey.set('newline')
    const { session, onsend, field } = await setup()
    expect(field).toHaveAttribute('placeholder', 'Type a message. Ctrl+Enter to send')
    expect(field).toHaveAttribute('enterkeyhint', 'enter')
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
    await userEvent.type(field, 'First line{Enter}second')
    expect(onsend).not.toHaveBeenCalled()
    expect(session.draft).toBe('First line\nsecond')
    await userEvent.type(field, '{Control>}{Enter}{/Control}')
    expect(onsend).toHaveBeenCalledExactlyOnceWith({})
  })

  it('sends on Enter unless the device chose otherwise, keeping Shift+Enter for a new line', async () => {
    const { session, onsend, field } = await setup()
    expect(field).toHaveAttribute('placeholder', 'Type a message. Enter to send, Shift+Enter for a new line')
    expect(field).toHaveAttribute('enterkeyhint', 'send')
    await userEvent.type(field, 'First line{Shift>}{Enter}{/Shift}second')
    expect(onsend).not.toHaveBeenCalled()
    expect(session.draft).toBe('First line\nsecond')
    await userEvent.type(field, '{Enter}')
    expect(onsend).toHaveBeenCalledExactlyOnceWith({})
  })

  it('starts a new line on a phone, where the button sends', async () => {
    vi.stubGlobal('matchMedia', (query: string) => ({ matches: query === '(pointer: coarse)' }))
    enterKey.reload()
    vi.unstubAllGlobals()
    viewport.layout = 'phone'
    const { session, onsend, field } = await setup()
    await userEvent.type(field, 'Hello{Enter}')
    expect(onsend).not.toHaveBeenCalled()
    expect(session.draft).toBe('Hello\n')
    await userEvent.click(screen.getByRole('button', { name: 'Send' }))
    expect(onsend).toHaveBeenCalledTimes(1)
  })

  it('shows the AI mode, and moves it on when pressed', async () => {
    const { onmode } = await setup(CARD, { mode: 'suggest' })
    const mode = screen.getByRole('button', { name: 'Suggest' })
    expect(mode).toHaveAttribute('title', 'AI proposes edits for you to approve')
    await userEvent.click(mode)
    expect(onmode).toHaveBeenCalledTimes(1)
  })

  it('has the AI fill a card in from what was typed', async () => {
    const { onsend, field } = await setup()
    const create = screen.getByRole('button', { name: 'Create with AI' })
    expect(create).toBeDisabled()
    await userEvent.type(field, 'A launch party for the beta testers')
    await userEvent.click(create)
    expect(onsend).toHaveBeenCalledExactlyOnceWith({ populate: true })
  })

  it('tells a project chat how much of the board to read', async () => {
    chatPanel.contextLevel = 'metadata'
    const { onsend, field } = await setup(PROJECT)
    expect(screen.queryByRole('button', { name: 'Create with AI' })).toBeNull()
    await userEvent.type(field, 'What is left to do?{Control>}{Enter}{/Control}')
    expect(onsend).toHaveBeenCalledExactlyOnceWith({ contextLevel: 'metadata' })
  })

  it('stays visible but off when the chat cannot be used, described by the line that says why', async () => {
    const { field } = await setup(CARD, { blocked: true })
    expect(field).toBeDisabled()
    expect(field).toHaveAttribute('aria-describedby', 'why')
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
  })

  it('lets the next message be typed while the AI answers, but not sent', async () => {
    const { session, onsend, field } = await setup(CARD, { running: true })
    await userEvent.type(field, 'And then{Control>}{Enter}{/Control}')
    expect(session.draft).toBe('And then')
    expect(onsend).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
  })
})
