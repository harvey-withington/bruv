// What the screens say about a card kept on this device.
import { t } from '../i18n'
import { relativeTime } from '../relativeTime'
import type { OfflineConflict } from './merge'
import type { OfflineCardSummary } from './records'

/** One line saying where a card stands: "Up to date 5m ago", "Needs your choice"... */
export function statusText(summary: OfflineCardSummary, working: boolean): string {
  if (summary.status === 'conflict') return t('offline.status.conflict')
  if (summary.status === 'error') return t('offline.status.error')
  if (summary.status === 'pending') {
    if (summary.created) return t('offline.status.created')
    return t(working ? 'offline.status.saved_here' : 'offline.status.pending')
  }
  return t('offline.status.synced', { when: relativeTime(new Date(summary.syncedAt ?? summary.fetchedAt).toISOString()) })
}

/** How loud a card's mark is: quiet when up to date, noticed with edits waiting, a warning when it needs the person. */
export type MarkTone = 'quiet' | 'pending' | 'attention'

export function markTone(summary: OfflineCardSummary): MarkTone {
  if (summary.status === 'conflict' || summary.status === 'error') return 'attention'
  return summary.status === 'pending' ? 'pending' : 'quiet'
}

/** What a conflict is about: "Title", "Due date", "Field: Notes"... */
export function conflictLabel(conflict: OfflineConflict): string {
  if (conflict.kind === 'block') return t('offline.conflict.block', { label: conflict.label || t('offline.conflict.unnamed') })
  return t(`offline.conflict.${conflict.kind}`)
}

/** One side of a conflict as text to show. A block shows its value, not how it is stored. */
export function conflictValueText(conflict: OfflineConflict, side: 'mine' | 'theirs'): string {
  const value = conflict[side]
  if (value === null || value === undefined) return t(conflict.kind === 'block' ? 'offline.value.deleted' : 'offline.value.empty')
  if (conflict.kind === 'due_date') return String(value).slice(0, 10)
  if (conflict.kind === 'block') return blockValueText((value as { value?: unknown }).value)
  return typeof value === 'string' && value.trim() ? value : t('offline.value.empty')
}

function blockValueText(value: unknown): string {
  if (value === null || value === undefined || value === '') return t('offline.value.empty')
  if (typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean') return String(value)
  if (!Array.isArray(value)) return JSON.stringify(value, null, 2)
  return value
    .map((item: unknown) => {
      if (typeof item === 'string') return `• ${item}`
      if (typeof item === 'object' && item !== null && 'text' in item) {
        const { text, done } = item as { text: unknown; done?: unknown }
        return `${done === undefined ? '•' : done ? '☑' : '☐'} ${String(text)}`
      }
      return JSON.stringify(item)
    })
    .join('\n')
}

/** What a place needs to be named: the names on the way down to a category. */
export interface NamedPlace {
  brand: { name: string }
  stream: { name: string }
  project: { name: string }
  category: { name: string }
}

/** Where a card is filed, a line for each place: "Home › Blog › Writing › Drafts". Filed nowhere, it is in the Inbox; places the device does not know are left out. */
export function placesText(categoryIds: readonly string[], find: (categoryId: string) => NamedPlace | null): string {
  if (categoryIds.length === 0) return t('offline.place_inbox')
  return categoryIds
    .flatMap((id) => {
      const place = find(id)
      return place ? [[place.brand.name, place.stream.name, place.project.name, place.category.name].join(' › ')] : []
    })
    .join('\n')
}
