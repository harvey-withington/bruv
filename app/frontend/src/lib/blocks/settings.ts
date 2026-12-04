// The settings some blocks have besides their value: a number's limits
// and unit, a rating's number of stars. Read from and written to the
// block's meta.
import type { Block } from '../api/contract.gen'
import type { BlockChange } from './ops'
import { maxStars, metaNumber, metaText } from './values'

export function hasSettings(type: string): boolean {
  return type === 'number' || type === 'rating'
}

/** What the settings dialog edits, as typed: an empty limit is no limit. */
export interface SettingsDraft {
  min: string
  max: string
  suffix: string
  stars: string
}

const shown = (value: number | undefined) => (value === undefined ? '' : String(value))

export function settingsDraft(block: Block): SettingsDraft {
  return {
    min: shown(metaNumber(block.meta, 'min')),
    max: shown(metaNumber(block.meta, 'max')),
    suffix: metaText(block.meta, 'suffix'),
    stars: String(maxStars(metaNumber(block.meta, 'max'))),
  }
}

/** A typed limit as a number; nothing, or not a number, is no limit. */
function limit(typed: string): number | undefined {
  const value = typed.trim() === '' ? NaN : Number(typed)
  return Number.isFinite(value) ? value : undefined
}

/** Whether a number's limits make sense together. */
export function limitsInOrder(draft: SettingsDraft): boolean {
  const min = limit(draft.min)
  const max = limit(draft.max)
  return min === undefined || max === undefined || min <= max
}

/** The change that writes a draft to a block of this type. */
export function settingsChange(type: string, draft: SettingsDraft): BlockChange {
  if (type === 'rating') return { meta: { max: maxStars(limit(draft.stars)) } }
  return { meta: { min: limit(draft.min), max: limit(draft.max), suffix: draft.suffix.trim() || undefined } }
}
