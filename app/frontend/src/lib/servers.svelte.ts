// The servers the desktop app can use: its own, and any other BRUV Server
// it has been paired with. The list is kept by the desktop shell, on this
// device; choosing another server connects the window afresh.
import type { ConnectionInfo, ShellApi } from './api/contract.gen'
import { getVersion, PROTOCOL, type Paired } from './api/pairing'
import { t } from './i18n'
import { errorMessage, showToast } from './toast.svelte'

export type ServersState = 'idle' | 'loading' | 'ready' | 'failed'

/**
 * A server's address as it is kept: `http://` unless a scheme is given
 * (what BRUV Server speaks unless something in front adds HTTPS), and no
 * slash at the end. '' when it is not an address at all.
 */
export function cleanServerUrl(text: string): string {
  const trimmed = text.trim()
  if (!trimmed) return ''
  try {
    const url = new URL(/^[a-z][a-z0-9+.-]*:\/\//i.test(trimmed) ? trimmed : `http://${trimmed}`)
    if ((url.protocol !== 'http:' && url.protocol !== 'https:') || !url.host) return ''
    return `${url.protocol}//${url.host}`
  } catch {
    return ''
  }
}

/** The calls the list makes beyond the shell's, so a test can stand in for them. */
export interface ServersDeps {
  getVersion: typeof getVersion
}

export class ServerList {
  servers = $state<ConnectionInfo[]>([])
  /** The id of the saved server in use; '' is this computer's own. */
  active = $state('')
  state = $state<ServersState>('idle')
  error = $state('')
  /** The server being switched to, while the window connects to it. */
  switching = $state<string | null>(null)

  readonly #shell: ShellApi | null
  readonly #restart: () => Promise<void>
  readonly #renamed: (id: string, name: string) => void
  readonly #deps: ServersDeps

  /** `renamed` is told of a server renamed here, so that the app calls it so at once. */
  constructor(shell: ShellApi | null, restart: () => Promise<void>, deps: ServersDeps = { getVersion }, renamed: (id: string, name: string) => void = () => {}) {
    this.#shell = shell
    this.#restart = restart
    this.#renamed = renamed
    this.#deps = deps
  }

  /** True in the desktop app, the only place there is a list to keep. */
  get available(): boolean {
    return this.#shell != null
  }

  async load(): Promise<void> {
    if (!this.#shell) return
    this.state = 'loading'
    try {
      const list = await this.#shell.listConnections()
      this.servers = list.connections
      this.active = list.active
      this.state = 'ready'
    } catch (error) {
      this.error = errorMessage(error)
      this.state = 'failed'
    }
  }

  /**
   * Asks the server at an address what it is, before anything is typed
   * for it. Throws, in words for the form, when it can't be reached or
   * speaks another version of the API.
   */
  async check(url: string): Promise<void> {
    const version = await this.#deps.getVersion(url)
    if (version.protocol !== PROTOCOL) throw new Error(t('servers.error.protocol', { version: version.version }))
  }

  /** Saves a server this device has just been paired with. */
  async add(url: string, device: Paired): Promise<ConnectionInfo | undefined> {
    return this.#attempt('servers.error.add', async (shell) => {
      const saved = await shell.createConnection({ name: '', url, device_token: device.device_token })
      this.servers = [...this.servers.filter((server) => server.id !== saved.id), saved]
      return saved
    })
  }

  async rename(id: string, name: string): Promise<void> {
    await this.#attempt('servers.error.rename', async (shell) => {
      const saved = await shell.updateConnection(id, { name })
      this.servers = this.servers.map((server) => (server.id === id ? saved : server))
      this.#renamed(id, saved.name)
    })
  }

  /** Forgets a saved server. Forgetting the one in use goes back to this computer's own. */
  async remove(id: string): Promise<void> {
    const wasActive = this.active === id
    const done = await this.#attempt('servers.error.remove', async (shell) => {
      await shell.deleteConnection(id)
      this.servers = this.servers.filter((server) => server.id !== id)
      return true
    })
    if (done && wasActive) {
      this.active = ''
      await this.#restart()
    }
  }

  /** Uses a saved server, or this computer's own for '', and connects the window to it. */
  async use(id: string): Promise<void> {
    if (id === this.active || this.switching !== null) return
    this.switching = id
    const done = await this.#attempt('servers.error.use', async (shell) => {
      await shell.updateActiveConnection(id)
      this.active = id
      return true
    })
    if (done) await this.#restart()
    this.switching = null
  }

  async #attempt<T>(failKey: string, change: (shell: ShellApi) => Promise<T>): Promise<T | undefined> {
    if (!this.#shell) return undefined
    try {
      return await change(this.#shell)
    } catch (error) {
      showToast(t(failKey, { error: errorMessage(error) }), 'error')
      return undefined
    }
  }
}
