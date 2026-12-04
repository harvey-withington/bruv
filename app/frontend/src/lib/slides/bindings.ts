// A slide can name a card and bind any of its fields to one of that
// card's blocks, so the slide shows what the card holds now. Which block
// types suit which field, and how a block's value is read into a field,
// are here; the backend reads them the same way for the output page.
import type { Block } from '../api/contract.gen'
import type { SlideFieldType } from './contentTypes'

const text = (value: unknown): string => (value === null || value === undefined ? '' : String(value))

const TEXT_BLOCKS = ['text', 'checklist', 'list', 'select', 'radio', 'number', 'date', 'url', 'progress', 'rating']

/** The block types that can supply a field of this type. */
export function blockTypesFor(type: SlideFieldType): readonly string[] {
  if (type === 'image') return ['image', 'media']
  return type === 'video' ? ['media'] : TEXT_BLOCKS
}

export const canBind = (block: Block, type: SlideFieldType): boolean => blockTypesFor(type).includes(block.type)

const urlOf = (value: unknown): string => (typeof value === 'object' && value !== null && 'url' in value ? text(value.url) : '')

/** A block's value as a field shows it: addresses for media (every picture of a gallery, one to a line; one video), words otherwise. */
export function blockValueFor(block: Block, type: SlideFieldType): string {
  const value = block.value
  if (type === 'image' || type === 'video') {
    if (typeof value === 'string') return value
    if (!Array.isArray(value)) return urlOf(value)
    const urls = value.map(urlOf).filter(Boolean)
    return type === 'image' ? urls.join('\n') : (urls[0] ?? '')
  }
  if (typeof value === 'string') return value
  if (typeof value === 'number' || typeof value === 'boolean') return String(value)
  if (Array.isArray(value)) {
    return value
      .map((item: unknown) => (typeof item === 'object' && item !== null && 'text' in item ? text(item.text) : ''))
      .filter(Boolean)
      .join('\n')
  }
  return urlOf(value)
}
