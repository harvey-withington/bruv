// What Enter does in a chat's message box, as UNCLI's own setting:
// "newline" (the default), where Enter starts a new line and Ctrl+Enter
// or the Send button sends; or "send", where Enter sends and Shift+Enter
// starts a new line. One choice for both of BRUV's chats, its own
// (ChatComposer) and UNCLI's (given as its host's `enter`), on a desktop
// and a phone alike. This device's own, kept by the browser like the theme,
// and applied at once.

export type EnterKey = 'newline' | 'send'

export const ENTER_KEYS: readonly EnterKey[] = ['newline', 'send']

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
  return localStorage.getItem(ENTER_KEY_KEY) === 'send' ? 'send' : 'newline'
}

class EnterKeyState {
  choice = $state<EnterKey>(stored())

  set(choice: EnterKey): void {
    this.choice = choice
    if (choice === 'newline') localStorage.removeItem(ENTER_KEY_KEY)
    else localStorage.setItem(ENTER_KEY_KEY, choice)
  }

  /** Reads the stored choice again: for tests. */
  reload(): void {
    this.choice = stored()
  }
}

export const enterKey = new EnterKeyState()
