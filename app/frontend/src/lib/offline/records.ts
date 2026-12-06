// What the offline engine knows about a card's record without asking
// anything: how to make one, whether it holds edits, what the UI is told.
import type { Card, FileAttachment } from '../api/contract.gen'
import type { OfflineCardRecord, OfflineFileInfo, OfflineSkip } from './storage'
import { cardKey } from './storage'

export type OfflineCardStatus = 'synced' | 'pending' | 'conflict' | 'error'

/** What the UI shows for one card kept on the device. */
export interface OfflineCardSummary {
  cardId: string
  title: string
  status: OfflineCardStatus
  fetchedAt: number
  syncedAt: number | null
  /** How many conflicts wait to be settled. */
  conflicts: number
  syncError: string | null
  /** The categories it is filed in, as last seen; none is the Inbox. */
  categoryIds: string[]
  /** The bytes kept for it: the card and its attachments. */
  bytes: number
  /** Made on this device while offline; the server has no such card yet. */
  created: boolean
  /** The ids of the attachments whose bytes are on the device. */
  kept: string[]
  /** The card's attachments that are not, and why. */
  skipped: OfflineSkip[]
}

/** Attachments added on this device have ids that start with this until they are taken home. */
export const PENDING_PREFIX = 'offline-'

export function newRecord(scope: string, card: Card, categoryIds: string[], now: number): OfflineCardRecord {
  return {
    key: cardKey(scope, card.id),
    scope,
    cardId: card.id,
    base: card,
    local: null,
    categoryIds,
    conflicts: [],
    conflictServer: null,
    resolutions: {},
    markedAt: now,
    fetchedAt: now,
    syncedAt: null,
    syncError: null,
    files: {},
    created: false,
    pendingAttachments: [],
  }
}

/** Nothing of this card waits to be taken home. */
export function isClean(record: OfflineCardRecord): boolean {
  return !record.created && record.pendingAttachments.length === 0 && record.local === null && record.conflicts.length === 0
}

export function allResolved(record: OfflineCardRecord): boolean {
  return record.conflicts.every((conflict) => record.resolutions[conflict.id])
}

export function summarize(record: OfflineCardRecord): OfflineCardSummary {
  const card = record.local ?? record.base
  let status: OfflineCardStatus = 'synced'
  if (record.conflicts.length > 0 && !allResolved(record)) status = 'conflict'
  else if (!isClean(record)) status = 'pending'
  else if (record.syncError) status = 'error'
  let bytes = JSON.stringify(card).length
  for (const file of Object.values(record.files)) bytes += file.size
  return {
    cardId: record.cardId,
    title: card.title,
    status,
    fetchedAt: record.fetchedAt,
    syncedAt: record.syncedAt,
    conflicts: record.conflicts.length,
    syncError: record.syncError,
    categoryIds: record.categoryIds,
    bytes,
    created: record.created,
    kept: Object.keys(record.files),
    skipped: record.skipped ?? [],
  }
}

export function cloneCard(card: Card): Card {
  return JSON.parse(JSON.stringify(card)) as Card
}

export function sameCard(a: Card, b: Card): boolean {
  return JSON.stringify(a) === JSON.stringify(b)
}

/** How a kept file is listed on the card while it waits to be taken home. */
export function asAttachment(info: OfflineFileInfo, addedAt: string): FileAttachment {
  return { id: info.id, name: info.name, mime: info.mime, size: info.size, added_at: addedAt }
}

const MIMES: Record<string, string> = {
  pdf: 'application/pdf',
  png: 'image/png',
  jpg: 'image/jpeg',
  jpeg: 'image/jpeg',
  gif: 'image/gif',
  webp: 'image/webp',
  heic: 'image/heic',
  svg: 'image/svg+xml',
  md: 'text/markdown',
  markdown: 'text/markdown',
  txt: 'text/plain',
  json: 'application/json',
  csv: 'text/csv',
  fountain: 'text/plain',
}

/** What the server would call a file of this name: enough for the preview to choose how to show it. */
export function guessMime(name: string): string {
  return MIMES[name.toLowerCase().split('.').pop() ?? ''] ?? 'application/octet-stream'
}
