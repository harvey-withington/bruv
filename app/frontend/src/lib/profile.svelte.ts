// Whether the server's profile has a name to sign activity with. A server
// installed as a service starts with none, so the Profile button carries a
// dot until one is given. Read when the session connects, and again
// whenever the profile changes, here or on another device.
import type { ServerApi } from './api/contract.gen'

class ProfileStatus {
  #server: ServerApi | null = null

  /** The profile's display name; null until it has been read. */
  name = $state<string | null>(null)

  /** Read, and nameless: activity is signed "User". */
  get unnamed(): boolean {
    return this.name !== null && this.name.trim() === ''
  }

  connect(server: ServerApi): void {
    this.#server = server
    this.name = null
    void this.load()
  }

  disconnect(): void {
    this.#server = null
    this.name = null
  }

  async load(): Promise<void> {
    const server = this.#server
    if (!server) return
    try {
      const profile = await server.getProfile()
      if (this.#server === server) this.name = profile.display_name
    } catch {
      // No dot rather than a wrong one: the User Profile dialog says what failed when it is opened.
    }
  }
}

export const profile = new ProfileStatus()
