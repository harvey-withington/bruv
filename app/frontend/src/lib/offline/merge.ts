// A three-way merge of a card, for taking offline edits home.
//
// `base` is the card as it was downloaded, `mine` the copy edited on this
// device, `theirs` the server's card now. Each part merges at the smallest
// unit that means something by itself: the title and the due date whole,
// tags as a set, blocks by their ids (and the items of a checklist or a
// list by theirs), text by lines. What both sides changed differently
// comes back as a conflict for the person to settle; until they do, the
// merged card holds the server's value there, so nothing is guessed.
import type { Block, Card, CardEdit } from '../api/contract.gen'
import { merge3 } from './diff3'

export type ConflictKind = 'title' | 'description' | 'due_date' | 'block'

export interface OfflineConflict {
  /** Stable within a card: 'title', 'description', 'due_date', 'block:<id>'. */
  id: string
  kind: ConflictKind
  /** The block's label, for a block. */
  label?: string
  /** This device's value; null when this side deleted the block. */
  mine: unknown
  /** The server's value; null when the server deleted the block. */
  theirs: unknown
}

/** Keep this device's value, keep the server's, or (text and blocks) keep both. */
export type ConflictChoice = 'mine' | 'theirs' | 'both'

export interface CardMergeResult {
  card: Card
  conflicts: OfflineConflict[]
}

export function mergeCard(base: Card, mine: Card, theirs: Card): CardMergeResult {
  const conflicts: OfflineConflict[] = []
  const card: Card = { ...theirs }

  const title = mergeScalar(base.title, mine.title, theirs.title)
  if (title.conflict) conflicts.push({ id: 'title', kind: 'title', mine: mine.title, theirs: theirs.title })
  else card.title = title.value

  const description = merge3(base.description ?? '', mine.description ?? '', theirs.description ?? '')
  if (description.clean) card.description = description.text
  else conflicts.push({ id: 'description', kind: 'description', mine: mine.description ?? '', theirs: theirs.description ?? '' })

  const due = mergeScalar(base.due_date, mine.due_date, theirs.due_date, sameDueDate)
  if (due.conflict) conflicts.push({ id: 'due_date', kind: 'due_date', mine: mine.due_date, theirs: theirs.due_date })
  else card.due_date = due.value

  card.tags = mergeSet(base.tags ?? [], mine.tags ?? [], theirs.tags ?? [])
  const labels = mergeSet(base.labels ?? [], mine.labels ?? [], theirs.labels ?? [])
  if (labels.length > 0 || theirs.labels) card.labels = labels

  const blocks = mergeById(base.blocks ?? [], mine.blocks ?? [], theirs.blocks ?? [], mergeBlock)
  card.blocks = blocks.items
  for (const conflict of blocks.conflicts) {
    conflicts.push({ id: `block:${conflict.id}`, kind: 'block', label: (conflict.mine ?? conflict.theirs)?.label, mine: conflict.mine, theirs: conflict.theirs })
  }
  return { card, conflicts }
}

/** The edit that turns `from` into `to`: only the parts that differ. */
export function cardEditBetween(from: Card, to: Card): CardEdit {
  const edit: CardEdit = {}
  if (from.title !== to.title) edit.title = to.title
  if ((from.description ?? '') !== (to.description ?? '')) edit.description = to.description ?? ''
  if (!sameDueDate(from.due_date, to.due_date)) edit.due_date = to.due_date ?? ''
  if (!same(from.tags ?? [], to.tags ?? [])) edit.tags = to.tags ?? []
  if (!same(from.labels ?? [], to.labels ?? [])) edit.project_tag_ids = to.labels ?? []
  if (!same(from.blocks ?? [], to.blocks ?? [])) edit.blocks = to.blocks ?? []
  return edit
}

export function isEmptyEdit(edit: CardEdit): boolean {
  return Object.keys(edit).length === 0
}

// ---- the parts ---------------------------------------------------------------

type Merged<T> = { conflict: false; value: T } | { conflict: true }

function mergeScalar<T>(base: T, mine: T, theirs: T, equal: (a: T, b: T) => boolean = same): Merged<T> {
  if (equal(mine, base) || equal(mine, theirs)) return { conflict: false, value: theirs }
  if (equal(theirs, base)) return { conflict: false, value: mine }
  return { conflict: true }
}

/** The server's order, plus what this device added, minus what it removed. */
function mergeSet(base: string[], mine: string[], theirs: string[]): string[] {
  const added = mine.filter((item) => !base.includes(item))
  const removed = new Set(base.filter((item) => !mine.includes(item)))
  const out = theirs.filter((item) => !removed.has(item))
  for (const item of added) if (!out.includes(item)) out.push(item)
  return out
}

