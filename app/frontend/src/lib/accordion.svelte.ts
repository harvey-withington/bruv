// Things in a list that fold: which are open, and whether opening one
// folds the others. The mode is a preference kept on the device; what is
// open lasts as long as the accordion does, unless it is given somewhere
// to remember it. The list itself is handed in with each change, in the
// order it is shown, since it comes and goes: a card's blocks, a
// project's categories, the sections of a settings tab.
export type FoldMode = 'single' | 'multi'

export interface AccordionOptions {
  /** Where the device keeps the mode. */
  modeKey: string
  /** The mode until one is chosen (default: one at a time). */
  mode?: FoldMode
  /** Whether something never folded or opened is open. */
  startsOpen: boolean
  /** Where the device keeps what is folded; left out, it is forgotten. */
  foldedKey?: string
}

function readList(key: string | undefined): string[] {
  if (!key) return []
  try {
    const kept: unknown = JSON.parse(localStorage.getItem(key) ?? '[]')
    return Array.isArray(kept) ? kept.filter((id) => typeof id === 'string') : []
  } catch {
    return []
  }
}

export class Accordion {
  mode = $state<FoldMode>('single')
  #open = $state.raw<ReadonlyMap<string, boolean>>(new Map())
  readonly #options: AccordionOptions

  constructor(options: AccordionOptions) {
    this.#options = options
    const kept = localStorage.getItem(options.modeKey)
    this.mode = kept === 'multi' || kept === 'single' ? kept : (options.mode ?? 'single')
    this.#open = new Map(readList(options.foldedKey).map((id) => [id, false]))
  }

  get single(): boolean {
    return this.mode === 'single'
  }

  isOpen(id: string): boolean {
    return this.#open.get(id) ?? this.#options.startsOpen
  }

  #set(changes: Iterable<readonly [string, boolean]>): void {
    this.#open = new Map([...this.#open, ...changes])
    const key = this.#options.foldedKey
    if (key) localStorage.setItem(key, JSON.stringify([...this.#open].filter(([, open]) => !open).map(([id]) => id)))
  }

  toggle(id: string, all: readonly string[]): void {
    if (this.isOpen(id)) this.#set([[id, false]])
    else this.open(id, all)
  }

  /** Opens one; in single mode that folds the others. */
  open(id: string, all: readonly string[]): void {
    this.#set([...(this.single ? all.map((other) => [other, false] as const) : []), [id, true]])
  }

  /** Opens every one, and so lets any number be open from then on. */
  expandAll(all: readonly string[]): void {
    this.#setMode('multi')
    this.#set(all.map((id) => [id, true]))
  }

  collapseAll(all: readonly string[]): void {
    this.#set(all.map((id) => [id, false]))
  }

  /** In single mode, leaves only the topmost open one open. */
  settle(all: readonly string[]): void {
    const open = all.filter((id) => this.isOpen(id))
    if (this.single && open.length > 1) this.#set(open.slice(1).map((id) => [id, false]))
  }

  /** Switches mode and remembers it; going to single keeps the topmost open one. */
  toggleMode(all: readonly string[]): void {
    this.#setMode(this.single ? 'multi' : 'single')
    this.settle(all)
  }

  #setMode(mode: FoldMode): void {
    this.mode = mode
    localStorage.setItem(this.#options.modeKey, mode)
  }
}
