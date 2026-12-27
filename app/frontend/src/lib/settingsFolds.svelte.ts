// The sections of the settings tab on show, which fold to a line saying
// what they are set to (SettingsFold). The dialog provides this to its
// tabs; a tab shown outside it has nothing to fold with, so its sections
// are simply open. While the settings are searched every section is open:
// only what was found is left in them.
import { getContext, setContext } from 'svelte'
import { Accordion } from './accordion.svelte'

const CONTEXT = Symbol('settings folds')
const MODE_KEY = 'bruv-settings-fold-mode'

interface Shown {
  id: string
  element: Element
}

function inOrder(a: Shown, b: Shown): number {
  return a.element.compareDocumentPosition(b.element) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1
}

export class SettingsFolds {
  readonly #folds = new Accordion({ modeKey: MODE_KEY, startsOpen: false })
  #shown = $state.raw<readonly Shown[]>([])
  /** Sections of the tabs where something was opened or folded: those no longer show the one they start on. */
  #touched = $state.raw<ReadonlySet<string>>(new Set())
  readonly #ids = $derived(this.#shown.map((section) => section.id))
  /** A tab starts with its first section open, and the rest an overview. */
  readonly #first = $derived(this.#ids.some((id) => this.#touched.has(id)) ? undefined : this.#ids[0])
  readonly #searching: () => boolean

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

  /** A section is on show, in the order of the page: a search takes sections off and puts them back. The result takes it off again. */
  add(id: string, element: Element): () => void {
    this.#shown = [...this.#shown, { id, element }].sort(inOrder)
    return () => (this.#shown = this.#shown.filter((section) => section.element !== element))
  }

  /** From the first change to a tab on, what is open in it is only what was opened. */
  #touch(): void {
    if (this.#first) this.#folds.open(this.#first, this.#ids)
    this.#touched = new Set([...this.#touched, ...this.#ids])
  }

  isOpen(id: string): boolean {
    return this.searching || this.#first === id || this.#folds.isOpen(id)
  }

  toggle(id: string): void {
    this.#touch()
    this.#folds.toggle(id, this.#ids)
  }

  expandAll(): void {
    this.#touch()
    this.#folds.expandAll(this.#ids)
  }

  collapseAll(): void {
    this.#touch()
    this.#folds.collapseAll(this.#ids)
  }

  toggleMode(): void {
    this.#touch()
    this.#folds.toggleMode(this.#ids)
  }
}

export function provideSettingsFolds(folds: SettingsFolds): SettingsFolds {
  return setContext(CONTEXT, folds)
}

export function settingsFolds(): SettingsFolds | undefined {
  return getContext<SettingsFolds | undefined>(CONTEXT)
}
