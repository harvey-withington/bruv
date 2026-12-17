// Which engine this device's card and project chats run on (decision
// 0011): BRUV's own, or a CLI on this computer through the desktop app's
// UNCLI. It is the device's choice (UIPreferences.chat_engine), since
// UNCLI and the CLIs' sign-in are. A device that chose UNCLI but can't
// run it now keeps to BRUV's own engine and says why.
import type { LocalUncli, ShellApi, UIPreferences } from '../api/contract.gen'
import { errorMessage } from '../toast.svelte'

/** Why a device that chose UNCLI is on BRUV's own engine. */
export type UncliFallback = 'service_account' | 'failed'

export type ChatEngineChoice =
  | { engine: 'builtin'; fallback: UncliFallback | null; detail: string }
  | { engine: 'uncli'; local: LocalUncli }
  /** Chosen, and how this computer's UNCLI stands is still being read. */
  | { engine: 'pending' }

const BUILTIN: ChatEngineChoice = { engine: 'builtin', fallback: null, detail: '' }

/** The choice, from the device's setting and how its UNCLI stands. */
export function resolveChatEngine(prefs: Pick<UIPreferences, 'chat_engine'> | null, local: LocalUncli | null, error = ''): ChatEngineChoice {
  // Only the desktop app keeps device settings (a browser has none, so
  // keeps to BRUV's own engine) and runs a UNCLI.
  if (prefs?.chat_engine !== 'uncli') return BUILTIN
  if (!local && !error) return { engine: 'pending' }
  if (local?.ready) return { engine: 'uncli', local }
  if (local?.reason === 'service_account') return { engine: 'builtin', fallback: 'service_account', detail: local.account ?? '' }
  return { engine: 'builtin', fallback: 'failed', detail: error || local?.detail || '' }
}

class ChatEngineState {
  #local = $state<LocalUncli | null>(null)
  #error = $state('')
  #prefs = $state<Pick<UIPreferences, 'chat_engine'> | null>(null)

  get choice(): ChatEngineChoice {
    return resolveChatEngine(this.#prefs, this.#local, this.#error)
  }

  /** Takes the device's settings, and reads how this computer's UNCLI
   *  stands once they choose it. How it stands is read once: it starts
   *  with the app. */
  async load(shell: ShellApi | null, prefs: Pick<UIPreferences, 'chat_engine'> | null): Promise<void> {
    this.#prefs = shell ? prefs : null
    if (!shell || prefs?.chat_engine !== 'uncli' || this.#local) return
    try {
      this.#local = await shell.getLocalUncli()
      this.#error = ''
    } catch (e) {
      this.#error = errorMessage(e)
    }
  }

  /** Forgets what it read: for tests. */
  reset(): void {
    this.#local = null
    this.#error = ''
    this.#prefs = null
  }
}

export const chatEngine = new ChatEngineState()
