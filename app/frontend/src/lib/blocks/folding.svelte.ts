// Which of a card's blocks are folded away. Folding lasts as long as the
// card is open. How many may be open at once is a preference kept on the
// device: one at a time (the default), or any number.
import type { Block } from '../api/contract.gen'
import { isCollapsible } from './kinds'

export type FoldMode = 'single' | 'multi'

/** v1's key, so the preference carries over. */
const MODE_KEY = 'bruv:blockAccordionMode'

function storedMode(): FoldMode {
  return localStorage.getItem(MODE_KEY) === 'multi' ? 'multi' : 'single'
}

export class Folding {
  mode = $state<FoldMode>(storedMode())
  #folded = $state<ReadonlySet<string>>(new Set())

  /** Starts a card off, as 1.0: the blocks it asks to be folded are; in single mode only the first left open stays open. */
  constructor(blocks: readonly Block[]) {
    const foldable = blocks.filter(isCollapsible)
    const asked = foldable.filter((block) => block.meta?.collapsed === true)
    const keep = foldable.find((block) => !asked.includes(block))
    this.#folded = new Set((this.mode === 'single' ? foldable.filter((block) => block !== keep) : asked).map((block) => block.id))
  }

  isFolded(id: string): boolean {
    return this.#folded.has(id)
  }

  /** Folds or unfolds one block. */
  toggle(id: string, blocks: readonly Block[]): void {
    if (this.#folded.has(id)) this.open(id, blocks)
    else this.#folded = new Set([...this.#folded, id])
  }

  /** Opens a block; in single mode that folds the others. */
  open(id: string, blocks: readonly Block[]): void {
    this.#folded =
      this.mode === 'single'
        ? new Set(blocks.filter((block) => isCollapsible(block) && block.id !== id).map((block) => block.id))
        : new Set([...this.#folded].filter((folded) => folded !== id))
  }

  /** Opens every block, whatever the mode. */
  expandAll(): void {
    this.#folded = new Set()
  }

  collapseAll(blocks: readonly Block[]): void {
    this.#folded = new Set(blocks.filter(isCollapsible).map((block) => block.id))
  }

  /** Switches mode and remembers it; going to single keeps the topmost open block. */
  setMode(mode: FoldMode, blocks: readonly Block[]): void {
    this.mode = mode
    localStorage.setItem(MODE_KEY, mode)
    if (mode !== 'single') return
    const foldable = blocks.filter(isCollapsible)
    const keep = foldable.find((block) => !this.#folded.has(block.id))
    this.#folded = new Set(foldable.filter((block) => block !== keep).map((block) => block.id))
  }
}
