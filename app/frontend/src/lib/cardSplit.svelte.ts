// The open card beside its chat, as 1.0 had it: how wide each is, kept on
// the device. The edge between them moves one into the other, so the
// dialog's outer edges stay put, and neither goes below MIN_PANE.

export const MIN_PANE = 300
export const MAIN_DEFAULT = 880
export const CHAT_DEFAULT = 380

const MAIN_KEY = 'bruv-card-main-width'
const CHAT_KEY = 'bruv-card-chat-width'

function read(key: string, fallback: number): number {
  const width = Number(localStorage.getItem(key))
  return Number.isFinite(width) && width >= MIN_PANE ? Math.round(width) : fallback
}

class CardSplit {
  main = $state(MAIN_DEFAULT)
  chat = $state(CHAT_DEFAULT)

  constructor() {
    this.reset()
  }

  /** Moves the edge so the chat is this wide (as near as the limits allow), the card giving or taking the difference. */
  resizeChat(width: number): void {
    const total = this.main + this.chat
    const chat = Math.min(total - MIN_PANE, Math.max(MIN_PANE, Math.round(width)))
    this.chat = chat
    this.main = total - chat
  }

  /** The chat at its widest, leaving the card its least. */
  get maxChat(): number {
    return this.main + this.chat - MIN_PANE
  }

  /** Keeps the widths, once a drag or a key press has ended. */
  keep(): void {
    localStorage.setItem(MAIN_KEY, String(this.main))
    localStorage.setItem(CHAT_KEY, String(this.chat))
  }

  /** Reads the device's widths again: for tests. */
  reset(): void {
    this.main = read(MAIN_KEY, MAIN_DEFAULT)
    this.chat = read(CHAT_KEY, CHAT_DEFAULT)
  }
}

export const cardSplit = new CardSplit()
