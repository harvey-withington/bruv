// What the chats remember on the device: whether an open card shows its
// chat, and how much of the board a project chat is told. Where the
// project chat sits is the side panel's (lib/sidePanel.svelte).
import type { ProjectChatContextLevel } from '../api/contract.gen'

const CARD_KEY = 'bruv-card-chat-open'
const CONTEXT_KEY = 'bruv-project-chat-context'

export const CONTEXT_LEVELS: readonly ProjectChatContextLevel[] = ['all', 'metadata', 'none']

const readContext = (): ProjectChatContextLevel => CONTEXT_LEVELS.find((level) => level === localStorage.getItem(CONTEXT_KEY)) ?? 'all'

class ChatLayout {
  /** An open card shows its chat beside it. */
  card = $state(false)
  #context = $state<ProjectChatContextLevel>('all')

  constructor() {
    this.#read()
  }

  toggleCard(): void {
    this.card = !this.card
    localStorage.setItem(CARD_KEY, String(this.card))
  }

  get contextLevel(): ProjectChatContextLevel {
    return this.#context
  }

  set contextLevel(level: ProjectChatContextLevel) {
    this.#context = level
    localStorage.setItem(CONTEXT_KEY, level)
  }

  /** Reads the device's settings again: for tests. */
  reset(): void {
    this.#read()
  }

  #read(): void {
    this.card = localStorage.getItem(CARD_KEY) === 'true'
    this.#context = readContext()
  }
}

export const chatPanel = new ChatLayout()
