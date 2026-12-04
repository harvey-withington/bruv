// Merging a card file INTO a card that already exists, without losing
// anything on either side. This only plans: given the card and the file's
// card it works out the card's new blocks, tags, description and due date
// and counts what changed; applying the plan is the caller's.
//
// The rules:
// - A block matches one of the card's by key, else by label (trimmed, any
//   case). Each of the card's blocks is matched once at most.
// - A block of items that matches one of the same type gives it only the
//   items it lacks: by text for a checklist or list, by address for media,
//   by prompt for a survey, by option for a checkbox group. What the card
//   has is never touched, so a checklist keeps its ticks.
// - Any other match is kept on both sides: the file's block is added as a
//   copy named "… (Merged)" to tidy by hand, unless it is empty or says
//   the same, or a copy of it is there from an earlier merge, when it is
//   skipped. So merging the same file twice changes nothing.
// - A block that matches nothing is added if it has anything in it.
// - Added blocks get new ids, and keep their key only if no block of the
//   card has it.
// - The title and type stay the card's. The description is filled in if
//   empty, else added under a heading. The due date is filled in only if
//   empty. Tags are the union.
import type { Block, Card } from '../api/contract.gen'
import { isEmpty } from '../blocks/kinds'
import { metaOptions, newId as mintId } from '../blocks/values'
import { dueDateEdit, type ExportedCard } from './cardJson'

export interface MergeSummary {
  /** Blocks of items that gained at least one. */
  blocksMerged: number
  /** Matching blocks kept as a "(Merged)" copy. */
  blocksCopied: number
  /** Blocks with no match, added as they were. */
  blocksAdded: number
  /** Items added across the merged blocks. */
  itemsAdded: number
  tagsAdded: number
  descriptionChanged: boolean
  dueDateSet: boolean
}

/** What to change on the card: a field left out stays as it is. */
export interface MergePlan {
  blocks?: Block[]
  tags?: string[]
  description?: string
  due_date?: string
  summary: MergeSummary
}

export interface MergeLabels {
  /** Put after the label of a block kept as a copy: "(Merged)". */
  mergedSuffix: string
  /** The heading over a description added to one already there. */
  mergedHeading: string
}

export interface MergeOptions extends MergeLabels {
  /** Makes ids, so a test can know them. Given a prefix such as "blk". */
  newId?: (prefix: string) => string
}

export function isMergeNoop(summary: MergeSummary): boolean {
  return summary.blocksMerged + summary.blocksCopied + summary.blocksAdded + summary.tagsAdded === 0 && !summary.descriptionChanged && !summary.dueDateSet
}

// ---- what makes two items the same ------------------------------------------------

type Json = Record<string, unknown>

