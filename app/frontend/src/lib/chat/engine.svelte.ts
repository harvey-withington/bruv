// Which engine this device's card and project chats run on (decision
// 0011): BRUV's own, or a CLI through UNCLI. In the desktop app that is
// the device's choice (UIPreferences.chat_engine), on this computer's own
// UNCLI, since its CLIs and their sign-in are this computer's. A browser
// or a phone has no CLI: it chats through the server's UNCLI when the
// server's AI settings offer it (LLMConfig.chat_engine). A chat that
// should run on UNCLI but can't now keeps to BRUV's own engine and says
// why.
import type { LocalUncli, ServerApi, ServerUncli, SettingsKind, ShellApi, UIPreferences } from '../api/contract.gen'
import { errorMessage } from '../toast.svelte'

/** Why a chat that should be on UNCLI is on BRUV's own engine. */
export type UncliFallback = 'service_account' | 'failed'

/** Whose UNCLI a chat runs on: this computer's, or the server's. */
export type UncliHost = 'device' | 'server'

/** Where a UNCLI is reached. */
export interface UncliReach {
  /** UNCLI's address, for <uncli-chat src>. */
  url: string
  /** The token BRUV's sign-in in front of it wants. */
  token: string
}

/** Where a chat's UNCLI is, and where its sessions are recorded. */
export interface UncliPlace extends UncliReach {
  host: UncliHost
  /** The session that is a chat's, by its meta; '' for none yet. */
  getChat(meta: string): Promise<string>
  /** Records a session as a chat's; '' forgets it. */
  setChat(meta: string, session: string): Promise<void>
}

export type ChatEngineChoice =
  | { engine: 'builtin'; fallback: UncliFallback | null; host: UncliHost; detail: string }
  | { engine: 'uncli'; place: UncliPlace }
  /** Chosen, and how its UNCLI stands is still being read. */
  | { engine: 'pending' }

const BUILTIN: ChatEngineChoice = { engine: 'builtin', fallback: null, host: 'device', detail: '' }

/** How a UNCLI stands, the desktop's own or the server's. */
type UncliStatus = Pick<LocalUncli, 'ready' | 'reason' | 'account' | 'detail'>

function fallback(host: UncliHost, status: UncliStatus | null, error: string): ChatEngineChoice {
  if (status?.reason === 'service_account') return { engine: 'builtin', fallback: 'service_account', host, detail: status.account ?? '' }
  return { engine: 'builtin', fallback: 'failed', host, detail: error || status?.detail || '' }
}

/** The desktop app's choice, from the device's setting and how this computer's UNCLI stands. */
export function resolveDeviceEngine(prefs: Pick<UIPreferences, 'chat_engine'> | null, shell: ShellApi, local: LocalUncli | null, error = ''): ChatEngineChoice {
  if (prefs?.chat_engine !== 'uncli') return BUILTIN
  if (!local && !error) return { engine: 'pending' }
  if (!local?.ready) return fallback('device', local, error)
  return {
    engine: 'uncli',
    place: {
      host: 'device',
      url: local.url,
      token: local.token,
      getChat: (meta) => shell.getLocalUncliChat(meta),
      setChat: (meta, session) => shell.updateLocalUncliChat(meta, session),
    },
  }
}

/** Where a browser reaches its server, with its own token. */
export interface ServerReach {
  url: string
  token: string
}

/** A browser's choice, from whether the server offers its UNCLI and how it stands. */
export function resolveServerEngine(server: ServerApi, reach: ServerReach, status: ServerUncli | null, error = ''): ChatEngineChoice {
  if (!status && !error) return { engine: 'pending' }
  // A server that can't say keeps to BRUV's own, as one that doesn't offer it.
  if (!status?.offered) return BUILTIN
  if (!status.ready) return fallback('server', status, error)
  return {
    engine: 'uncli',
    place: {
      host: 'server',
      url: `${reach.url}/uncli`,
      token: reach.token,
      getChat: (meta) => server.getUncliChat(meta),
      setChat: (meta, session) => server.updateUncliChat(meta, session),
    },
  }
}

class ChatEngineState {
  #local = $state<LocalUncli | null>(null)
  #remote = $state<ServerUncli | null>(null)
  #error = $state('')
  #prefs = $state<Pick<UIPreferences, 'chat_engine'> | null>(null)
  #shell = $state.raw<ShellApi | null>(null)
  #server = $state.raw<ServerApi | null>(null)
  #reach: ServerReach | null = null

  get choice(): ChatEngineChoice {
    if (this.#shell) return resolveDeviceEngine(this.#prefs, this.#shell, this.#local, this.#error)
    if (this.#server && this.#reach) return resolveServerEngine(this.#server, this.#reach, this.#remote, this.#error)
    return BUILTIN
  }

  /** In the desktop app: takes the device's settings, and reads how this
   *  computer's UNCLI stands once they choose it. That is read once: it
   *  starts with the app. */
  async loadDevice(shell: ShellApi, prefs: Pick<UIPreferences, 'chat_engine'> | null): Promise<void> {
    this.#shell = shell
    this.#prefs = prefs
    if (prefs?.chat_engine !== 'uncli' || this.#local) return
    try {
      this.#local = await shell.getLocalUncli()
      this.#error = ''
    } catch (e) {
      this.#error = errorMessage(e)
    }
  }

  /** In a browser: reads whether the server offers its UNCLI, once, and
   *  again when its AI settings change (settingsChanged). */
  async loadServer(server: ServerApi, reach: ServerReach): Promise<void> {
    if (this.#server === server) return
    this.#shell = null
    this.#server = server
    this.#reach = reach
    this.#remote = null
    this.#error = ''
    await this.#readServer()
  }

  async #readServer(): Promise<void> {
    const server = this.#server
    if (!server) return
    try {
      const status = await server.getUncli()
      if (server !== this.#server) return
      this.#remote = status
      this.#error = ''
    } catch (e) {
      if (server === this.#server) this.#error = errorMessage(e)
    }
  }

  /** Some of the server's settings changed: whether it offers its UNCLI is read again. */
  settingsChanged(kind: SettingsKind): void {
    if (kind === 'llm_config' && this.#server && !this.#shell) void this.#readServer()
  }

  /** Forgets what it read: when the window connects afresh, and for tests. */
  reset(): void {
    this.#local = null
    this.#remote = null
    this.#error = ''
    this.#prefs = null
    this.#shell = null
    this.#server = null
    this.#reach = null
  }
}

export const chatEngine = new ChatEngineState()