interface Identified {
  id: string
}
type ItemMerge<T> = (base: T, mine: T, theirs: T) => Merged<T>
interface IdConflict<T> {
  id: string
  mine: T | null
  theirs: T | null
}

/** Merges two edited copies of a list whose items have ids. */
export function mergeById<T extends Identified>(base: T[], mine: T[], theirs: T[], mergeItem: ItemMerge<T>): { items: T[]; conflicts: IdConflict<T>[] } {
  const byId = (list: T[]) => new Map(list.map((item) => [item.id, item]))
  const was = byId(base)
  const here = byId(mine)
  const there = byId(theirs)
  const conflicts: IdConflict<T>[] = []
  const keep = new Map<string, T>()

  for (const id of new Set([...was.keys(), ...here.keys(), ...there.keys()])) {
    const b = was.get(id)
    const m = here.get(id)
    const t = there.get(id)
    if (b && m && t) {
      const merged = mergeItem(b, m, t)
      if (merged.conflict) {
        conflicts.push({ id, mine: m, theirs: t })
        keep.set(id, t)
      } else keep.set(id, merged.value)
    } else if (!b) {
      // Added on one side (or, unlikely, on both under one id).
      if (m && t && !same(m, t)) {
        conflicts.push({ id, mine: m, theirs: t })
        keep.set(id, t)
      } else {
        const added = t ?? m
        if (added) keep.set(id, added)
      }
    } else if (m && !t) {
      // The server deleted it: fine, unless this device changed it.
      if (!same(m, b)) conflicts.push({ id, mine: m, theirs: null })
    } else if (t && !m) {
      // This device deleted it: fine, unless the server changed it.
      if (same(t, b)) continue
      conflicts.push({ id, mine: null, theirs: t })
      keep.set(id, t)
    }
    // Deleted on both sides: gone.
  }
  return { items: mergeOrder(base, mine, theirs, keep), conflicts }
}

/**
 * This device's order if only it reordered, else the server's; an item
 * new on the other side goes in after the item it followed there.
 */
function mergeOrder<T extends Identified>(base: T[], mine: T[], theirs: T[], keep: Map<string, T>): T[] {
  const ids = (list: T[]) => list.map((item) => item.id)
  const baseIds = ids(base)
  const mineIds = ids(mine)
  const theirIds = ids(theirs)
  const inAll = new Set(baseIds.filter((id) => mineIds.includes(id) && theirIds.includes(id)))
  const shared = (list: string[]) => list.filter((id) => inAll.has(id))
  const theirsReordered = !same(shared(baseIds), shared(theirIds))
  const [primary, secondary] = theirsReordered ? [theirIds, mineIds] : [mineIds, theirIds]

  const order = primary.filter((id) => keep.has(id))
  secondary.forEach((id, i) => {
    if (!keep.has(id) || order.includes(id)) return
    let at = 0
    for (let before = i - 1; before >= 0; before--) {
      const found = order.indexOf(secondary[before]!)
      if (found !== -1) {
        at = found + 1
        break
      }
    }
    order.splice(at, 0, id)
  })
  for (const id of keep.keys()) if (!order.includes(id)) order.push(id)
  return order.flatMap((id) => keep.get(id) ?? [])
}

function mergeBlock(base: Block, mine: Block, theirs: Block): Merged<Block> {
  if (same(mine, base) || same(mine, theirs)) return { conflict: false, value: theirs }
  if (same(theirs, base)) return { conflict: false, value: mine }
  if (mine.type !== theirs.type) return { conflict: true }

  const label = mergeScalar(base.label, mine.label, theirs.label)
  const meta = mergeScalar(base.meta, mine.meta, theirs.meta)
  if (label.conflict || meta.conflict) return { conflict: true }
  const value = mergeBlockValue(base, mine, theirs)
  if (value.conflict) return { conflict: true }
  return { conflict: false, value: { ...theirs, label: label.value, meta: meta.value, value: value.value } }
}

function mergeBlockValue(base: Block, mine: Block, theirs: Block): Merged<unknown> {
  const plain = mergeScalar(base.value, mine.value, theirs.value)
  if (!plain.conflict) return plain
  const [b, m, t] = [base.value, mine.value, theirs.value]
  if (typeof b === 'string' && typeof m === 'string' && typeof t === 'string' && mine.type === 'text') {
    const text = merge3(b, m, t)
    return text.clean ? { conflict: false, value: text.text } : { conflict: true }
  }
  if (isItemList(b) && isItemList(m) && isItemList(t)) {
    const items = mergeById(b, m, t, (itemBase, itemMine, itemTheirs) => mergeScalar(itemBase, itemMine, itemTheirs))
    return items.conflicts.length > 0 ? { conflict: true } : { conflict: false, value: items.items }
  }
  return { conflict: true }
}

