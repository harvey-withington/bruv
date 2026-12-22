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
  render(ChatPanel, { vault: made.vault, chat: options.ref ?? CARD, onclose })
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
    expect(await screen.findByText('Hi there.')).toBeInTheDocument()
    expect(within(panel).getByText('Chat (2)')).toBeInTheDocument()
    await userEvent.type(screen.getByRole('textbox', { name: 'Message' }), 'Add a checklist{Control>}{Enter}{/Control}')
    await waitFor(() => expect(createChatMessage).toHaveBeenCalledExactlyOnceWith(CARD, { text: 'Add a checklist', context_level: undefined, populate: undefined }))
    // The answer is under way: it says so, and can be stopped.
    expect(await screen.findByRole('status', { name: 'Thinking…' })).toBeInTheDocument()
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
    expect(screen.getByRole('button', { name: 'Stopping…' })).toBeDisabled()
    stored(chatOf([said('m1', 'Hello'), message('m2', { content: 'Hi the', notice: { code: 'stopped' } })]))
    backend.feed.emit('chat.changed', { chat: CARD, running: false })
    expect(await screen.findByText('Stopped.')).toBeInTheDocument()
    expect(screen.queryByRole('status')).toBeNull()
  })

  it("says an empty chat is empty, and a project's chat is the project's", async () => {
    setup(chatOf([], { chat: PROJECT }), { ref: PROJECT })
    expect(await screen.findByText('No messages yet. Start a conversation.')).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Project Chat' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Clear chat history' })).toBeNull()
  })

  it('tells a project chat how much of the board to read, and remembers the choice', async () => {
    const { createChatMessage } = setup(chatOf([], { chat: PROJECT }), { ref: PROJECT })
    await userEvent.click(screen.getByRole('button', { name: 'Titles' }))
    expect(chatPanel.contextLevel).toBe('metadata')
    expect(screen.getByRole('button', { name: 'Titles' })).toHaveAttribute('aria-pressed', 'true')
    await userEvent.type(screen.getByRole('textbox', { name: 'Message' }), 'What is left?{Control>}{Enter}{/Control}')
    await waitFor(() => expect(createChatMessage).toHaveBeenCalledExactlyOnceWith(PROJECT, { text: 'What is left?', context_level: 'metadata', populate: undefined }))
  })

  it('keeps the field visible but off when no model is set up, and says where to add one', async () => {
    setup(chatOf(), { server: { getLLMStatus: async () => ({ configured: false, key_storage: '' }) } })
    const why = await screen.findByText('No AI model is set up yet. Add a provider and a model in Settings, under AI.')
    expect(screen.getByRole('textbox', { name: 'Message' })).toHaveAccessibleDescription(why.textContent ?? '')
    expect(screen.getByRole('textbox', { name: 'Message' })).toBeDisabled()
    expect(screen.getByRole('combobox', { name: /Model for this chat/ })).toBeDisabled()
  })

  it('moves the AI to its next mode', async () => {
    const updateLLMConfig = vi.fn<ServerApi['updateLLMConfig']>(async (edit) => llmConfig({ ai_mode: edit.ai_mode ?? 'edit' }))
    setup(chatOf(), { server: { getLLMConfig: async () => llmConfig({ ai_mode: 'suggest' }), updateLLMConfig } })
    await userEvent.click(await screen.findByRole('button', { name: 'Suggest' }))
    expect(updateLLMConfig).toHaveBeenCalledExactlyOnceWith({ ai_mode: 'chat' })
    expect(await screen.findByRole('button', { name: 'Chat' })).toHaveAttribute('title', "Chat only — AI won't modify card data")
  })

  it('keeps what was typed when it could not be sent, and says why', async () => {
    const { createChatMessage } = setup()
    createChatMessage.mockRejectedValueOnce(new Error('the provider is unreachable'))
    const field = screen.getByRole('textbox', { name: 'Message' })
    await userEvent.type(field, 'Hello{Control>}{Enter}{/Control}')
    await waitFor(() => expect(messages()).toEqual(["Couldn't send the message: the provider is unreachable"]))
    expect(field).toHaveValue('Hello')
  })

  it('applies the suggested edits chosen, and says when the vault refused some', async () => {
    const edits = [{ id: 'e1', tool: 'move_card', input: {}, label: 'Move to Done', detail: '', status: 'pending' }]
    const refused: RepoApi['applyChatEdits'] = async () => chatOf([message('m1', { pending_edits: [{ ...edits[0]!, status: 'failed', error: 'Done takes only features' }] })])
    setup(chatOf([message('m1', { pending_edits: edits })]), { repo: { applyChatEdits: refused } })
    await userEvent.click(await screen.findByRole('button', { name: 'Apply' }))
    expect(await screen.findByText('Done takes only features')).toBeInTheDocument()
    expect(messages()).toEqual(["Couldn't make some of the changes (1). Each says why."])
  })

  it('chooses a model for this chat alone', async () => {
    const { updateChatModel } = setup()
    const model = screen.getByRole('combobox', { name: /Model for this chat/ })
    await waitFor(() => expect(model).toBeEnabled())
    expect(model).toHaveDisplayValue(/^Default · /)
    await userEvent.selectOptions(model, 'Opus')
    await waitFor(() => expect(updateChatModel).toHaveBeenCalledExactlyOnceWith(CARD, 'model:m-opus'))
  })

  it('bookmarks the question in view', async () => {
    const { updateChatMessage } = setup(chatOf([said('m1', 'Hello'), message('m2')]))
    await screen.findByText('Hello')
    await userEvent.click(screen.getByRole('button', { name: 'Bookmark this question' }))
    await waitFor(() => expect(updateChatMessage).toHaveBeenCalledExactlyOnceWith(CARD, 'm1', { bookmarked: true }))
    expect(await screen.findByTitle('Bookmarked')).toBeInTheDocument()
  })

  it('clears the chat only once the user is sure', async () => {
    const { deleteChatMessages } = setup(chatOf([said('m1', 'Hello')]))
    await screen.findByText('Hello')
    await userEvent.click(screen.getByRole('button', { name: 'Clear chat history' }))
    expect(confirmState.pending?.title).toBe('Clear all chat messages? This cannot be undone.')
    expect(deleteChatMessages).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(deleteChatMessages).toHaveBeenCalledExactlyOnceWith(CARD))
    expect(await screen.findByText('No messages yet. Start a conversation.')).toBeInTheDocument()
    await waitFor(() => expect(messages()).toEqual(['Chat history cleared']))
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
