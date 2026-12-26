// Which engine this device's card and project chats run on (decision
// 0011): BRUV's own, or a CLI through UNCLI. In the desktop app that is
// the device's choice (UIPreferences.chat_engine): this computer's own
// UNCLI, whose CLIs and sign-in are this computer's, or the UNCLI of the
// server the window shows, as a phone's. A browser or a phone has no CLI:
// it chats through the server's UNCLI when the server's AI settings offer
// it (LLMConfig.chat_engine). A chat that should run on UNCLI but can't
// now keeps to BRUV's own engine and says why.
import type { LocalUncli, ServerApi, ServerUncli, SettingsKind, ShellApi, UIPreferences, UncliProvider } from '../api/contract.gen'
import { errorMessage } from '../toast.svelte'

/** Why a chat that should be on UNCLI is on BRUV's own engine. */
export type UncliFallback = 'service_account' | 'failed' | 'not_shared'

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
  /** The CLIs there, each ready or why not. */
  listProviders(): Promise<UncliProvider[]>
}

export type ChatEngineChoice =
  | { engine: 'builtin'; fallback: UncliFallback | null; host: UncliHost; detail: string }
  | { engine: 'uncli'; place: UncliPlace }
  /** Chosen, and how its UNCLI stands is still being read. */
  | { engine: 'pending' }

const BUILTIN: ChatEngineChoice = { engine: 'builtin', fallback: null, host: 'device', detail: '' }

/** How a UNCLI stands, the desktop's own or the server's. */
type UncliStatus = Pick<LocalUncli, 'ready' | 'reason' | 'account' | 'detail'>

type DevicePrefs = Pick<UIPreferences, 'chat_engine'>

function fallback(host: UncliHost, status: UncliStatus | null, error: string): ChatEngineChoice {
  if (status?.reason === 'service_account') return { engine: 'builtin', fallback: 'service_account', host, detail: status.account ?? '' }
  return { engine: 'builtin', fallback: 'failed', host, detail: error || status?.detail || '' }
}

/** The desktop app's choice of its own UNCLI, from how this computer's stands. */
export function resolveDeviceEngine(prefs: DevicePrefs | null, shell: ShellApi, local: LocalUncli | null, error = ''): ChatEngineChoice {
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
      listProviders: () => shell.listLocalUncliProviders(),
    },
  }
}

/** Where this device reaches its server, with its own token. */
export interface ServerReach {
  url: string
  token: string
}

/**
 * The server's UNCLI, from whether it offers it and how it stands: a
 * browser's chats, or a desktop app's that chose it (`chosen`). A server
 * that doesn't offer it leaves a browser on BRUV's own engine with nothing
 * to say, as it chose nothing; a desktop app that chose it is told why.
 */
export function resolveServerEngine(server: ServerApi, reach: ServerReach, status: ServerUncli | null, error = '', chosen = false): ChatEngineChoice {
  if (!status && !error) return { engine: 'pending' }
  if (!status?.offered) {
    if (!chosen) return BUILTIN // a server that can't say keeps to BRUV's own, as one that doesn't offer it
    return error ? fallback('server', null, error) : { engine: 'builtin', fallback: 'not_shared', host: 'server', detail: '' }
  }
  if (!status.ready) return fallback('server', status, error)
  return {
    engine: 'uncli',
    place: {
      host: 'server',
      url: `${reach.url}/uncli`,
      token: reach.token,
      getChat: (meta) => server.getUncliChat(meta),
      setChat: (meta, session) => server.updateUncliChat(meta, session),
      listProviders: () => server.listUncliProviders(),
    },
  }
}

class ChatEngineState {
  #local = $state<LocalUncli | null>(null)
  #localError = $state('')
  #remote = $state<ServerUncli | null>(null)
  #remoteError = $state('')
  #prefs = $state<DevicePrefs | null>(null)
  #shell = $state.raw<ShellApi | null>(null)
  #server = $state.raw<ServerApi | null>(null)
  #reach: ServerReach | null = null

  get choice(): ChatEngineChoice {
    const onServer = !this.#shell || this.#prefs?.chat_engine === 'server'
    if (onServer && this.#server && this.#reach) return resolveServerEngine(this.#server, this.#reach, this.#remote, this.#remoteError, !!this.#shell)
    if (this.#shell) return resolveDeviceEngine(this.#prefs, this.#shell, this.#local, this.#localError)
    return BUILTIN
  }

  /** In the desktop app: takes the device's settings, and reads how the
   *  UNCLI they choose stands: this computer's, once (it starts with the
   *  app), or the server's, as a browser does. */
  async loadDevice(shell: ShellApi, prefs: DevicePrefs | null, server: ServerApi | null, reach: ServerReach): Promise<void> {
    this.#shell = shell
    this.#prefs = prefs
    if (prefs?.chat_engine === 'server' && server) return this.#attach(server, reach)
    if (prefs?.chat_engine !== 'uncli' || this.#local) return
    try {
      this.#local = await shell.getLocalUncli()
      this.#localError = ''
    } catch (e) {
      this.#localError = errorMessage(e)
    }
  }

  /** In a browser: reads whether the server offers its UNCLI, once, and
   *  again when its AI settings change (settingsChanged). */
  async loadServer(server: ServerApi, reach: ServerReach): Promise<void> {
    this.#shell = null
    await this.#attach(server, reach)
  }

  async #attach(server: ServerApi, reach: ServerReach): Promise<void> {
    if (this.#server === server) return
    this.#server = server
    this.#reach = reach
    this.#remote = null
    this.#remoteError = ''
    await this.#readServer()
  }

  async #readServer(): Promise<void> {
    const server = this.#server
    if (!server) return
    try {
      const status = await server.getUncli()
      if (server !== this.#server) return
      this.#remote = status
      this.#remoteError = ''
    } catch (e) {
      if (server === this.#server) this.#remoteError = errorMessage(e)
    }
  }

  /** Some of the server's settings changed: whether it offers its UNCLI is read again. */
  settingsChanged(kind: SettingsKind): void {
    if (kind === 'llm_config' && this.#server) void this.#readServer()
  }

  /** Forgets what it read: when the window connects afresh, and for tests. */
  reset(): void {
    this.#local = null
    this.#localError = ''
    this.#remote = null
    this.#remoteError = ''
    this.#prefs = null
    this.#shell = null
    this.#server = null
    this.#reach = null
  }
}

export const chatEngine = new ChatEngineState()
