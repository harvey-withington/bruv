// How the desktop app stands on sharing its server with this user's other
// devices: listening or not (and why not), and whether Tailscale can give
// it https. The settings themselves are the Settings dialog's, saved with
// Save (SettingsForm.sharing); this is what Settings, Devices shows beside
// them, read again after each save.
import type { ShellApi, SharingStatus } from './api/contract.gen'
import { t } from './i18n'
import { errorMessage, showToast } from './toast.svelte'

export class SharingState {
  status = $state<SharingStatus | null>(null)
  /** Setting up https with Tailscale. */
  busy = $state(false)
  readonly #shell: ShellApi

  constructor(shell: ShellApi) {
    this.#shell = shell
  }

  /** Reads how sharing stands; quiet on failure, as the settings say what was asked for. */
  async load(): Promise<void> {
    try {
      this.status = await this.#shell.getSharingStatus()
    } catch {
      this.status = null
    }
  }

  /** Has Tailscale give this computer an https address, which pairing codes then use; true when it did. */
  async setupTailscale(): Promise<boolean> {
    this.busy = true
    try {
      this.status = await this.#shell.applySharingTailscale()
      showToast(t('sharing.https_done', { url: this.status.tailscale.url }), 'success')
      return true
    } catch (error) {
      showToast(t('sharing.error.https', { error: errorMessage(error) }), 'error')
      return false
    } finally {
      this.busy = false
    }
  }
}
