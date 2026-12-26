// Which of a card's blocks are folded away (an Accordion of those that
// fold). Folding lasts as long as the card is open. How many may be open
// at once is a preference kept on the device: one at a time (the
// default), or any number.
import { Accordion } from '../accordion.svelte'
import type { Block } from '../api/contract.gen'
import { isCollapsible } from './kinds'

/** v1's key, so the preference carries over. */
const MODE_KEY = 'bruv:blockAccordionMode'

const foldable = (blocks: readonly Block[]): string[] => blocks.filter(isCollapsible).map((block) => block.id)

export class Folding {
  readonly #folds = new Accordion({ modeKey: MODE_KEY, startsOpen: true })

  /** Starts a card off, as 1.0: the blocks it asks to be folded are; in single mode only the first left open stays open. */
  constructor(blocks: readonly Block[]) {
    this.#folds.collapseAll(foldable(blocks.filter((block) => block.meta?.collapsed === true)))
    this.#folds.settle(foldable(blocks))
  }

  /** Only one block open at a time. */
  get single(): boolean {
    return this.#folds.single
  }

  isFolded(id: string): boolean {
    return !this.#folds.isOpen(id)
  }

  /** Folds or unfolds one block. */
  toggle(id: string, blocks: readonly Block[]): void {
    this.#folds.toggle(id, foldable(blocks))
  }

  /** Opens a block; in single mode that folds the others. */
  open(id: string, blocks: readonly Block[]): void {
    this.#folds.open(id, foldable(blocks))
  }

  /** Opens every block, whatever the mode. */
  expandAll(blocks: readonly Block[]): void {
    this.#folds.expandAll(foldable(blocks))
  }

  collapseAll(blocks: readonly Block[]): void {
    this.#folds.collapseAll(foldable(blocks))
  }

  /** Switches mode and remembers it; going to single keeps the topmost open block. */
  toggleMode(blocks: readonly Block[]): void {
    this.#folds.toggleMode(foldable(blocks))
  }
}
