// What a vault is presenting, as every device sees it: where each deck
// is, which cards' output is on, and what slides need from beyond their
// own card (the cards they are bound to, their attachments, the vault's
// template preferences). None of it is written to a card: it is held by
// the server and comes over the feed.
import { SvelteMap, SvelteSet } from 'svelte/reactivity'
import type { Card, DeckLive, DeckLiveState, PresentingChanged, RepoApi, RepoPrefsKind, TemplatePrefs } from '../api/contract.gen'
import type { ListState } from '../liveList.svelte'
import { errorMessage } from '../toast.svelte'
import { AT_START } from './console'
import { parseAttachmentRef } from './deck'

/** An attachment's address works for a few minutes: one older than this is asked for again. */
export const MEDIA_URL_LIFE_MS = 2 * 60_000

const deckKey = (cardId: string, blockId: string): string => `${cardId}/${blockId}`

export class Stage {
  templatePrefs = $state<TemplatePrefs>({})
  prefsState = $state<ListState>('idle')
  prefsError = $state('')
  readonly #api: RepoApi
  readonly #resolve: (path: string) => string
  readonly #live = new SvelteMap<string, DeckLiveState>()
  readonly #presenting = new SvelteSet<string>()
  readonly #cards = new SvelteMap<string, Card>()
  readonly #media = new SvelteMap<string, { url: string; at: number }>()
  readonly #asked = new Set<string>()
  #presentingAsked = false

  constructor(api: RepoApi, resolve: (path: string) => string) {
    this.#api = api
    this.#resolve = resolve
  }

  // ---- where a deck is -------------------------------------------------------

  /** A deck's live state: the first slide until the server says otherwise. */
  live(cardId: string, blockId: string): DeckLiveState {
    const key = deckKey(cardId, blockId)
    this.#once(`live:${key}`, async () => {
      const state = await this.#api.getDeckLiveState(cardId, blockId)
      // A command sent meanwhile is newer than what was read.
      if (!this.#live.has(key)) this.#live.set(key, state)
    })
    return this.#live.get(key) ?? AT_START
  }

  /** Sends a command: shown at once, and put back if the server refuses it. */
  async send(cardId: string, blockId: string, next: DeckLiveState): Promise<void> {
    const key = deckKey(cardId, blockId)
    const before = this.#live.get(key)
    this.#live.set(key, next)
    try {
      await this.#api.updateDeckLiveState(cardId, blockId, next)
    } catch (error) {
      if (before) this.#live.set(key, before)
      else this.#live.delete(key)
      throw error
    }
  }

  liveChanged({ card_id, block_id, state }: DeckLive): void {
    this.#live.set(deckKey(card_id, block_id), state)
  }

  // ---- which outputs are on --------------------------------------------------

  /** Whether a card's output is on: false until the server has said. */
  presenting(cardId: string): boolean {
    if (!this.#presentingAsked) {
      this.#presentingAsked = true
      void this.#loadPresenting()
    }
    return this.#presenting.has(cardId)
  }

  async #loadPresenting(): Promise<void> {
    try {
      const ids = await this.#api.listPresentingCards()
      this.#presenting.clear()
      for (const id of ids) this.#presenting.add(id)
    } catch {
      // Not knowing shows as off; the next change over the feed corrects it.
      this.#presentingAsked = false
    }
  }

  async setPresenting(cardId: string, active: boolean): Promise<void> {
    await this.#api.updatePresenting(cardId, active)
    this.presentingChanged({ card_id: cardId, active })
  }

  presentingChanged({ card_id, active }: PresentingChanged): void {
    if (active) this.#presenting.add(card_id)
    else this.#presenting.delete(card_id)
  }

  /** The address of a card's output page, for a browser source or a second screen. */
  async outputUrl(cardId: string): Promise<string> {
    return new URL(this.#resolve(await this.#api.getPresentURL(cardId)), location.href).href
  }

  // ---- what slides read from other cards -----------------------------------

  /** A card slides are bound to: undefined until it is read, and while it can't be. */
  card(id: string): Card | undefined {
    this.#once(`card:${id}`, async () => {
      this.#cards.set(id, (await this.#api.getCard(id)).card)
    })
    return this.#cards.get(id)
  }

  cardUpdated(card: Card): void {
    if (this.#cards.has(card.id)) this.#cards.set(card.id, card)
  }

  cardDeleted(cardId: string): void {
    this.#cards.delete(cardId)
    this.#asked.delete(`card:${cardId}`)
    this.#presenting.delete(cardId)
  }

  /** An address to show a media value with: itself, or for an attachment one that is fetched (undefined until it has been). */
  mediaUrl(value: string): string | undefined {
    const ref = parseAttachmentRef(value)
    if (!ref) return /^(https?:|data:|blob:|\/)/.test(value) ? value : undefined
    const known = this.#media.get(value)
    if (known && Date.now() - known.at < MEDIA_URL_LIFE_MS) return known.url
    // Asked for while one is on its way, it is not asked for twice; once it has arrived it can be asked for again, when it is old.
    const key = `media:${value}`
    this.#once(key, async () => {
      try {
        this.#media.set(value, { url: this.#resolve(await this.#api.getCardAttachmentURL(ref.cardId, ref.attachmentId)), at: Date.now() })
      } finally {
        this.#asked.delete(key)
      }
    })
    return known?.url
  }

  // ---- template preferences ---------------------------------------------------

  async loadTemplatePrefs(): Promise<void> {
    if (this.prefsState !== 'ready') this.prefsState = 'loading'
    try {
      this.templatePrefs = await this.#api.getSlideTemplatePrefs()
      this.prefsState = 'ready'
    } catch (error) {
      this.prefsError = errorMessage(error)
      this.prefsState = 'error'
    }
  }

  /** The preferences for a renderer: read on first use, the defaults until then. */
  prefs(): TemplatePrefs {
    this.#once('prefs', () => this.loadTemplatePrefs())
    return this.templatePrefs
  }

  async saveTemplatePrefs(next: TemplatePrefs): Promise<void> {
    this.templatePrefs = await this.#api.updateSlideTemplatePrefs(next)
    this.prefsState = 'ready'
  }

  prefsChanged(kind: RepoPrefsKind): void {
    if (kind === 'slide_templates' && this.prefsState !== 'idle') void this.loadTemplatePrefs()
  }

  /** The feed was lost for a while: what is held may be stale, so it is read again when next needed. */
  reset(): void {
    this.#asked.clear()
    this.#live.clear()
    this.#presentingAsked = false
  }

  /**
   * Runs a read once; one that fails may be tried again when next asked
   * for. It starts after the caller has returned: these are asked for
   * while something is being drawn, when state must not change.
   */
  #once(key: string, read: () => Promise<void>): void {
    if (this.#asked.has(key)) return
    this.#asked.add(key)
    queueMicrotask(() => void read().catch(() => this.#asked.delete(key)))
  }
}
