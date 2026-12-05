// An activity entry in words: what was done, and where the card was.
import type { Activity, Place } from './api/contract.gen'
import { t } from './i18n'

const KNOWN = new Set(['created', 'deleted', 'updated_title', 'updated_type', 'updated_field', 'updated_tags', 'updated_due_date', 'pinned', 'unpinned', 'commented'])

/** The words after who: "updated title of", "updated description on". An action this build does not know is shown as it is named. */
export function actionPhrase(entry: Pick<Activity, 'action' | 'field'>): string {
  if (!KNOWN.has(entry.action)) return entry.action.replace(/_/g, ' ')
  if (entry.action === 'updated_field') return t('activity.action.updated_field', { field: entry.field || t('activity.field_content') })
  return t(`activity.action.${entry.action}`)
}

/** "Brand / Stream / Project / Category", as 1.0 wrote it, leaving out what the entry does not name. */
export function placeLabel(place: Place | null): string {
  if (!place) return ''
  return [place.brand_name, place.stream_name, place.project_name, place.category_name].filter((name) => name !== '').join(' / ')
}

/** True when the entry has the words in its card, who did it, what was done or where. Case is ignored; no words matches everything. */
export function matchesActivity(entry: Activity, query: string): boolean {
  const words = query.trim().toLowerCase()
  if (!words) return true
  return [entry.card_title, entry.actor, actionPhrase(entry), placeLabel(entry.place)].some((text) => text.toLowerCase().includes(words))
}
