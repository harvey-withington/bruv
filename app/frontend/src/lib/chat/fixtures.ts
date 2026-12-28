// What the chat tests share: messages, a chat, and a vault whose backend
// holds one chat and answers for it as the server would.
import { vi } from 'vitest'
import type { Chat, ChatMessage, ChatRef, ChatTurn, LLMConfig, RepoApi, ServerApi } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { ai } from '../llm/ai.svelte'
import { claude, configured, routing } from '../llm/fixtures'
import { VaultStore } from '../vault.svelte'

export const NOW = '2027-01-01T00:00:00Z'
export const CARD: ChatRef = { kind: 'card', id: 'c1' }
export const PROJECT: ChatRef = { kind: 'project', id: 'p1' }

export const message = (id: string, patch: Partial<ChatMessage> = {}): ChatMessage => ({ id, role: 'assistant', content: `Message ${id}`, timestamp: NOW, ...patch })
export const said = (id: string, content: string): ChatMessage => message(id, { role: 'user', content })
export const turn = (patch: Partial<ChatTurn> = {}): ChatTurn => ({ started_at: NOW, seq: 1, call: 1, text: '', used: 0, budget: 0, over_budget: false, ...patch })
export const chatOf = (messages: ChatMessage[] = [], patch: Partial<Chat> = {}): Chat => ({ chat: CARD, messages, turn: null, model: '', engine: 'builtin', ...patch })

export const llmConfig = (patch: Partial<LLMConfig> = {}): LLMConfig => ({ context: '', ai_mode: 'edit', min_confidence: 'medium', chat_budget_mode: 'off', chat_budget_tokens: 0, prompt_cache: '5m', chat_engine: 'builtin', uncli_runs_on: { provider: '', model: '' }, uncli_project_runs_on: { provider: '', model: '' }, uncli_carry_on: false, agents_on_cli: false, ...patch })

/** The server's AI settings as a chat reads them: a model is set up, and the AI may edit. */
export const aiServer = (patch: Partial<ServerApi> = {}): Partial<ServerApi> => ({
  getLLMStatus: async () => configured,
  getLLMConfig: async () => llmConfig(),
  getLLMRegistry: async () => ({ routing: routing(), providers: [{ id: claude.id, label: claude.label, provider: claude.provider }] }),
  ...patch,
})

/**
 * A vault holding one chat. Sending saves the message and starts an
 * answer; the other changes answer with the chat as it then is. `server`
 * is what `ai` reads.
 */
export function chatVault(start: Chat = chatOf(), repo: Partial<RepoApi> = {}, server: Partial<ServerApi> = {}) {
  const held = { chat: start }
  const getChat = vi.fn<RepoApi['getChat']>(async () => held.chat)
  const createChatMessage = vi.fn<RepoApi['createChatMessage']>(async (_ref, draft) => (held.chat = { ...held.chat, messages: [...held.chat.messages, said(`u${held.chat.messages.length + 1}`, draft.text)], turn: turn() }))
  const deleteChatTurn = vi.fn<RepoApi['deleteChatTurn']>(async () => true)
  const deleteChatMessages = vi.fn<RepoApi['deleteChatMessages']>(async () => undefined)
  const updateChatMessage = vi.fn<RepoApi['updateChatMessage']>(async (_ref, id, edit) => (held.chat = { ...held.chat, messages: held.chat.messages.map((each) => (each.id === id ? { ...each, bookmarked: edit.bookmarked === true } : each)) }))
  const updateChatModel = vi.fn<RepoApi['updateChatModel']>(async (_ref, model) => (held.chat = { ...held.chat, model }))
  const applyChatEdits = vi.fn<RepoApi['applyChatEdits']>(async (_ref, id, decision) => {
    const settle = (status: string, ids: string[]) => (each: ChatMessage): ChatMessage => (each.id === id ? { ...each, pending_edits: each.pending_edits?.map((edit) => (ids.includes(edit.id) ? { ...edit, status } : edit)) } : each)
    return (held.chat = { ...held.chat, messages: held.chat.messages.map(settle('accepted', decision.accept)).map(settle('rejected', decision.reject)) })
  })
  const backend = mockBackend({ repo: { getChat, createChatMessage, deleteChatTurn, deleteChatMessages, updateChatMessage, updateChatModel, applyChatEdits, ...repo }, server: aiServer(server) })
  const vault = new VaultStore('r1', backend.repo('r1'))
  ai.connect(backend.server)
  return {
    vault,
    backend,
    getChat,
    createChatMessage,
    deleteChatTurn,
    deleteChatMessages,
    updateChatMessage,
    updateChatModel,
    applyChatEdits,
    /** Changes what the server holds, as an answer that ended would. */
    stored: (next: Chat) => (held.chat = next),
  }
}
