// The options of a select, radio or checkbox group while they are being
// edited: nothing reaches the block until Save. Each option has an id of
// its own for as long as the editor is open, so a rename or a drag never
// depends on where it sits in the list.
import type { Block } from '../api/contract.gen'
import { reorder, type DropTarget } from '../reorder'
import type { BlockChange } from './ops'
import { metaFlag, metaOptions, metaOrientation, newId, type Orientation } from './values'

export interface DraftOption {
  id: string
  text: string
}

export class OptionsDraft {
  options = $state<readonly DraftOption[]>([])
  /** A select only: more than one option can be picked. */
  multi = $state(false)
  /** A radio or checkbox group only: which way the options run. */
  orientation = $state<Orientation>('vertical')
  /** Whether the block picks from a dropdown (a select) or shows every option. */
  readonly dropdown: boolean

  constructor(block: Block) {
    this.dropdown = block.type === 'select'
    this.options = [...new Set(metaOptions(block.meta))].map((text) => ({ id: newId('opt'), text }))
    this.multi = metaFlag(block.meta, 'multi')
    this.orientation = metaOrientation(block.meta)
  }

  #taken(text: string, exceptId?: string): boolean {
    return this.options.some((option) => option.text === text && option.id !== exceptId)
  }

  /** Adds an option at the end. A blank name, or one already there, is ignored. */
  add(text: string): boolean {
    const name = text.trim()
    if (!name || this.#taken(name)) return false
    this.options = [...this.options, { id: newId('opt'), text: name }]
    return true
  }

  /** Renames an option. A blank name, or another option's, leaves it as it was. */
  rename(id: string, text: string): boolean {
    const name = text.trim()
    if (!name || this.#taken(name, id) || !this.options.some((option) => option.id === id)) return false
    this.options = this.options.map((option) => (option.id === id ? { ...option, text: name } : option))
    return true
  }

  remove(id: string): void {
    this.options = this.options.filter((option) => option.id !== id)
  }

  move(id: string, before: DropTarget): void {
    this.options = reorder(this.options, id, before)
  }

  /** What Save writes: the options, and the one setting the block's type has. The value is left alone. */
  change(): BlockChange {
    const options = this.options.map((option) => option.text)
    return { meta: this.dropdown ? { options, multi: this.multi } : { options, orientation: this.orientation } }
  }
}
