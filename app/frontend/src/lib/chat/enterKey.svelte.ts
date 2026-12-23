// What Enter does in a chat's message box, as UNCLI's own setting: "send",
// where Enter sends and Shift+Enter starts a new line; or "newline", where
// Enter starts a new line and Ctrl+Enter or the Send button sends. By
// default Enter sends, except on a touch screen, whose keyboard has no
// practical Shift+Enter. One choice for both of BRUV's chats, its own
// (ChatComposer) and UNCLI's (given as its host's `enter`). This device's
// own, kept by the browser like the theme, and applied at once.

import { touchScreen } from '../touch'

export type EnterKey = 'newline' | 'send'

export const ENTER_KEYS: readonly EnterKey[] = ['send', 'newline']

export const ENTER_KEY_KEY = 'bruv-enter-key'

/** The keys of a keydown in the message box that decide whether it sends. */
export type EnterPress = Pick<KeyboardEvent, 'key' | 'shiftKey' | 'ctrlKey' | 'metaKey' | 'isComposing'>

/** Whether a key pressed in the message box sends what is typed: Ctrl+Enter (or ⌘+Enter) always does; Enter alone only when Enter sends. */
export function sendsOn(choice: EnterKey, press: EnterPress): boolean {
  if (press.key !== 'Enter' || press.isComposing) return false
  if (press.ctrlKey || press.metaKey) return true
  return choice === 'send' && !press.shiftKey
}

function stored(): EnterKey {
  const kept = localStorage.getItem(ENTER_KEY_KEY)
  return ENTER_KEYS.find((choice) => choice === kept) ?? (touchScreen() ? 'newline' : 'send')
}

class EnterKeyState {
  choice = $state<EnterKey>(stored())

  set(choice: EnterKey): void {
    this.choice = choice
    localStorage.setItem(ENTER_KEY_KEY, choice)
  }

  /** Reads the stored choice again: for tests. */
  reload(): void {
    this.choice = stored()
  }
}

export const enterKey = new EnterKeyState()
