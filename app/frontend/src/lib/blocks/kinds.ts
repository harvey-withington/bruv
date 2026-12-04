// The block types: the one list every picker, editor switch and default
// comes from. Order is the order the picker shows them in.
import { Bell, Calendar, ChartColumn, ChevronDown, CircleDot, ClipboardList, Film, FolderTree, Hash, Image, Link, List, ListChecks, ListTodo, Minus, Presentation, Star, ToggleLeft, Type } from 'lucide-svelte'
import type { Block } from '../api/contract.gen'
import { t } from '../i18n'
import { asChecklist, type Meta } from './values'

export const BLOCK_TYPES = [
  'text',
  'checklist',
  'list',
  'media',
  'url',
  'divider',
  'select',
  'number',
  'date',
  'rating',
  'checkbox',
  'radio',
  'checkbox_group',
  'image',
  'progress',
  'alarm',
  'survey',
  'slide_deck',
  'workspace_files',
] as const
export type BlockType = (typeof BLOCK_TYPES)[number]

/** The channels a new alarm rings on. */
export const DEFAULT_ALARM_CHANNELS = 'in-app,system'

/** A Lucide icon component. */
export type BlockIcon = typeof Type

interface Kind {
  icon: BlockIcon
  /** The value of a block with nothing in it: what a new one starts with, and what Clear leaves. */
  empty: () => unknown
  /** The settings a new block of this type starts with. */
  meta?: () => Record<string, unknown>
}

const text = () => ''
const none = () => null
const zero = () => 0
const items = (): unknown[] => []
const options = () => ({ options: [1, 2, 3].map((n) => t('block.default_option', { n })) })

const KINDS: Record<BlockType, Kind> = {
  text: { icon: Type, empty: text },
  checklist: { icon: ListTodo, empty: items },
  list: { icon: List, empty: items },
  media: { icon: Film, empty: items },
  url: { icon: Link, empty: text },
  divider: { icon: Minus, empty: none },
  select: { icon: ChevronDown, empty: text, meta: options },
  number: { icon: Hash, empty: zero },
  date: { icon: Calendar, empty: text },
  rating: { icon: Star, empty: zero, meta: () => ({ max: 5 }) },
  checkbox: { icon: ToggleLeft, empty: () => false },
  radio: { icon: CircleDot, empty: text, meta: options },
  checkbox_group: { icon: ListChecks, empty: items, meta: options },
  image: { icon: Image, empty: none },
  progress: { icon: ChartColumn, empty: zero },
  alarm: { icon: Bell, empty: none, meta: () => ({ alarm_channels: DEFAULT_ALARM_CHANNELS }) },
  survey: { icon: ClipboardList, empty: items },
  slide_deck: { icon: Presentation, empty: () => ({ slides: [] }) },
  workspace_files: { icon: FolderTree, empty: items },
}

export function isBlockType(type: string): type is BlockType {
  return type in KINDS
}

export function blockIcon(type: BlockType): BlockIcon {
  return KINDS[type].icon
}

/** The value of an empty block of this type (null for a type this version does not know). */
export function emptyValue(type: string): unknown {
  return isBlockType(type) ? KINDS[type].empty() : null
}

export function startingMeta(type: BlockType): Meta {
  return KINDS[type].meta?.()
}

/** Whether there is nothing in the block to clear. */
export function isEmpty(value: unknown): boolean {
  if (value === null || value === undefined || value === '' || value === 0 || value === false) return true
  if (Array.isArray(value)) return value.length === 0
  if (typeof value === 'object' && 'slides' in value) return !Array.isArray(value.slides) || value.slides.length === 0
  return false
}

/** What a block is called: its label, else its key, else its type. */
export function blockName(block: Block): string {
  return block.label || block.key || block.type
}

/** The count shown beside a block's name: "2/5" for a checklist, the number of items for a list. */
export function blockBadge(block: Block): string {
  if (!Array.isArray(block.value) || block.value.length === 0) return ''
  switch (block.type) {
    case 'checklist': {
      const list = asChecklist(block.value)
      return `${list.filter((item) => item.done).length}/${list.length}`
    }
    case 'list':
    case 'media':
    case 'workspace_files':
      return String(block.value.length)
    default:
      return ''
  }
}

/** Types whose body can be folded away (a divider is only its line). */
export function isCollapsible(block: Block): boolean {
  return block.type !== 'divider'
}

/** Types that have a list of options to edit. */
export function hasOptions(type: string): boolean {
  return type === 'select' || type === 'radio' || type === 'checkbox_group'
}
