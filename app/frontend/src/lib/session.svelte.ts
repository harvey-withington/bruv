// The window's session: the backend it is connected to, the vaults that
// backend knows, and the one that is open. Which vault was open last is
// remembered per device.
import { access } from './access.svelte'
import type { Backend } from './api/client'
import { forgetDevice } from './api/connection'
import type { BuildInfo, RepoDraft, RepoEdit, RepoInfo, ServerApi, SettingsKind, ShellApi } from './api/contract.gen'
import { devicePreferences } from './devicePreferences.svelte'
import { ai } from './llm/ai.svelte'
import { notifications } from './notifications.svelte'
import { offline, offlineView, withOffline, workingOffline } from './offline.svelte'
import { VaultStore, type MachineEvent } from './vault.svelte'

export const LAST_REPO_KEY = 'bruv-last-repo'

class Session {
  #backend: Backend | null = null
  readonly #settingsListeners = new Set<(kind: SettingsKind) => void>()

  build = $state<BuildInfo | null>(null)
  repos = $state<RepoInfo[]>([])
  vault = $state<VaultStore | null>(null)
  /** This browser is not a paired device: the connect screen stands in for the app. */
  unpaired = $state(false)

  /** True in the desktop app. */
  get desktop(): boolean {
    return this.#backend?.shell != null
  }

  /** True in the desktop app using its own server: the vaults' folders are on this computer. */
  get local(): boolean {
    return this.#backend?.local ?? false
  }

  /** What the saved server in use is called; '' on the app's own server and in a browser. */
  get serverName(): string {
    return this.#backend?.serverName ?? ''
  }

  /** Where the server in use is; '' before there is one. */
  get serverUrl(): string {
    return this.#backend?.url ?? ''
  }

  /** Tries the server again now, without waiting for the feeds to do so themselves. */
  reconnect(): void {
    this.#backend?.reconnect()
  }

  /** Connects the window afresh: App sets it, and it is called once another server is chosen. */
  restart: () => Promise<void> = async () => {}

  /** The server's own API (notifications, settings), once connected. */
  get server(): ServerApi | null {
    return this.#backend?.server ?? null
  }

  /** The desktop shell, which keeps this device's settings; null in a browser. */
  get shell(): ShellApi | null {
    return this.#backend?.shell ?? null
  }

  /** Calls the listener whenever some of the server's settings change, here or on another device; the result stops it. */
  onSettingsChanged(listener: (kind: SettingsKind) => void): () => void {
    this.#settingsListeners.add(listener)
    return () => this.#settingsListeners.delete(listener)
  }

  // What the open vault's feed says about the server rather than the vault.
  #onMachineEvent(event: MachineEvent): void {
    if (event.topic === 'notification.created') notifications.created(event.payload)
    else if (event.topic === 'notifications.changed') notifications.changed()
    else {
      ai.settingsChanged(event.payload.kind)
      for (const listener of this.#settingsListeners) listener(event.payload.kind)
    }
  }

  /** Connects the session to a backend and opens the vault used last. */
  async start(backend: Backend): Promise<void> {
    this.close()
    this.#backend = backend
    notifications.connect(backend.server)
    ai.connect(backend.server)
    void devicePreferences.load(backend.shell)
    const [build, repos] = await Promise.all([backend.server.getBuildInfo(), backend.server.listRepos()])
    this.build = build
    this.repos = repos
    access.attach(backend)
    const usable = repos.filter((repo) => !repo.disabled)
    const last = localStorage.getItem(LAST_REPO_KEY)
    const first = usable.find((repo) => repo.id === last) ?? usable[0]
    if (first) this.open(first.id)
  }

  /**
   * Opens the vault used last with its server out of reach, on the cards
   * this device keeps of it. Nothing else of the server is to be had: the
   * app shows those cards, and starts afresh once the server is back.
   */
  async startOffline(backend: Backend, repoId: string): Promise<void> {
    this.close()
    this.#backend = backend
    this.vault = new VaultStore(repoId, await workingOffline(backend, repoId), (event) => this.#onMachineEvent(event))
    void this.vault.loadTree()
    void this.vault.loadCatalog()
  }

  /** Opens a vault, closing the one that was open. */
  open(repoId: string): void {
    if (!this.#backend || this.vault?.repoId === repoId) return
    this.vault?.close()
    this.vault = new VaultStore(repoId, withOffline(this.#backend, repoId), (event) => this.#onMachineEvent(event))
    localStorage.setItem(LAST_REPO_KEY, repoId)
    void this.vault.loadTree()
    void this.vault.loadCatalog()
    void this.vault.unfiled.refresh()
  }

  /** Adds a vault (a new one, or the one already in the folder) and opens it. */
  async createRepo(draft: RepoDraft): Promise<RepoInfo> {
    if (!this.#backend) throw new Error('no backend')
    const repo = await this.#backend.server.createRepo(draft)
    this.repos = [...this.repos, repo]
    this.open(repo.id)
    return repo
  }

  /** Changes a vault's name or description. */
  async updateRepo(id: string, edit: RepoEdit): Promise<void> {
    if (!this.#backend) throw new Error('no backend')
    const updated = await this.#backend.server.updateRepo(id, edit)
    this.repos = this.repos.map((repo) => (repo.id === id ? updated : repo))
  }

  get repo(): RepoInfo | null {
    return this.repos.find((repo) => repo.id === this.vault?.repoId) ?? null
  }

  close(): void {
    this.vault?.close()
    this.vault = null
    this.repos = []
    this.build = null
    this.#backend = null
    this.unpaired = false
    offline.detach()
    offlineView.close()
    access.detach()
    notifications.disconnect()
    ai.disconnect()
  }

  /** Forgets this browser's token and goes back to the connect screen: it was unpaired, here or elsewhere. */
  signOut(): void {
    forgetDevice()
    this.close()
    this.unpaired = true
  }
}

export const session = new Session()