function isItemList(value: unknown): value is Identified[] {
  return Array.isArray(value) && value.every((item: unknown) => typeof item === 'object' && item !== null && typeof (item as Identified).id === 'string')
}

// ---- sameness ----------------------------------------------------------------

/**
 * Deep equality that ignores the order of an object's keys (the server
 * writes them sorted, the page does not). A missing key and an undefined
 * one are the same.
 */
export function same(a: unknown, b: unknown): boolean {
  return canonical(a) === canonical(b)
}

function canonical(value: unknown): string {
  return (
    JSON.stringify(value, (_key, inner: unknown) => {
      if (typeof inner !== 'object' || inner === null || Array.isArray(inner)) return inner
      const object = inner as Record<string, unknown>
      return Object.fromEntries(
        Object.keys(object)
          .sort()
          .filter((key) => object[key] !== undefined)
          .map((key) => [key, object[key]]),
      )
    }) ?? 'undefined'
  )
}

/** '2026-11-01' and '2026-11-01T00:00:00Z' are the same due date. */
export function sameDueDate(a: string | null | undefined, b: string | null | undefined): boolean {
  if (!a || !b) return !a && !b
  if (a === b) return true
  const at = Date.parse(a)
  return !Number.isNaN(at) && at === Date.parse(b)
}

// ---- settling conflicts ------------------------------------------------------

/** What separates the two halves of a text when both are kept. */
const BOTH_SEPARATOR = '\n\n---\n\n'

/** Whether keeping both means anything for this conflict. */
export function canKeepBoth(conflict: OfflineConflict): boolean {
  if (conflict.kind === 'description') return true
  return conflict.kind === 'block' && conflict.mine !== null && conflict.theirs !== null
}

/**
 * The merged card with the person's choices applied. `merged` holds the
 * server's value at every conflict (what mergeCard promises), so choosing
 * the server's changes nothing; `mine` is this device's copy, used to
 * place a block that is only there. A conflict nobody chose keeps the
 * server's.
 */
export function applyResolutions(merged: Card, mine: Card, conflicts: OfflineConflict[], choices: Record<string, ConflictChoice>): Card {
  const card: Card = { ...merged, blocks: [...merged.blocks] }
  for (const conflict of conflicts) {
    const choice = choices[conflict.id] ?? 'theirs'
    if (choice === 'theirs') continue
    if (conflict.kind === 'title') card.title = text(conflict.mine)
    else if (conflict.kind === 'due_date') card.due_date = typeof conflict.mine === 'string' ? conflict.mine : null
    else if (conflict.kind === 'description') card.description = choice === 'both' ? joinBoth(text(conflict.theirs), text(conflict.mine)) : text(conflict.mine)
    else card.blocks = resolveBlock(card.blocks, mine.blocks, conflict, choice)
  }
  return card
}

const text = (value: unknown): string => (typeof value === 'string' ? value : '')

function joinBoth(theirs: string, mine: string): string {
  if (!theirs.trim()) return mine
  if (!mine.trim()) return theirs
  return theirs + BOTH_SEPARATOR + mine
}

function resolveBlock(blocks: Block[], mineBlocks: Block[], conflict: OfflineConflict, choice: ConflictChoice): Block[] {
  const id = conflict.id.slice('block:'.length)
  const mine = conflict.mine as Block | null
  const theirs = conflict.theirs as Block | null
  const at = blocks.findIndex((block) => block.id === id)
  if (choice === 'mine') {
    if (!mine) return blocks.filter((block) => block.id !== id)
    if (at !== -1) return blocks.map((block) => (block.id === id ? mine : block))
    return insertAfterPredecessor(blocks, mineBlocks, mine)
  }
  // Both: one block holding both texts, or this device's copy beside the server's.
  if (!mine || !theirs) return blocks
  if (mine.type === 'text' && theirs.type === 'text') {
    return blocks.map((block) => (block.id === id ? { ...theirs, value: joinBoth(text(theirs.value), text(mine.value)) } : block))
  }
  const out = [...blocks]
  out.splice(at === -1 ? out.length : at + 1, 0, { ...mine, id: `${mine.id}-offline` })
  return out
}

function insertAfterPredecessor(blocks: Block[], order: Block[], block: Block): Block[] {
  const out = [...blocks]
  const i = order.findIndex((candidate) => candidate.id === block.id)
  for (let before = i - 1; before >= 0; before--) {
    const found = out.findIndex((candidate) => candidate.id === order[before]!.id)
    if (found !== -1) {
      out.splice(found + 1, 0, block)
      return out
    }
  }
  out.unshift(block)
  return out
}
