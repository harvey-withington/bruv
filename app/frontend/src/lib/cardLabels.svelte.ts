// What a link to a card should say now: the card's current title, and
// where it is filed. A link is written with the title the card had then;
// shown, it follows the card. Labels are read once, on first sight, and
// kept up to date from the vault's feed.
import { SvelteMap } from 'svelte/reactivity'

export interface CardLabel {
  title: string
  /** "Brand / Stream / Project" of where it is filed first, or empty. */
  context: string
}

export class CardLabels {
  readonly #load: (cardId: string) => Promise<CardLabel>
  readonly #known = new SvelteMap<string, CardLabel>()
  readonly #asked = new Set<string>()

  constructor(load: (cardId: string) => Promise<CardLabel>) {
    this.#load = load
  }

  /** The label if it is known; otherwise undefined now, and known soon. */
  get(cardId: string): CardLabel | undefined {
    const known = this.#known.get(cardId)
    if (!known && !this.#asked.has(cardId)) {
      this.#asked.add(cardId)
      // A card that can't be read (deleted, say) keeps the text it was linked with.
      this.#load(cardId).then(
        (label) => this.#known.set(cardId, label),
        () => undefined,
      )
    }
    return known
  }

  /** A card was renamed. */
  retitle(cardId: string, title: string): void {
    const known = this.#known.get(cardId)
    if (known && known.title !== title) this.#known.set(cardId, { ...known, title })
  }

  /** A card is gone, or may be filed elsewhere: read it again when next seen. */
  forget(cardId?: string): void {
    if (cardId === undefined) {
      this.#known.clear()
      this.#asked.clear()
    } else {
      this.#known.delete(cardId)
      this.#asked.delete(cardId)
    }
  }
}
