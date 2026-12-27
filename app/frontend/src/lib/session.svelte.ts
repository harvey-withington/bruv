// The window's session: the backend it is connected to, the vaults that
// backend knows, and the one that is open. Which vault was open last is
// remembered per device.
import { access, type MachineEvent } from './access.svelte'
import type { Backend } from './api/client'
import { forgetDevice } from './api/connection'
import { chatEngine } from './chat/engine.svelte'
import type { BuildInfo, RepoDraft, RepoEdit, RepoInfo, ServerApi, ServerIdentity, SettingsKind, ShellApi } from './api/contract.gen'
import { deleteLocalChats } from './chat/localChats'
import { devicePreferences } from './devicePreferences.svelte'
import { nameComputers, t } from './i18n'
import { ai } from './llm/ai.svelte'
import { notifications } from './notifications.svelte'
import { offline, offlineView, withOffline, workingOffline } from './offline.svelte'
import { profile } from './profile.svelte'
import { hostOf, thisPC } from './serverNames'
import { updates } from './updates.svelte'
import { VaultStore } from './vault.svelte'
import { reportWindowFocus } from './windowFocus'

export const LAST_REPO_KEY = 'bruv-last-repo'

/** Every group of the server's settings: all of them are read again when some of the feed was missed. */
const SETTINGS_KINDS = Object.keys({
  llm_accounts: true,
  llm_config: true,
  llm_routing: true,
  notify_config: true,
  preferences: true,
  profile: true,
} satisfies Record<SettingsKind, true>) as SettingsKind[]

class Session {
  #backend: Backend | null = null
  #stopFocus: (() => void) | null = null
  readonly #settingsListeners = new Set<(kind: SettingsKind) => void>()

  build = $state<BuildInfo | null>(null)
  /** What the server says it is called; null until it has, and on one too old to say. */
  identity = $state<ServerIdentity | null>(null)
  /** What this device calls the saved server in use. */
  #savedName = $state('')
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

  /** The server in use by name: what this device calls it, else what it calls itself, else its host. */
  get serverLabel(): string {
    if (this.local) return this.localName || t('servers.local')
    return this.#savedName || this.identity?.name || hostOf(this.serverUrl)
  }

