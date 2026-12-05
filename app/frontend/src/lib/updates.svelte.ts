// What the server knows about updates (decision 0007): its build, the
// newest release, and how installing it is going. Kept current by the
// server's feed (`update.status`); any device may look for one or start
// the install, which the server's computer then does by itself.
import type { ServerApi, UpdateStatus } from './api/contract.gen'
import { errorMessage, showToast } from './toast.svelte'
import { t } from './i18n'

class Updates {
  #server: ServerApi | null = null

  status = $state<UpdateStatus | null>(null)
  /** A check asked for here is under way. */
  checking = $state(false)
  /** Why the last check asked for here failed; '' when it didn't. */
  checkError = $state('')

  /** The newer release, while there is one to install or it is being installed. */
  get pending(): boolean {
    const status = this.status
    return !!status && (status.available || status.state === 'downloading' || status.state === 'installing')
  }

  get version(): string {
    return this.status?.latest?.version ?? ''
  }

  /** Reads the status of the server just connected to. Quiet on failure: the feed brings the next one. */
  connect(server: ServerApi): void {
    this.#server = server
    this.status = null
    this.checkError = ''
    void this.load()
  }

  disconnect(): void {
    this.#server = null
    this.status = null
    this.checking = false
    this.checkError = ''
  }

  async load(): Promise<void> {
    const server = this.#server
    if (!server) return
    try {
      const status = await server.getUpdateStatus()
      if (this.#server === server) this.status = status
    } catch {
      // An older server has no updates to say anything about.
    }
  }

  /** The feed says the status changed. */
  received(status: UpdateStatus): void {
    this.status = status
  }

  /** Looks for a newer release now. */
  async check(): Promise<void> {
    const server = this.#server
    if (!server || this.checking) return
    this.checking = true
    this.checkError = ''
    try {
      this.status = await server.applyUpdateCheck()
    } catch (error) {
      this.checkError = errorMessage(error)
    } finally {
      this.checking = false
    }
  }

  /** Installs the newer release now: the server's BRUV quits and comes back on it. */
  async install(): Promise<void> {
    const server = this.#server
    if (!server) return
    try {
      this.status = await server.applyUpdateInstall()
    } catch (error) {
      showToast(t('update.error.install', { error: errorMessage(error) }), 'error')
      void this.load()
    }
  }
}

export const updates = new Updates()
