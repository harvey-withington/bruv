// One chat with the AI: a card's or a project's. It holds the messages,
// the answer in progress, and the message being typed. Sending returns as
// soon as the message is saved; the answer arrives over the vault's feed
// (`chat.progress` as it is written, `chat.changed` when it ends).
import type { ChatChanged, ChatEngine, ChatMessage, ChatProgress, ChatRef, ChatTurn, ModelRef, ProjectChatContextLevel, RepoApi } from '../api/contract.gen'
import { errorMessage } from '../toast.svelte'

export type ChatLoad = 'loading' | 'ready' | 'error'

export interface SendOptions {
  /** How much of the board a project chat is told. */
  contextLevel?: ProjectChatContextLevel
  /** A "create with AI" turn on a card: its changes are made at once. */
  populate?: boolean
}

export const chatKey = (ref: ChatRef): string => `${ref.kind}:${ref.id}`
const draftKey = (ref: ChatRef): string => `bruv-chat-draft:${chatKey(ref)}`

export class ChatSession {
  readonly ref: ChatRef
  messages = $state<ChatMessage[]>([])
  /** The answer in progress; null when the AI is not answering. */
  turn = $state<ChatTurn | null>(null)
  /** The model this chat uses in place of its task's; '' for the task's. */
  model = $state<ModelRef>('')
  engine = $state<ChatEngine>('builtin')
  loadState = $state<ChatLoad>('loading')
  error = $state('')
  /** A message is on its way to the server. */
  sending = $state(false)
  #draft = $state('')
  readonly #api: RepoApi
  // Raised by every read: an answer from before a later one is dropped.
  #reads = 0

  constructor(api: RepoApi, ref: ChatRef) {
    this.#api = api
    this.ref = ref
    this.#draft = localStorage.getItem(draftKey(ref)) ?? ''
  }

  get running(): boolean {
    return this.turn !== null
  }

  /** The message being typed, kept on the device until it is sent. */
  get draft(): string {
    return this.#draft
  }

  set draft(text: string) {
    this.#draft = text
    if (text) localStorage.setItem(draftKey(this.ref), text)
    else localStorage.removeItem(draftKey(this.ref))
  }

  #take(chat: { messages: ChatMessage[]; turn?: ChatTurn | null; model: ModelRef; engine: ChatEngine }): void {
    this.messages = chat.messages
    this.turn = chat.turn ?? null
    this.model = chat.model
    this.engine = chat.engine
  }

  async load(): Promise<void> {
    const read = ++this.#reads
    try {
      const chat = await this.#api.getChat(this.ref)
      if (read !== this.#reads) return
      this.#take(chat)
      this.loadState = 'ready'
      this.error = ''
    } catch (error) {
      if (read !== this.#reads) return
      this.error = errorMessage(error)
      if (this.loadState === 'loading') this.loadState = 'error'
    }
  }

  retry(): Promise<void> {
    this.loadState = 'loading'
    return this.load()
  }

  /** Sends what is typed. A failure is thrown, and the text is kept. */
  async send(options: SendOptions = {}): Promise<void> {
    const text = this.#draft.trim()
    if (!text || this.sending || this.running) return
    this.sending = true
    try {
      const chat = await this.#api.createChatMessage(this.ref, { text, context_level: options.contextLevel, populate: options.populate })
      this.#reads++
      this.#take(chat)
      this.draft = ''
    } finally {
      this.sending = false
    }
  }

  /** Stops the answer. What was written so far is kept, marked as stopped. */
  async stop(): Promise<void> {
    await this.#api.deleteChatTurn(this.ref)
  }

  async clear(): Promise<void> {
    await this.#api.deleteChatMessages(this.ref)
    this.#reads++
    this.messages = []
    this.turn = null
  }

  async bookmark(message: ChatMessage): Promise<void> {
    this.#take(await this.#api.updateChatMessage(this.ref, message.id, { bookmarked: !message.bookmarked }))
  }

  /** Settles suggested changes: the accepted are made, the rejected dropped. Resolves the message as it is afterwards. */
  async settle(messageId: string, accept: string[], reject: string[]): Promise<ChatMessage | undefined> {
    this.#take(await this.#api.applyChatEdits(this.ref, messageId, { accept, reject }))
    return this.messages.find((message) => message.id === messageId)
  }

  async setModel(model: ModelRef): Promise<void> {
    this.#take(await this.#api.updateChatModel(this.ref, model))
  }

  // ---- the feed ------------------------------------------------------------

  progress(event: ChatProgress): void {
    if (this.turn && event.seq < this.turn.seq) return
    this.turn = { started_at: this.turn?.started_at ?? new Date().toISOString(), seq: event.seq, call: event.call, text: event.text, used: event.used, budget: event.budget, over_budget: event.over_budget }
  }

  changed(event: ChatChanged): void {
    // An answer started on another device shows as one here; one that ended is read with what it wrote.
    if (!event.running || !this.turn) void this.load()
  }
}

/** The chats of the open vault, each made the first time it is opened. */
export class Chats {
  readonly #api: RepoApi
  readonly #open = new Map<string, ChatSession>()

  constructor(api: RepoApi) {
    this.#api = api
  }

  session(ref: ChatRef): ChatSession {
    let session = this.#open.get(chatKey(ref))
    if (!session) {
      session = new ChatSession(this.#api, ref)
      this.#open.set(chatKey(ref), session)
    }
    return session
  }

  progress(event: ChatProgress): void {
    this.#open.get(chatKey(event.chat))?.progress(event)
  }

  changed(event: ChatChanged): void {
    this.#open.get(chatKey(event.chat))?.changed(event)
  }
}
