// Where the chats sit and what they remember on the device: the project
// chat's panel beside the board, whether an open card shows its chat, and
// how much of the board a project chat is told.
import type { ProjectChatContextLevel } from '../api/contract.gen'
import { SidePanelLayout } from '../sidePanel.svelte'

const CARD_KEY = 'bruv-card-chat-open'
const CONTEXT_KEY = 'bruv-project-chat-context'

export const CONTEXT_LEVELS: readonly ProjectChatContextLevel[] = ['all', 'metadata', 'none']

const readContext = (): ProjectChatContextLevel => CONTEXT_LEVELS.find((level) => level === localStorage.getItem(CONTEXT_KEY)) ?? 'all'

class ChatLayout extends SidePanelLayout {
  /** An open card shows its chat beside it. */
  card = $state(false)
  #context = $state<ProjectChatContextLevel>('all')

  constructor() {
    super('chat')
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

  override reset(): void {
    super.reset()
    this.#read()
  }

  #read(): void {
    this.card = localStorage.getItem(CARD_KEY) === 'true'
    this.#context = readContext()
  }
}

export const chatPanel = new ChatLayout()
