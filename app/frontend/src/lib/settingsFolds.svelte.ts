// The sections of the settings tab on show, which fold to a line saying
// what they are set to (SettingsFold). The dialog provides this to its
// tabs; a tab shown outside it has nothing to fold with, so its sections
// are simply open. While the settings are searched every section is open:
// only what was found is left in them.
import { getContext, setContext } from 'svelte'
import { Accordion } from './accordion.svelte'

const CONTEXT = Symbol('settings folds')
const MODE_KEY = 'bruv-settings-fold-mode'

export class SettingsFolds {
  /** Everything starts folded: a tab opens as an overview of itself. */
  readonly #folds = new Accordion({ modeKey: MODE_KEY, startsOpen: false })
  #ids = $state.raw<readonly string[]>([])
  readonly #searching: () => boolean
  readonly #seen = new Set<string>()

  constructor(searching: () => boolean = () => false) {
    this.#searching = searching
  }

  get searching(): boolean {
    return this.#searching()
  }

  get single(): boolean {
    return this.#folds.single
  }

  /** Whether there is enough on show for the fold controls to be of use. */
  get several(): boolean {
    return !this.searching && this.#ids.length > 1
  }

  /** A section is on show; one that starts open is opened the first time. The result takes it off again. */
  add(id: string, startsOpen = false): () => void {
    this.#ids = [...this.#ids, id]
    if (startsOpen && !this.#seen.has(id)) this.#folds.open(id, this.#ids)
    this.#seen.add(id)
    return () => (this.#ids = this.#ids.filter((other) => other !== id))
  }

  isOpen(id: string): boolean {
    return this.searching || this.#folds.isOpen(id)
  }

  toggle(id: string): void {
    this.#folds.toggle(id, this.#ids)
  }

  expandAll(): void {
    this.#folds.expandAll(this.#ids)
  }

  collapseAll(): void {
    this.#folds.collapseAll(this.#ids)
  }

  toggleMode(): void {
    this.#folds.toggleMode(this.#ids)
  }
}

export function provideSettingsFolds(folds: SettingsFolds): SettingsFolds {
  return setContext(CONTEXT, folds)
}

export function settingsFolds(): SettingsFolds | undefined {
  return getContext<SettingsFolds | undefined>(CONTEXT)
}
