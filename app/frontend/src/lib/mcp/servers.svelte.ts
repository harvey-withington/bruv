// A vault's MCP servers as this machine sees them: what the vault says
// of each, how it is doing here, and the tools it offers. Read once
// somebody asks, and again whenever the feed says they changed (a server
// started, failed, was approved or edited, here or on another device).
import type { MCPServerSpec, MCPServerView, RepoApi } from '../api/contract.gen'
import type { ListState } from '../liveList.svelte'
import { errorMessage } from '../toast.svelte'

export class MCPServerList {
  servers = $state<MCPServerView[]>([])
  /** True while servers are being started or restarted. */
  starting = $state(false)
  /** False on a machine with no keychain to keep a server's secrets in. */
  secretsAvailable = $state(true)
  state = $state<ListState>('idle')
  error = $state('')
  readonly #api: RepoApi
  #reading = false
  #again = false

  constructor(api: RepoApi) {
    this.#api = api
  }

  async load(): Promise<void> {
    if (this.#reading) {
      this.#again = true
      return
    }
    this.#reading = true
    if (this.state !== 'ready') this.state = 'loading'
    do {
      this.#again = false
      try {
        const listed = await this.#api.listMCPServers()
        this.servers = listed.servers
        this.starting = listed.starting
        this.secretsAvailable = listed.secrets_available
        this.state = 'ready'
      } catch (error) {
        this.error = errorMessage(error)
        this.state = 'error'
      }
    } while (this.#again)
    this.#reading = false
  }

  /** The feed says the servers changed. */
  changed(): void {
    if (this.state !== 'idle') void this.load()
  }

  /** Adds a server, or replaces the one of the same name. Saving approves its command on this machine. */
  async save(spec: MCPServerSpec, isNew: boolean): Promise<void> {
    await (isNew ? this.#api.createMCPServer(spec) : this.#api.updateMCPServer(spec))
    await this.load()
  }

  /** Keeps the values typed for a server's environment variables, and starts it again so it reads them. */
  async saveSecrets(server: string, values: Record<string, string>): Promise<void> {
    const typed = Object.entries(values).filter(([, value]) => value !== '')
    if (typed.length === 0) return
    for (const [variable, value] of typed) await this.#api.updateMCPServerSecret(server, variable, value)
    await this.#api.applyMCPServerRestart()
    await this.load()
  }

  /** Forgets the value kept for one of a server's environment variables. */
  async clearSecret(server: string, variable: string): Promise<void> {
    await this.#api.updateMCPServerSecret(server, variable, '')
    await this.load()
  }

  /** Approves a server's command, exactly as it was shown, to run on this machine. */
  async approve(server: MCPServerView): Promise<void> {
    await this.#api.applyMCPServerApproval(server.spec.name, server.fingerprint)
    await this.load()
  }

  async restart(): Promise<void> {
    await this.#api.applyMCPServerRestart()
    await this.load()
  }

  async remove(name: string): Promise<void> {
    await this.#api.deleteMCPServer(name)
    await this.load()
  }
}
