// A template's "Pre-populate": the blocks whose starting content a
// template may set (1.0's list), whether a block of a saved template has
// any, and what unticking it clears. Text, checklists and lists start
// with a value; a choice starts with its options; a number with its
// limits and unit; a rating with its number of stars.
import type { Block } from '../api/contract.gen'
import type { BlockChange } from './ops'
import { asChecklist, asList, asText, metaFlag, metaNumber, metaOptions, metaText } from './values'

const PREPOPULABLE = ['text', 'checklist', 'list', 'select', 'number', 'rating', 'radio', 'checkbox_group'] as const

/** What a template gives a block of this type to start with: its value, or its options or settings. */
export type PrepopulateKind = 'value' | 'options' | 'settings'

export function canPrepopulate(type: string): boolean {
  return (PREPOPULABLE as readonly string[]).includes(type)
}

export function prepopulateKind(type: string): PrepopulateKind {
  if (type === 'text' || type === 'checklist' || type === 'list') return 'value'
  if (type === 'number' || type === 'rating') return 'settings'
  return 'options'
}

/** Whether a template's block already sets what a card starts with, so its Pre-populate starts ticked. */
export function isPrepopulated(block: Block): boolean {
  switch (block.type) {
    case 'text':
      return asText(block.value) !== ''
    case 'checklist':
      return asChecklist(block.value).length > 0
    case 'list':
      return asList(block.value).length > 0
    case 'select':
      return metaOptions(block.meta).length > 0 || metaFlag(block.meta, 'multi')
    case 'radio':
    case 'checkbox_group':
      return metaOptions(block.meta).length > 0
    case 'number':
      return metaNumber(block.meta, 'min') !== undefined || metaNumber(block.meta, 'max') !== undefined || metaText(block.meta, 'suffix') !== ''
    case 'rating': {
      const max = metaNumber(block.meta, 'max')
      return max !== undefined && max !== 5
    }
    default:
      return false
  }
}

/** The change that takes away what Pre-populate set, as 1.0's untick did. */
export function clearPrepopulated(type: string): BlockChange {
  switch (type) {
    case 'text':
      return { value: '' }
    case 'checklist':
    case 'list':
      return { value: [] }
    case 'select':
      return { meta: { options: [], multi: undefined } }
    case 'radio':
    case 'checkbox_group':
      return { meta: { options: [] } }
    case 'number':
      return { meta: { min: undefined, max: undefined, suffix: undefined } }
    case 'rating':
      return { meta: { max: 5 } }
    default:
      return {}
  }
}
