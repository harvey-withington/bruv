import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Chat, ChatRef, RepoApi, ServerApi } from '../../lib/api/contract.gen'
import { CARD, PROJECT, chatOf, chatVault, llmConfig, message, said, turn } from '../../lib/chat/fixtures'
import { chatPanel } from '../../lib/chat/panel.svelte'
import { confirmState } from '../../lib/confirm.svelte'
import { ai } from '../../lib/llm/ai.svelte'
import { toasts } from '../../lib/toast.svelte'
import ChatPanel from './ChatPanel.svelte'

function setup(start: Chat = chatOf(), options: { ref?: ChatRef; repo?: Partial<RepoApi>; server?: Partial<ServerApi> } = {}) {
  const made = chatVault(start, options.repo, options.server)
  const onclose = vi.fn()
  render(ChatPanel, { vault: made.vault, chat: options.ref ?? CARD, subject: 'Plan the launch', onclose })
  return { ...made, onclose }
}

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  localStorage.clear()
  chatPanel.reset()
  ai.disconnect()
  toasts.items = []
  confirmState.answer(false)
  Element.prototype.scrollIntoView = vi.fn()
})

describe('ChatPanel', () => {
  it('shows the chat about a card, and sends what is typed', async () => {
    const { createChatMessage, onclose } = setup(chatOf([said('m1', 'Hello'), message('m2', { content: 'Hi there.' })]))
    const panel = screen.getByRole('region', { name: 'Chat' })
    expect(within(panel).getByText('Plan the launch')).toBeInTheDocument()
    expect(await screen.findByText('Hi there.')).toBeInTheDocument()
    await userEvent.type(screen.getByRole('textbox', { name: 'Message' }), 'Add a checklist{Enter}')
    await waitFor(() => expect(createChatMessage).toHaveBeenCalledExactlyOnceWith(CARD, { text: 'Add a checklist', context_level: undefined, populate: undefined }))
    // The answer is under way: it says so, and can be stopped.
    expect(await screen.findByRole('status', { name: 'The AI is answering' })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Message' })).toHaveValue('')
    await userEvent.click(screen.getByRole('button', { name: 'Close the chat' }))
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it('shows the answer as it is written, then as it was saved', async () => {
    const { backend, stored, deleteChatTurn } = setup(chatOf([said('m1', 'Hello')], { turn: turn() }))
    await screen.findByRole('status')
    backend.feed.emit('chat.progress', { chat: CARD, seq: 2, call: 1, text: 'Hi the', used: 3, budget: 0, over_budget: false })
    expect(await screen.findByText('Hi the')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Stop' }))
    expect(deleteChatTurn).toHaveBeenCalledExactlyOnceWith(CARD)
    stored(chatOf([said('m1', 'Hello'), message('m2', { content: 'Hi the', notice: { code: 'stopped' } })]))
    backend.feed.emit('chat.changed', { chat: CARD, running: false })
    expect(await screen.findByText('Stopped.')).toBeInTheDocument()
    expect(screen.queryByRole('status')).toBeNull()
  })

  it('says a chat nobody has written in is empty, in the words for what it is about', async () => {
    setup(chatOf([], { chat: PROJECT }), { ref: PROJECT })
    expect(await screen.findByText('Nothing said yet. Ask about this project, or have the AI organise it.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Clear the chat' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Next bookmark' })).toBeDisabled()
  })

  it('keeps the field visible but off when no model is set up, and says where to add one', async () => {
    setup(chatOf(), { server: { getLLMStatus: async () => ({ configured: false, key_storage: '' }) } })
    expect(await screen.findByText('No AI model is set up yet. Add a provider and a model in Settings, under AI.')).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Message' })).toBeDisabled()
    expect(screen.getByRole('combobox', { name: 'Model for this chat' })).toBeDisabled()
  })

  it('says how the AI is allowed to act when it may not simply edit', async () => {
    setup(chatOf(), { server: { getLLMConfig: async () => llmConfig({ ai_mode: 'suggest' }) } })
    expect(await screen.findByText('Suggests')).toHaveAttribute('title', "The AI's changes wait for you to apply them. Change this in Settings, under AI.")
  })

  it('keeps what was typed when it could not be sent, and says why', async () => {
    const { createChatMessage } = setup()
    createChatMessage.mockRejectedValueOnce(new Error('the provider is unreachable'))
    const field = screen.getByRole('textbox', { name: 'Message' })
    await userEvent.type(field, 'Hello{Enter}')
    await waitFor(() => expect(messages()).toEqual(["Couldn't send the message: the provider is unreachable"]))
    expect(field).toHaveValue('Hello')
  })

  it('applies the suggested changes chosen, and says when the vault refused some', async () => {
    const edits = [{ id: 'e1', tool: 'move_card', input: {}, label: 'Move to Done', detail: '', status: 'pending' }]
    const refused: RepoApi['applyChatEdits'] = async () => chatOf([message('m1', { pending_edits: [{ ...edits[0]!, status: 'failed', error: 'Done takes only features' }] })])
    setup(chatOf([message('m1', { pending_edits: edits })]), { repo: { applyChatEdits: refused } })
    await userEvent.click(await screen.findByRole('button', { name: 'Apply (1)' }))
    expect(await screen.findByText('Done takes only features')).toBeInTheDocument()
    expect(messages()).toEqual(["Couldn't make some of the changes (1). Each says why."])
  })

  it('chooses a model for this chat alone', async () => {
    const { updateChatModel } = setup()
    const model = screen.getByRole('combobox', { name: 'Model for this chat' })
    await waitFor(() => expect(model).toBeEnabled())
    expect(model).toHaveDisplayValue('Default model')
    await userEvent.selectOptions(model, 'Opus')
    await waitFor(() => expect(updateChatModel).toHaveBeenCalledExactlyOnceWith(CARD, 'model:m-opus'))
  })

  it('bookmarks a message and jumps between the bookmarked', async () => {
    const { updateChatMessage } = setup(chatOf([message('m1', { bookmarked: true }), message('m2')]))
    await userEvent.click((await screen.findAllByRole('button', { name: 'Bookmark this message' }))[0]!)
    await waitFor(() => expect(updateChatMessage).toHaveBeenCalledExactlyOnceWith(CARD, 'm2', { bookmarked: true }))
    await userEvent.click(screen.getByRole('button', { name: 'Next bookmark' }))
    expect(Element.prototype.scrollIntoView).toHaveBeenCalled()
  })

  it('clears the chat only once the user is sure', async () => {
    const { deleteChatMessages } = setup(chatOf([said('m1', 'Hello')]))
    await screen.findByText('Hello')
    await userEvent.click(screen.getByRole('button', { name: 'Clear the chat' }))
    expect(confirmState.pending?.title).toBe('Clear the chat about Plan the launch?')
    expect(deleteChatMessages).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(deleteChatMessages).toHaveBeenCalledExactlyOnceWith(CARD))
    expect(await screen.findByText('Nothing said yet. Ask about this card, or have the AI fill it in.')).toBeInTheDocument()
  })

  it('says why the chat could not be read, and reads it again', async () => {
    const getChat = vi.fn<RepoApi['getChat']>().mockRejectedValueOnce(new Error('offline')).mockResolvedValue(chatOf([said('m1', 'Hello')]))
    setup(chatOf(), { repo: { getChat } })
    expect(await screen.findByText("Couldn't load the chat: offline")).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('Hello')).toBeInTheDocument()
    expect(getChat).toHaveBeenCalledTimes(2)
  })
})
