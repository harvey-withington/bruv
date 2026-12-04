// A vault's captures: the clips waiting to be finished, the preferences
// captures start from, and the calls that capture. Preferences belong to
// the vault, not the device: the phone, the desktop and the clipper
// extension capture into the same vault and must agree.
import type { CaptureOptions, CapturePrefs, CapturePreview, CaptureResult, PendingCapture, RepoApi, RepoPrefsKind } from '../api/contract.gen'
import { LiveList, type ListState } from '../liveList.svelte'
import { errorMessage } from '../toast.svelte'
import { linkDescription, type SharedPost } from './options'

export class Captures {
  /** Clips the platform wouldn't let the server read, kept to be finished. */
  readonly pending: LiveList<PendingCapture>
  prefs = $state<CapturePrefs | null>(null)
  prefsState = $state<ListState>('idle')
  prefsError = $state('')
  readonly #api: RepoApi

  constructor(api: RepoApi) {
    this.#api = api
    this.pending = new LiveList(() => api.listPendingCaptures())
  }

  /** What capturing an address would do. It writes nothing. */
  preview(url: string): Promise<CapturePreview> {
    return this.#api.getCapturePreview(url)
  }

  capture(url: string, options: CaptureOptions): Promise<CaptureResult> {
    return this.#api.createCapture(url, options)
  }

  /** Reads a pending clip's post again; it fails while the platform still refuses. */
  finish(cardId: string): Promise<CaptureResult> {
    return this.#api.updateCaptureFromSource(cardId)
  }

  /** Keeps an address BRUV can't capture as a plain card holding the link. Returns the card's id. */
  async saveLink(shared: SharedPost, categoryId: string): Promise<string> {
    const card = await this.#api.createCard({ title: shared.title.trim() || shared.url || shared.text, category_id: categoryId || undefined })
    const description = linkDescription(shared)
    if (description) await this.#api.updateCard(card.id, { description })
    return card.id
  }

  async loadPrefs(): Promise<void> {
    if (this.prefsState !== 'ready') this.prefsState = 'loading'
    try {
      this.prefs = await this.#api.getCapturePrefs()
      this.prefsState = 'ready'
    } catch (error) {
      this.prefsError = errorMessage(error)
      this.prefsState = 'error'
    }
  }

  /** Replaces the preferences; what is on show is what the vault then holds. */
  async savePrefs(next: CapturePrefs): Promise<void> {
    this.prefs = await this.#api.updateCapturePrefs(next)
  }

  /** The feed says one of the vault's preferences changed. */
  prefsChanged(kind: RepoPrefsKind): void {
    if (kind === 'capture' && this.prefsState !== 'idle') void this.loadPrefs()
  }

  /** A card changed or went: it may have been a pending clip. */
  cardsChanged(): void {
    if (this.pending.wanted) void this.pending.refresh()
  }
}
