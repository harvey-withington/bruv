// What every block editor is given: the block, and one way to change it.
import type { Block } from '../../lib/api/contract.gen'
import type { BlockChange } from '../../lib/blocks/ops'
import type { VaultStore } from '../../lib/vault.svelte'

export interface BlockEditorProps {
  block: Block
  /** Saves a new value, new settings, or both. */
  onchange: (change: BlockChange) => void
}

/** A file put on the card from an image or media block: how the block names it, and what kind of file it is. */
export interface UploadedFile {
  ref: string
  mime: string
}

/** What a block on a card may reach beyond itself. A block in a template has none. */
export interface BlockHost {
  vault: VaultStore
  cardId: string
  cardTitle: string
  /** The categories the card is filed in. */
  categoryIds: readonly string[]
}
