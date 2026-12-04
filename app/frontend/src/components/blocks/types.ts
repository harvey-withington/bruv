// What every block editor is given: the block, and one way to change it.
import type { Block } from '../../lib/api/contract.gen'
import type { BlockChange } from '../../lib/blocks/ops'

export interface BlockEditorProps {
  block: Block
  /** Saves a new value, new settings, or both. */
  onchange: (change: BlockChange) => void
}