  /** The same for a sentence, marking the desktop app's own as this PC. */
  get serverPlace(): string {
    if (!this.#backend) return t('servers.unnamed')
    return this.local ? this.localPlace : this.serverLabel
  }

  /** What the desktop app's own server is called, whichever is in use; '' in a browser. */
  get localName(): string {
    return (this.local && this.identity?.name) || (this.#backend?.localName ?? '')
  }

  /** This computer, in the desktop app: "DEVIANT (this PC)". */
  get localPlace(): string {
    return thisPC(this.localName)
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

  /** This device's token with the server in use; '' before there is one. */
  get token(): string {
    return this.#backend?.token ?? ''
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

  // What the server's feed says about notifications and settings.
  #onMachineEvent(event: MachineEvent): void {
    if (event.topic === 'notification.created') notifications.created(event.payload)
    else if (event.topic === 'notifications.changed') notifications.changed()
    else if (event.topic === 'update.status') updates.received(event.payload)
    else this.#settingsChanged(event.payload.kind)
  }

  #settingsChanged(kind: SettingsKind): void {
    ai.settingsChanged(kind)
    chatEngine.settingsChanged(kind)
    if (kind === 'profile') void profile.load()
    if (kind === 'preferences') void this.#loadIdentity()
    for (const listener of this.#settingsListeners) listener(kind)
  }

  // The feed was down too long to catch up: anything may have changed.
  #onMachineMissed(): void {
    notifications.changed()
    void updates.load()
    for (const kind of SETTINGS_KINDS) this.#settingsChanged(kind)
  }

  // What the server is called. One too old to say, or that doesn't answer,
  // keeps the name it had: its host, or this device's own for it. The
  // desktop app remembers it with the saved server.
  async #loadIdentity(): Promise<void> {
    const backend = this.#backend
    if (!backend) return
    try {
      const identity = await backend.server.getServerIdentity()
      if (backend !== this.#backend) return
      this.identity = identity
      if (!backend.shell || !backend.connectionId || !identity.name) return
      const saved = await backend.shell.updateConnection(backend.connectionId, { server_name: identity.name })
      if (backend === this.#backend) this.#savedName = saved.name
    } catch {
      // Nothing is lost but a nicer name.
    }
  }

  /** The saved server in use was renamed on this device. */
  renamed(connectionId: string, name: string): void {
    if (connectionId && connectionId === this.#backend?.connectionId) this.#savedName = name
  }

  /** Connects the session to a backend and opens the vault used last. */
  async start(backend: Backend): Promise<void> {
    this.close()
    this.#backend = backend
    this.#savedName = backend.serverName
    void this.#loadIdentity()
    notifications.connect(backend.server)
    updates.connect(backend.server)
    profile.connect(backend.server)
    ai.connect(backend.server)
    void devicePreferences.load(backend.shell)
    if (backend.shell) this.#stopFocus = reportWindowFocus(backend.shell)
    const [build, repos] = await Promise.all([backend.server.getBuildInfo(), backend.server.listRepos()])
    this.build = build
    this.repos = repos
    access.attach(backend, { onEvent: (event) => this.#onMachineEvent(event), onMissed: () => this.#onMachineMissed() })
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
    this.#savedName = backend.serverName
    this.vault = new VaultStore(repoId, await workingOffline(backend, repoId))
    void this.vault.loadTree()
    void this.vault.loadCatalog()
  }

  /** Opens a vault, closing the one that was open. */
  open(repoId: string): void {
    if (!this.#backend || this.vault?.repoId === repoId) return
    this.vault?.close()
    this.vault = new VaultStore(repoId, withOffline(this.#backend, repoId))
    localStorage.setItem(LAST_REPO_KEY, repoId)
    void this.vault.loadTree()
    void this.vault.loadCatalog()
    void this.vault.unfiled.refresh()
    const shell = this.shell
    if (shell) this.vault.onChatsDeleted = (chats) => void deleteLocalChats(shell, repoId, chats)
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

  /**
   * Turns a vault off or on. Off, the server lets go of it (no agents, no
   * notifications) and it can't be opened; turning off the open one moves
   * to another.
   */
  async setRepoDisabled(id: string, disabled: boolean): Promise<void> {
    await this.updateRepo(id, { disabled })
    if (disabled) this.#leave(id)
  }

  /** Forgets a vault. Its folder and everything in it stay where they are. */
  async removeRepo(id: string): Promise<void> {
    if (!this.#backend) throw new Error('no backend')
    await this.#backend.server.deleteRepo(id)
    this.repos = this.repos.filter((repo) => repo.id !== id)
    this.#leave(id)
  }

  // A vault that can no longer be open: if it is, the next one that is on takes its place.
  #leave(id: string): void {
    if (this.vault?.repoId !== id) return
    this.vault.close()
    this.vault = null
    const next = this.repos.find((repo) => !repo.disabled && repo.id !== id)
    if (next) this.open(next.id)
    else localStorage.removeItem(LAST_REPO_KEY)
  }

  get repo(): RepoInfo | null {
    return this.repos.find((repo) => repo.id === this.vault?.repoId) ?? null
  }

  close(): void {
    this.vault?.close()
    this.vault = null
    this.repos = []
    this.build = null
    this.identity = null
    this.#savedName = ''
    this.#backend = null
    this.unpaired = false
    offline.detach()
    offlineView.close()
    access.detach()
    notifications.disconnect()
    updates.disconnect()
    profile.disconnect()
    ai.disconnect()
    chatEngine.reset()
    this.#stopFocus?.()
    this.#stopFocus = null
  }

  /** Forgets this browser's token and goes back to the connect screen: it was unpaired, here or elsewhere. */
  signOut(): void {
    forgetDevice()
    this.close()
    this.unpaired = true
  }
}

export const session = new Session()
nameComputers(() => ({ server: session.serverPlace, this_pc: session.localPlace }))
