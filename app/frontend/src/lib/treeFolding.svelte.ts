// Which brands and streams of the sidebar tree are folded away. Folding
// lasts for the session; the mode is a preference kept on the device:
// one branch open at a time (the default), or any number.
import type { Tree } from './api/contract.gen'

export type TreeFoldMode = 'single' | 'multi'

/** v1's key, so the preference carries over. */
const MODE_KEY = 'bruv:accordionMode'

function storedMode(): TreeFoldMode {
  return localStorage.getItem(MODE_KEY) === 'multi' ? 'multi' : 'single'
}

/** The ids that fold when `id` opens in single mode: the other brands, or the other streams of its brand. */
function rivals(tree: Tree | null, id: string): string[] {
  const brands = tree?.brands ?? []
  if (brands.some((brand) => brand.id === id)) return brands.map((brand) => brand.id).filter((other) => other !== id)
  const brand = brands.find((candidate) => candidate.streams.some((stream) => stream.id === id))
  return brand ? brand.streams.map((stream) => stream.id).filter((other) => other !== id) : []
}

function everyBranch(tree: Tree | null): string[] {
  return (tree?.brands ?? []).flatMap((brand) => [brand.id, ...brand.streams.map((stream) => stream.id)])
}

export class TreeFolding {
  mode = $state<TreeFoldMode>(storedMode())
  // Everything starts open, and so does anything created later.
  #folded = $state<ReadonlySet<string>>(new Set())

  isOpen(id: string): boolean {
    return !this.#folded.has(id)
  }

  toggle(id: string, tree: Tree | null): void {
    if (this.isOpen(id)) this.#folded = new Set([...this.#folded, id])
    else this.open(id, tree)
  }

  /** Opens a brand or stream; in single mode that folds the ones beside it. */
  open(id: string, tree: Tree | null): void {
    const next = new Set(this.#folded)
    next.delete(id)
    if (this.mode === 'single') for (const rival of rivals(tree, id)) next.add(rival)
    this.#folded = next
  }

  /** Opens everything, and so lets any number be open from then on. */
  expandAll(): void {
    this.#remember('multi')
    this.#folded = new Set()
  }

  collapseAll(tree: Tree | null): void {
    this.#folded = new Set(everyBranch(tree))
  }

  /**
   * Switches mode and remembers it. Going to single leaves one path open:
   * the one given (the project on show), or else the first open brand
   * and its first open stream.
   */
  setMode(mode: TreeFoldMode, tree: Tree | null, keep: { brandId: string; streamId: string } | null = null): void {
    this.#remember(mode)
    if (mode !== 'single') return
    const brands = tree?.brands ?? []
    const brand = brands.find((candidate) => candidate.id === keep?.brandId) ?? brands.find((candidate) => this.isOpen(candidate.id))
    const stream = brand?.streams.find((candidate) => candidate.id === keep?.streamId) ?? brand?.streams.find((candidate) => this.isOpen(candidate.id))
    this.#folded = new Set(everyBranch(tree).filter((id) => id !== brand?.id && id !== stream?.id))
  }

  #remember(mode: TreeFoldMode): void {
    this.mode = mode
    localStorage.setItem(MODE_KEY, mode)
  }
}