function isRecord(value: unknown): value is Json {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/** Text as compared: trimmed, single-spaced, any case. */
function norm(value: unknown): string {
  return typeof value === 'string' ? value.trim().replace(/\s+/g, ' ').toLowerCase() : ''
}

const by =
  (field: string) =>
  (item: unknown): string =>
    isRecord(item) ? norm(item[field]) : ''

function workspaceEntry(item: unknown): string {
  if (!isRecord(item) || typeof item.workspace_id !== 'string' || typeof item.path !== 'string') return ''
  return `${item.workspace_id}\u0000${item.path.replace(/\/+$/, '').toLowerCase()}`
}

interface ItemRule {
  /** The prefix the editors give a new item's id, so a merged item looks like any other. */
  prefix: string
  /** What an item is compared by; '' for one with nothing in it. */
  identity: (item: unknown) => string
}

const ITEM_RULES: Readonly<Record<string, ItemRule>> = {
  checklist: { prefix: 'ck', identity: by('text') },
  list: { prefix: 'li', identity: by('text') },
  media: { prefix: 'med', identity: by('url') },
  image: { prefix: 'med', identity: by('url') },
  survey: { prefix: 'sq', identity: by('prompt') },
  workspace_files: { prefix: 'wsf', identity: workspaceEntry },
}

function mergeItems(target: unknown, source: unknown, rule: ItemRule, newId: (prefix: string) => string): { value: unknown[]; added: number } {
  const value: unknown[] = Array.isArray(target) ? [...target] : []
  const seen = new Set(value.map(rule.identity))
  let added = 0
  for (const item of Array.isArray(source) ? source : []) {
    const identity = rule.identity(item)
    if (!identity || seen.has(identity) || !isRecord(item)) continue
    seen.add(identity)
    value.push({ ...item, id: newId(rule.prefix) })
    added++
  }
  return { value, added }
}

/** Adds the strings `extra` has and `have` lacks, comparing as `norm` does. */
function union(have: readonly string[], extra: readonly string[]): string[] {
  const seen = new Set(have.map(norm))
  const all = [...have]
  for (const item of extra) {
    if (!norm(item) || seen.has(norm(item))) continue
    seen.add(norm(item))
    all.push(item)
  }
  return all
}

const strings = (value: unknown): string[] => (Array.isArray(value) ? value.filter((item): item is string => typeof item === 'string') : [])

/** A checkbox group: its value is what is ticked, its options are in its settings. */
function mergeCheckboxGroup(target: Block, source: Block): { block: Block; added: number } {
  const options = metaOptions(target.meta)
  const ticked = strings(target.value)
  const sourceTicked = strings(source.value)
  const allOptions = union(options, [...metaOptions(source.meta), ...sourceTicked])
  const allTicked = union(ticked, sourceTicked)
  const added = allOptions.length - options.length
  if (added === 0 && allTicked.length === ticked.length) return { block: target, added: 0 }
  return { block: { ...target, value: allTicked, meta: added > 0 ? { ...target.meta, options: allOptions } : target.meta }, added }
}

// ---- comparing whole values -------------------------------------------------------

function hasNothing(value: unknown): boolean {
  if (typeof value === 'number') return false // a zero was chosen
  if (typeof value === 'string') return value.trim() === ''
  if (isRecord(value) && typeof value.url === 'string') return value.url.trim() === ''
  if (isRecord(value)) return Object.keys(value).length === 0 || isEmpty(value)
  return isEmpty(value)
}

/** A value as text that is the same for values that say the same: strings trimmed, keys in order. */
function canonical(value: unknown): string {
  if (typeof value === 'string') return JSON.stringify(value.trim())
  if (Array.isArray(value)) return `[${value.map(canonical).join(',')}]`
  if (isRecord(value)) {
    return `{${Object.keys(value)
      .sort()
      .map((key) => `${JSON.stringify(key)}:${canonical(value[key])}`)
      .join(',')}}`
  }
  return JSON.stringify(value ?? null)
}

const same = (a: unknown, b: unknown): boolean => canonical(a) === canonical(b)

// ---- the plan -----------------------------------------------------------------------

export function planCardMerge(target: Card, source: ExportedCard, options: MergeOptions): MergePlan {
  const newId = options.newId ?? mintId
  const summary: MergeSummary = { blocksMerged: 0, blocksCopied: 0, blocksAdded: 0, itemsAdded: 0, tagsAdded: 0, descriptionChanged: false, dueDateSet: false }
  const plan: MergePlan = { summary }

  const blocks = [...target.blocks]
  const usedKeys = new Set(blocks.flatMap((block) => block.key || []))
  const matched = new Set<string>()
  let changed = false

  const match = (block: Block): number => {
    const free = (candidate: Block) => !matched.has(candidate.id)
    const byKey = block.key ? blocks.findIndex((candidate) => candidate.key === block.key && free(candidate)) : -1
    if (byKey >= 0 || !norm(block.label)) return byKey
    return blocks.findIndex((candidate) => norm(candidate.label) === norm(block.label) && free(candidate))
  }
  const add = (block: Block, label: string, keepKey: boolean): void => {
    const { key, ...rest } = block
    const added: Block = { ...rest, id: newId('blk'), label }
    if (keepKey && key && !usedKeys.has(key)) {
      added.key = key
      usedKeys.add(key)
    }
    blocks.push(added)
    changed = true
  }
  const gained = (at: number, block: Block, added: number): void => {
    blocks[at] = block
    changed = true
    summary.blocksMerged++
    summary.itemsAdded += added
  }

  for (const block of source.blocks) {
    const at = match(block)
    const mine = blocks[at]
    if (!mine) {
      // A blank field, a divider: structure the card did not ask for, not content.
      if (hasNothing(block.value)) continue
      // One with no name matches nothing, so the same one added before is found by what it says.
      if (!block.key && !norm(block.label) && blocks.some((other) => other.type === block.type && !norm(other.label) && same(other.value, block.value))) continue
      add(block, block.label, true)
      summary.blocksAdded++
      continue
    }
    matched.add(mine.id)

    if (mine.type === block.type && block.type === 'checkbox_group') {
      const merged = mergeCheckboxGroup(mine, block)
      if (merged.block !== mine) gained(at, merged.block, merged.added)
      continue
    }
    const rule = mine.type === block.type ? ITEM_RULES[block.type] : undefined
    // An image is one picture now and was a list of them once: only lists merge item by item.
    if (rule && (Array.isArray(block.value) || Array.isArray(mine.value))) {
      const merged = mergeItems(mine.value, block.value, rule, newId)
      if (merged.added > 0) gained(at, { ...mine, value: merged.value }, merged.added)
      continue
    }

    if (hasNothing(block.value) || same(mine.value, block.value)) continue
    const label = `${block.label.trim()} ${options.mergedSuffix}`.trim()
    // The copy an earlier merge of the same file left is copy enough.
    if (blocks.some((other) => norm(other.label) === norm(label) && same(other.value, block.value))) continue
    add(block, label, false)
    summary.blocksCopied++
  }
  if (changed) plan.blocks = blocks

  const tags = [...target.tags]
  const seenTags = new Set(tags.map((tag) => tag.toLowerCase()))
  for (const tag of source.tags.map((raw) => raw.trim())) {
    if (!tag || seenTags.has(tag.toLowerCase())) continue
    seenTags.add(tag.toLowerCase())
    tags.push(tag)
    summary.tagsAdded++
  }
  if (summary.tagsAdded > 0) plan.tags = tags

  const theirs = source.description.trim()
  const mine = (target.description ?? '').trim()
  if (theirs && !mine.includes(theirs)) {
    plan.description = mine ? `${mine}\n\n---\n\n**${options.mergedHeading}**\n\n${theirs}` : theirs
    summary.descriptionChanged = true
  }

  const due = target.due_date ? null : dueDateEdit(source.due_date)
  if (due) {
    plan.due_date = due
    summary.dueDateSet = true
  }

  return plan
}
