// The window's session: the backend it is connected to, the vaults that
// backend knows, and the one that is open. Which vault was open last is
// remembered per device.
import type { Backend } from './api/client'
import type { BuildInfo, RepoDraft, RepoEdit, RepoInfo } from './api/contract.gen'
import { VaultStore } from './vault.svelte'

export const LAST_REPO_KEY = 'bruv-last-repo'

class Session {
  #backend: Backend | null = null

  build = $state<BuildInfo | null>(null)
  repos = $state<RepoInfo[]>([])
  vault = $state<VaultStore | null>(null)

  /** True in the desktop app, where folders on this computer can be picked. */
  get desktop(): boolean {
    return this.#backend?.shell != null
  }

  /** Connects the session to a backend and opens the vault used last. */
  async start(backend: Backend): Promise<void> {
    this.close()
    this.#backend = backend
    const [build, repos] = await Promise.all([backend.server.getBuildInfo(), backend.server.listRepos()])
    this.build = build
    this.repos = repos
    const usable = repos.filter((repo) => !repo.disabled)
    const last = localStorage.getItem(LAST_REPO_KEY)
    const first = usable.find((repo) => repo.id === last) ?? usable[0]
    if (first) this.open(first.id)
  }

  /** Opens a vault, closing the one that was open. */
  open(repoId: string): void {
    if (!this.#backend || this.vault?.repoId === repoId) return
    this.vault?.close()
    this.vault = new VaultStore(repoId, this.#backend.repo(repoId))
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
  }
}

export const session = new Session()
