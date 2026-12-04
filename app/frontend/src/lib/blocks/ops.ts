// Every change to a card's blocks, as a pure function from one list to the
// next: nothing here touches a component or the backend, so each rule can
// be tested on its own. A change that would alter nothing returns the list
// it was given, which callers take to mean "nothing to save".
import type { Block } from '../api/contract.gen'
import { DROP_END, reorder, type DropTarget } from '../reorder'
import { emptyValue, startingMeta, type BlockType } from './kinds'
import { asChecklist, asList, newId, type ChecklistItem } from './values'

/** A change to one block: a new value, settings to merge in, or both. */
export interface BlockChange {
  value?: unknown
  /** Merged into the block's meta; a key set to undefined is removed. */
  meta?: Record<string, unknown>
}

/** The card's description is shown on its own, never among the blocks. */
export const DESCRIPTION_KEY = 'description'

export function shownBlocks(blocks: readonly Block[]): Block[] {
  return blocks.filter((block) => block.key !== DESCRIPTION_KEY)
}

/** A change to a whole list of blocks. */
export type BlocksEdit = (blocks: readonly Block[]) => readonly Block[]

export function newBlock(type: BlockType, label: string): Block {
  const block: Block = { id: newId('blk'), type, label, value: emptyValue(type) }
  const meta = startingMeta(type)
  if (meta) block.meta = meta
  return block
}

function replace(blocks: readonly Block[], id: string, change: (block: Block) => Block): readonly Block[] {
  const at = blocks.findIndex((block) => block.id === id)
  if (at < 0) return blocks
  const next = change(blocks[at]!)
  if (next === blocks[at]) return blocks
  return [...blocks.slice(0, at), next, ...blocks.slice(at + 1)]
}

function mergeMeta(meta: Record<string, unknown> | undefined, patch: Record<string, unknown>): Record<string, unknown> {
  const next = { ...meta }
  for (const [key, value] of Object.entries(patch)) {
    if (value === undefined) delete next[key]
    else next[key] = value
  }
  return next
}

export function changeBlock(blocks: readonly Block[], id: string, change: BlockChange): readonly Block[] {
  return replace(blocks, id, (block) => {
    const next = { ...block }
    if ('value' in change) next.value = change.value
    if (change.meta) next.meta = mergeMeta(block.meta, change.meta)
    return next
  })
}

/** Renames a block. Its key stays, so a card type's field keeps its identity. */
export function renameBlock(blocks: readonly Block[], id: string, label: string): readonly Block[] {
  const name = label.trim()
  return replace(blocks, id, (block) => (name && name !== block.label ? { ...block, label: name } : block))
}

export function removeBlock(blocks: readonly Block[], id: string): readonly Block[] {
  return blocks.some((block) => block.id === id) ? blocks.filter((block) => block.id !== id) : blocks
}

/** Empties a block's value; its options and other settings stay. */
export function clearBlock(blocks: readonly Block[], id: string): readonly Block[] {
  return replace(blocks, id, (block) => {
    const next = { ...block, value: emptyValue(block.type) }
    if (block.type === 'alarm') next.meta = mergeMeta(block.meta, { alarm_time: undefined, alarm_fired: undefined })
    return next
  })
}

/** Moves a block to sit before another, or with `copy` puts a duplicate there. */
export function placeBlock(blocks: readonly Block[], id: string, before: DropTarget, copy = false): readonly Block[] {
  if (!copy) return reorder(blocks, id, before)
  const source = blocks.find((block) => block.id === id)
  if (!source) return blocks
  const at = before === DROP_END ? blocks.length : blocks.findIndex((block) => block.id === before)
  if (at < 0) return blocks
  return [...blocks.slice(0, at), { ...structuredClone(source), id: newId('blk') }, ...blocks.slice(at)]
}

// ---- promotion ---------------------------------------------------------------
// A block of items can become a more structured one, one way only:
//   list -> checklist -> slide deck

export function promoteTargets(type: string): BlockType[] {
  if (type === 'list') return ['checklist', 'slide_deck']
  return type === 'checklist' ? ['slide_deck'] : []
}

function promotedValue(block: Block, target: BlockType): unknown {
  const items = (block.type === 'checklist' ? asChecklist(block.value) : asList(block.value))
    .map((item) => ({ id: item.id, text: item.text.trim() }))
    .filter((item) => item.text !== '')
  if (target === 'checklist') return items.map((item): ChecklistItem => ({ ...item, done: false }))
  return { slides: items.map((item) => ({ id: newId('sld'), contentTypeId: 'title', values: { title: item.text } })) }
}

export function promoteBlock(blocks: readonly Block[], id: string, target: BlockType): readonly Block[] {
  return replace(blocks, id, (block) => (promoteTargets(block.type).includes(target) ? { ...block, type: target, value: promotedValue(block, target) } : block))
}
