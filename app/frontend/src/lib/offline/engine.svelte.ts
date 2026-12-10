// Offline cards: the engine every call about a vault goes through.
//
// Online, a call goes to the server as it always did, and the engine keeps
// the device's copy of each card marked for offline fresh from what comes
// back. Offline, or when a call fails for want of a network, the engine
// answers from that copy instead: reads from what it kept, edits into a
// working copy of the card. Back online, `sync()` takes each working copy
// home: saved against the revision it was made on, merged three ways when
// the card moved meanwhile, and handed to the person only where both sides
// changed the same thing.
//
// What goes offline is a card's content (title, description, due date,
// tags, blocks) and attachments added to it. Its type, where it is filed
// and everything else need the server.
import { untrack } from 'svelte'
import { ApiError, type Call } from '../api/client'
import type { AttachmentDraft, Card, CardDetail, CardEdit, WorkspaceFileContent } from '../api/contract.gen'
import { fileFromBase64, readBase64, readText } from '../files'
import { t } from '../i18n'
import { uuid } from '../ids'
import { errorMessage } from '../toast.svelte'
import { withEdit } from '../vault.svelte'
import { applyResolutions, cardEditBetween, isEmptyEdit, mergeCard, type ConflictChoice, type OfflineConflict } from './merge'
import { allResolved, asAttachment, cloneCard, guessMime, isClean, newRecord, PENDING_PREFIX, sameCard, summarize, type OfflineCardSummary } from './records'
import { cardKey, fileKey, responseKey, type OfflineCardRecord, type OfflineFileInfo, type OfflineSkip, type OfflineStorage } from './storage'

/** A call the device cannot answer by itself. */
export class OfflineUnavailableError extends ApiError {
  constructor() {
    super(t('offline.error.unavailable'), 'unavailable')
    this.name = 'OfflineUnavailableError'
  }
}

/** How the engine reaches the vault it keeps cards of. */
export interface OfflineLink {
  send: Call
  /** The bytes at an address the vault gave for an attachment. */
  fetchFile: (path: string) => Promise<Blob>
}

export interface SyncReport {
  synced: number
  conflicts: number
  failed: number
}

export interface OfflineEngineOptions {
  storage: OfflineStorage
  /** Attachments bigger than this are not kept (25 MB unless said). */
  maxFileBytes?: number
  /** A sync took something home or found conflicts. */
  onReport?: (report: SyncReport) => void
  now?: () => number
}

// Reads kept for a marked card (its id is the first parameter), and reads
// about the whole vault kept while any card is marked: what the card
// dialog needs to show a card.
const CARD_READS = new Set(['ListCardComments'])
const VAULT_READS = new Set(['GetTree', 'ListCardTypes', 'ListCardTemplates', 'GetTagColors'])
/** Calls that answer with the card as saved: each freshens a copy with no edits. */
const CARD_RESULTS = new Set(['UpdateCard', 'ApplyCardType', 'CreateCardAttachment', 'DeleteCardAttachment'])
/** Calls a card with edits waiting keeps answering itself, so its edits stay in order. */
const LOCAL_FIRST = new Set(['GetCard', 'UpdateCard'])
/** Calls that leave something to take home. */
const WRITES = new Set(['UpdateCard', 'CreateCardAttachment', 'DeleteCardAttachment'])

/** How long a downloaded copy counts as fresh. */
const REFRESH_AFTER_MS = 2 * 60 * 1000
const DEFAULT_MAX_FILE_BYTES = 25 * 1024 * 1024
/** How often a save is tried again when the card keeps changing at home. */
const MAX_ATTEMPTS = 3

const isNetworkError = (error: unknown): boolean => (error instanceof ApiError && error.code === 'unavailable') || error instanceof TypeError
const isConflict = (error: unknown): boolean => error instanceof ApiError && error.code === 'conflict'
const cardIdOf = (params: unknown[]): string => (typeof params[0] === 'string' ? params[0] : '')

export class OfflineEngine {
  /** The server and vault the copies are of; null until attached. */
  scope = $state<string | null>(null)
  cards = $state<OfflineCardSummary[]>([])
  /** Working offline: every call is answered from the device. */
  working = $state(false)
  syncing = $state(false)

  #link: OfflineLink | null = null
  readonly #locks = new Map<string, Promise<unknown>>()
  /** Addresses handed out for kept files, by file key. */
  readonly #objectURLs = new Map<string, string>()
  #syncRun: Promise<SyncReport> | null = null
  #syncAgain = false
  readonly #options: OfflineEngineOptions
  readonly #storage: OfflineStorage
  readonly #now: () => number

  constructor(options: OfflineEngineOptions) {
    this.#options = options
    this.#storage = options.storage
    this.#now = options.now ?? Date.now
  }

  /** Points the engine at a server's vault. Rejects, and stays out of the way, where the device has nowhere to keep cards. */
  async attach(scope: string, link: OfflineLink): Promise<void> {
    this.scope = scope
    this.#link = link
    try {
      await this.#refreshSummaries()
    } catch (error) {
      this.detach()
      throw error
    }
  }

  detach(): void {
    this.scope = null
    this.#link = null
    this.cards = []
    this.working = false
  }

  /** Attachments bigger than this are not kept. */
  get maxFileBytes(): number {
    return this.#options.maxFileBytes ?? DEFAULT_MAX_FILE_BYTES
  }

  isMarked(cardId: string): boolean {
    return this.cards.some((card) => card.cardId === cardId)
  }

  summary(cardId: string): OfflineCardSummary | undefined {
    return this.cards.find((card) => card.cardId === cardId)
  }

  /** How many cards have something waiting to go home, or need the person. */
  get pendingCount(): number {
    return this.cards.filter((card) => card.status !== 'synced').length
  }

  /** Starts or stops working offline. Stopping takes edits home and freshens the copies. */
  setWorking(working: boolean): void {
    if (this.working === working) return
    this.working = working
    if (!working) void this.afterReconnect()
  }

  /** The server is in reach again: take edits home, then freshen the copies without any. */
  async afterReconnect(): Promise<void> {
    if (this.working || !this.scope) return
    await this.sync()
    await this.refreshAll()
  }

  // ---- marking ---------------------------------------------------------------

  /** Keeps a card on this device, and downloads it now. */
  async mark(cardId: string): Promise<void> {
    const scope = this.#attached()
    const key = cardKey(scope, cardId)
    const detail = (await this.#transport()('GetCard', [cardId])) as CardDetail
    await this.#withCard(key, async () => {
      if (!(await this.#storage.getCard(key))) await this.#storage.putCard(newRecord(scope, detail.card, detail.category_ids, this.#now()))
    })
    await this.#refreshSummaries() // marked from here on, so what it reads is kept
    await this.download(cardId)
  }

  /** Makes a card on this device while offline. It is filed nowhere, and made at home under the same id by the next sync. */
  async createOffline(title: string): Promise<Card> {
    const scope = this.#attached()
    const now = new Date(this.#now()).toISOString()
    const card: Card = { id: uuid(), type: '', title, description: '', created_at: now, updated_at: now, rev: 0, context_level: 'project', due_date: null, tags: [], blocks: [], file_attachments: [] }
    await this.#storage.putCard({ ...newRecord(scope, card, [], this.#now()), created: true })
    await this.#refreshSummaries()
    return card
  }

  /** Stops keeping a card. Edits not yet taken home go with it: the caller asks first. */
  async unmark(cardId: string): Promise<void> {
    const scope = this.#attached()
    const key = cardKey(scope, cardId)
    await this.#withCard(key, async () => {
      const record = await this.#storage.getCard(key)
      for (const id of Object.keys(record?.files ?? {})) await this.#dropFile(scope, cardId, id)
      await this.#storage.deleteCard(key)
      await this.#storage.deleteResponses(scope, cardId)
    })
    if ((await this.#storage.listCards(scope)).length === 0) await this.#storage.deleteResponses(scope, undefined)
    await this.#refreshSummaries()
  }

  /** Downloads a marked card again: the card, its attachments and what the card dialog reads. A card with edits waiting keeps them. */
  async download(cardId: string): Promise<void> {
    const scope = this.#attached()
    const send = this.#transport()
    const key = cardKey(scope, cardId)
    const detail = (await send('GetCard', [cardId])) as CardDetail
    await this.#withCard(key, async () => {
      const record = await this.#storage.getCard(key)
      if (!record) return
      if (isClean(record)) record.base = detail.card
      record.categoryIds = detail.category_ids
      record.fetchedAt = this.#now()
      await this.#storage.putCard(record)
    })
    await this.#downloadFiles(scope, detail.card)
    const keep = async (method: string, params: unknown[]): Promise<void> => {
      try {
        await this.#keepRead(scope, method, params, await send(method, params))
      } catch (error) {
        if (isNetworkError(error)) throw error
        // The server would not say: the card opens without it.
      }
    }
    for (const method of CARD_READS) await keep(method, [cardId])
    for (const method of VAULT_READS) await keep(method, [])
    await this.#refreshSummaries()
  }

  /**
   * Keeps the bytes of the card's attachments that fit; a file it already
   * has is not fetched again, and one the card lost is dropped. What it
   * doesn't keep is noted with why, so the card can say so.
   */
  async #downloadFiles(scope: string, card: Card): Promise<void> {
    const link = this.#link
    if (!link) return
    const max = this.maxFileBytes
    const key = cardKey(scope, card.id)
    const before = (await this.#storage.getCard(key))?.files ?? {}
    const files: Record<string, OfflineFileInfo> = {}
    const skipped: OfflineSkip[] = []
    for (const attachment of card.file_attachments ?? []) {
      if (attachment.size > max) {
        skipped.push({ id: attachment.id, name: attachment.name, reason: 'too_big' })
        continue
      }
      const info: OfflineFileInfo = { id: attachment.id, name: attachment.name, mime: attachment.mime, size: attachment.size }
      const at = fileKey(scope, card.id, attachment.id)
      if (before[attachment.id]?.size === attachment.size && (await this.#storage.getFile(at))) {
        files[attachment.id] = info
        continue
      }
      try {
        const path = (await link.send('GetCardAttachmentURL', [card.id, attachment.id])) as string
        await this.#storage.putFile({ ...info, key: at, scope, cardId: card.id, blob: await link.fetchFile(path) })
        this.#revokeURL(at)
        files[attachment.id] = info
      } catch (error) {
        if (isNetworkError(error)) throw error
        // Gone or unreadable at home: it will not open offline.
        skipped.push({ id: attachment.id, name: attachment.name, reason: 'failed' })
      }
    }
    await this.#withCard(key, async () => {
      const record = await this.#storage.getCard(key)
      if (!record) return
      // What was added on this device and waits to go home stays.
      for (const pending of record.pendingAttachments) files[pending.id] = pending
      for (const id of Object.keys(record.files)) if (!files[id]) await this.#dropFile(scope, card.id, id)
      record.files = files
      record.skipped = skipped
      await this.#storage.putCard(record)
    })
  }

  async #dropFile(scope: string, cardId: string, attachmentId: string): Promise<void> {
    const at = fileKey(scope, cardId, attachmentId)
    this.#revokeURL(at)
    await this.#storage.deleteFile(at)
  }

  #revokeURL(at: string): void {
    const url = this.#objectURLs.get(at)
    if (url && typeof URL.revokeObjectURL === 'function') URL.revokeObjectURL(url)
    this.#objectURLs.delete(at)
  }

  /** An address for a kept file: what the vault's own address for it is answered with offline. */
  async #fileURL(scope: string, cardId: string, attachmentId: string): Promise<string | null> {
    const at = fileKey(scope, cardId, attachmentId)
    const known = this.#objectURLs.get(at)
    if (known) return known
    const file = await this.#storage.getFile(at)
    if (!file) return null
    // Typed, so the browser shows a PDF as a PDF and not as bytes.
    const url = URL.createObjectURL(file.blob.type ? file.blob : new Blob([file.blob], { type: file.mime }))
    this.#objectURLs.set(at, url)
    return url
  }

  /** Downloads again every card without edits whose copy is no longer fresh. */
  async refreshAll(): Promise<void> {
    if (!this.scope || this.working) return
    for (const record of await this.#storage.listCards(this.scope)) {
      if (!isClean(record) || this.#now() - record.fetchedAt < REFRESH_AFTER_MS) continue
      try {
        await this.download(record.cardId)
      } catch (error) {
        if (isNetworkError(error)) return
        // Deleted at home: the copy stays until the person stops keeping it.
      }
    }
  }

  /** The server says a card changed: a copy without edits takes it. */
  noteServerCard(card: Card): void {
    if (this.scope && this.isMarked(card.id)) void this.#refreshBase(this.scope, card).catch(() => {})
  }

  // ---- answering calls -------------------------------------------------------

  /**
   * Sends one call to the server, or answers it from the device's copy.
   * Untracked: a call made inside an effect must not come to depend on
   * the engine's state, which answering it may change.
   */
  handle(method: string, params: unknown[], send: Call): Promise<unknown> {
    return untrack(() => this.#route(method, params, send))
  }

  async #route(method: string, params: unknown[], send: Call): Promise<unknown> {
    if (!this.scope) return send(method, params)
    if (this.working) return this.#answer(method, params)

    const summary = this.summary(cardIdOf(params))
    // A card made offline is not at home yet, and one with edits waiting
    // keeps taking them here until they have gone home.
    if (summary && (summary.created || (LOCAL_FIRST.has(method) && (summary.status === 'pending' || summary.status === 'conflict')))) {
      const value = await this.#answer(method, params)
      if (WRITES.has(method)) void this.sync()
      return value
    }
    try {
      const value = await send(method, params)
      void this.#record(method, params, value).catch(() => {})
      return value
    } catch (error) {
      if (isNetworkError(error) && (await this.#canAnswer(method, params))) return this.#answer(method, params)
      throw error
    }
  }

  async #canAnswer(method: string, params: unknown[]): Promise<boolean> {
    const scope = this.scope
    if (!scope) return false
    const cardId = cardIdOf(params)
    if (this.isMarked(cardId)) {
      if (method === 'GetCard' || method === 'UpdateCard' || method === 'CreateCardAttachment') return true
      if (method === 'GetCardAttachmentURL' || method === 'GetCardAttachmentText') return Boolean(await this.#storage.getFile(fileKey(scope, cardId, String(params[1]))))
    }
    if (!CARD_READS.has(method) && !VAULT_READS.has(method)) return false
    return Boolean(await this.#storage.getResponse(responseKey(scope, method, params)))
  }

  async #answer(method: string, params: unknown[]): Promise<unknown> {
    const scope = this.#attached()
    const cardId = cardIdOf(params)
    const summary = this.summary(cardId)
    if (summary) {
      const attachmentId = String(params[1])
      if (method === 'GetCard') {
        const record = await this.#storage.getCard(cardKey(scope, cardId))
        if (record) return { card: record.local ?? record.base, category_ids: record.categoryIds } satisfies CardDetail
      } else if (method === 'UpdateCard') return this.#editLocally(scope, cardId, params[1] as CardEdit)
      else if (method === 'CreateCardAttachment') return this.#attachLocally(scope, cardId, params[1] as AttachmentDraft)
      else if (method === 'DeleteCardAttachment' && attachmentId.startsWith(PENDING_PREFIX)) return this.#removePending(scope, cardId, attachmentId)
      else if (method === 'GetCardAttachmentURL') {
        const url = await this.#fileURL(scope, cardId, attachmentId)
        if (url) return url
      } else if (method === 'GetCardAttachmentText') {
        const file = await this.#storage.getFile(fileKey(scope, cardId, attachmentId))
        if (file) return { content: await readText(file.blob), stamp: { size: file.size } } satisfies WorkspaceFileContent
      } else if (summary.created && method === 'DeleteCard') {
        // Nothing of it is at home: throwing it away is forgetting it.
        await this.unmark(cardId)
        return null
      } else if (summary.created && CARD_READS.has(method)) return []
    }
    if (CARD_READS.has(method) || VAULT_READS.has(method)) {
      const kept = await this.#storage.getResponse(responseKey(scope, method, params))
      if (kept) return kept.value
    }
    throw new OfflineUnavailableError()
  }

  /** Keeps the device's copies fresh from what the server just answered. */
  async #record(method: string, params: unknown[], value: unknown): Promise<void> {
    const scope = this.scope
    if (!scope || this.cards.length === 0) return
    const cardId = cardIdOf(params)
    if (this.isMarked(cardId)) {
      if (method === 'GetCard') {
        const detail = value as CardDetail
        await this.#refreshBase(scope, detail.card, detail.category_ids)
      } else if (CARD_RESULTS.has(method)) await this.#refreshBase(scope, value as Card)
    }
    await this.#keepRead(scope, method, params, value)
  }

  async #keepRead(scope: string, method: string, params: unknown[], value: unknown): Promise<void> {
    if (value === undefined) return
    const cardId = CARD_READS.has(method) ? cardIdOf(params) : undefined
    if (cardId === undefined ? !VAULT_READS.has(method) : !this.isMarked(cardId)) return
    await this.#storage.putResponse({ key: responseKey(scope, method, params), scope, cardId, value, at: this.#now() })
  }

  async #refreshBase(scope: string, card: Card, categoryIds?: string[]): Promise<void> {
    const key = cardKey(scope, card.id)
    await this.#withCard(key, async () => {
      const record = await this.#storage.getCard(key)
      if (!record || !isClean(record)) return
      record.base = card
      if (categoryIds) record.categoryIds = categoryIds
      record.fetchedAt = this.#now()
      await this.#storage.putCard(record)
    })
    await this.#refreshSummaries()
  }

  // ---- edits kept here -------------------------------------------------------

  async #editLocally(scope: string, cardId: string, edit: CardEdit): Promise<Card> {
    if (typeof edit.title === 'string' && !edit.title.trim()) throw new ApiError(t('offline.error.untitled'), 'invalid')
    const card = await this.#change(scope, cardId, (work) => withEdit(work, edit))
    await this.#refreshSummaries()
    return card
  }

  /** An attachment added offline: kept under an id of the device's own, listed on the card at once, uploaded by the next sync. */
  async #attachLocally(scope: string, cardId: string, draft: AttachmentDraft): Promise<Card> {
    const mime = guessMime(draft.name)
    const blob = fileFromBase64(draft.data, draft.name, mime)
    const info: OfflineFileInfo = { id: PENDING_PREFIX + uuid(), name: draft.name, mime, size: blob.size }
    await this.#storage.putFile({ ...info, key: fileKey(scope, cardId, info.id), scope, cardId, blob })
    const card = await this.#change(scope, cardId, (work, record) => {
      record.files[info.id] = info
      record.pendingAttachments.push(info)
      return { ...work, file_attachments: [...(work.file_attachments ?? []), asAttachment(info, new Date(this.#now()).toISOString())] }
    })
    await this.#refreshSummaries()
    return card
  }

  /** Taking back an attachment added offline forgets it. */
  async #removePending(scope: string, cardId: string, attachmentId: string): Promise<Card> {
    const card = await this.#change(scope, cardId, (work, record) => {
      record.pendingAttachments = record.pendingAttachments.filter((pending) => pending.id !== attachmentId)
      delete record.files[attachmentId]
      return { ...work, file_attachments: (work.file_attachments ?? []).filter((attachment) => attachment.id !== attachmentId) }
    })
    await this.#dropFile(scope, cardId, attachmentId)
    await this.#refreshSummaries()
    return card
  }

  /** Changes a card's working copy, making one of the server's copy if it has none. */
  #change(scope: string, cardId: string, change: (work: Card, record: OfflineCardRecord) => Card): Promise<Card> {
    const key = cardKey(scope, cardId)
    return this.#withCard(key, async () => {
      const record = await this.#storage.getCard(key)
      if (!record) throw new OfflineUnavailableError()
      const work = change(cloneCard(record.local ?? record.base), record)
      work.updated_at = new Date(this.#now()).toISOString()
      record.local = work
      await this.#storage.putCard(record)
      return work
    })
  }

  // ---- taking edits home -----------------------------------------------------

  /** Takes every card's edits home. One run at a time; asked for during a run, it runs once more after. */
  sync(): Promise<SyncReport> {
    if (this.#syncRun) {
      this.#syncAgain = true
      return this.#syncRun
    }
    this.#syncRun = (async () => {
      this.syncing = true
      const report: SyncReport = { synced: 0, conflicts: 0, failed: 0 }
      try {
        do {
          this.#syncAgain = false
          const once = await this.#syncOnce()
          // What an earlier pass took home, a later pass does not count again.
          report.synced += once.synced
          report.conflicts = once.conflicts
          report.failed = once.failed
        } while (this.#syncAgain && !this.working)
      } finally {
        this.syncing = false
        this.#syncRun = null
        await this.#refreshSummaries().catch(() => {})
      }
      if (report.synced || report.conflicts) this.#options.onReport?.(report)
      return report
    })()
    return this.#syncRun
  }

  async #syncOnce(): Promise<SyncReport> {
    const report: SyncReport = { synced: 0, conflicts: 0, failed: 0 }
    const scope = this.scope
    if (!scope || this.working || !this.#link) return report
    for (const record of await this.#storage.listCards(scope)) {
      if (isClean(record) && !record.syncError) continue
      if (record.conflicts.length > 0 && !allResolved(record)) {
        report.conflicts++
        continue
      }
      try {
        report[await this.#syncCard(scope, record.key)]++
      } catch (error) {
        if (isNetworkError(error)) break // still out of reach: it goes when the server is back
        report.failed++
        await this.#update(record.key, (current) => {
          current.syncError = errorMessage(error)
        })
      }
    }
    return report
  }

  async #syncCard(scope: string, key: string): Promise<'synced' | 'conflicts'> {
    const send = this.#transport()
    const start = await this.#storage.getCard(key)
    if (!start) return 'synced'
    const cardId = start.cardId
    const read = async (): Promise<CardDetail> => (await send('GetCard', [cardId])) as CardDetail

    // Made offline: it is made at home under the same id, then taken home
    // the way an edited card is. The server may have given it fields (its
    // type's), so the edits are put onto what the server made.
    if (start.created) {
      let made: Card
      try {
        made = (await send('CreateCard', [{ id: cardId, title: start.base.title, type: start.base.type || undefined }])) as Card
      } catch (error) {
        // Made already, by a sync whose answer never arrived.
        if (!isConflict(error)) throw error
        made = (await read()).card
      }
      await this.#update(key, (current) => {
        if (current.local) current.local = { ...mergeCard(current.base, current.local, made).card, file_attachments: current.local.file_attachments }
        current.base = made
        current.created = false
      })
    }

    // Settled conflicts become an edit on top of the server's card they were found against.
    if (start.conflicts.length > 0 && allResolved(start) && start.conflictServer && start.local) {
      const against = start.conflictServer
      const settled = applyResolutions(mergeCard(start.base, start.local, against).card, start.local, start.conflicts, start.resolutions)
      await this.#update(key, (current) => {
        current.base = against
        current.local = { ...settled, file_attachments: current.local?.file_attachments }
        current.conflicts = []
        current.resolutions = {}
        current.conflictServer = null
      })
    }

    const record = await this.#storage.getCard(key)
    if (!record) return 'synced'
    const sent = record.local
    let server = (await read()).card
    let conflicts: OfflineConflict[] = []
    if (sent) {
      for (let attempt = 0; ; attempt++) {
        let target = sent
        if ((server.rev ?? 0) !== (record.base.rev ?? 0)) {
          const merged = mergeCard(record.base, sent, server)
          if (merged.conflicts.length > 0) {
            conflicts = merged.conflicts
            break
          }
          target = merged.card
        }
        const edit = cardEditBetween(server, target)
        if (isEmptyEdit(edit)) break
        try {
          server = (await send('UpdateCard', [cardId, { ...edit, expected_rev: server.rev ?? 0 } satisfies CardEdit])) as Card
          break
        } catch (error) {
          if (!isConflict(error)) throw error
          if (attempt >= MAX_ATTEMPTS) throw new Error(t('offline.error.kept_changing'))
          server = (await read()).card
        }
      }
    }

    // Attachments added offline go up in the order they were added. Each
    // is struck off the moment it is up, so a sync that fails later never
    // uploads it twice.
    for (const pending of record.pendingAttachments) {
      const file = await this.#storage.getFile(fileKey(scope, cardId, pending.id))
      if (file) await send('CreateCardAttachment', [cardId, { name: pending.name, data: await readBase64(file.blob) } satisfies AttachmentDraft])
      await this.#update(key, (current) => {
        current.pendingAttachments = current.pendingAttachments.filter((other) => other.id !== pending.id)
        delete current.files[pending.id]
      })
      await this.#dropFile(scope, cardId, pending.id)
    }

    const fresh = await read()
    await this.#update(key, (current) => {
      if (conflicts.length > 0) {
        current.conflicts = conflicts
        current.conflictServer = server
        current.resolutions = {}
      } else {
        // Edits made while this ran are kept, put onto what came of it.
        current.local = current.local && sent && !sameCard(current.local, sent) ? mergeCard(sent, current.local, fresh.card).card : null
        current.base = fresh.card
      }
      // The attachments are the server's, and whatever still waits to go up.
      const waiting = current.pendingAttachments.map((pending) => asAttachment(pending, new Date(this.#now()).toISOString()))
      if (current.local) current.local.file_attachments = [...(fresh.card.file_attachments ?? []), ...waiting]
      current.categoryIds = fresh.category_ids
      current.syncError = null
      current.syncedAt = this.#now()
      current.fetchedAt = this.#now()
    })
    // What it just uploaded has ids of the server's now: fetched back, it
    // still opens offline.
    if (record.pendingAttachments.length > 0) await this.download(cardId).catch(() => {})
    return conflicts.length > 0 ? 'conflicts' : 'synced'
  }

  // ---- conflicts -------------------------------------------------------------

  async conflictsFor(cardId: string): Promise<{ conflicts: OfflineConflict[]; resolutions: Record<string, ConflictChoice> }> {
    const record = this.scope ? await this.#storage.getCard(cardKey(this.scope, cardId)) : undefined
    return { conflicts: record?.conflicts ?? [], resolutions: record?.resolutions ?? {} }
  }

  /** Records a choice for one conflict. Once every conflict of the card has one, the card goes home with them applied. */
  async resolve(cardId: string, conflictId: string, choice: ConflictChoice): Promise<void> {
    const key = cardKey(this.#attached(), cardId)
    let ready = false
    await this.#update(key, (record) => {
      if (!record.conflicts.some((conflict) => conflict.id === conflictId)) return
      record.resolutions[conflictId] = choice
      ready = allResolved(record)
    })
    if (ready && !this.working) await this.sync()
    else await this.#refreshSummaries()
  }

  // ---- plumbing --------------------------------------------------------------

  #attached(): string {
    if (!this.scope) throw new OfflineUnavailableError()
    return this.scope
  }

  #transport(): Call {
    if (!this.#link || this.working) throw new OfflineUnavailableError()
    return this.#link.send
  }

  /** One thing at a time per card: reading a record, changing it and writing it back never interleave. */
  #withCard<T>(key: string, work: () => Promise<T>): Promise<T> {
    const before = this.#locks.get(key) ?? Promise.resolve()
    const run = before.then(work, work)
    const tail = run.catch(() => {})
    this.#locks.set(key, tail)
    void tail.then(() => {
      if (this.#locks.get(key) === tail) this.#locks.delete(key)
    })
    return run
  }

  /** Changes a card's record, if it still has one. */
  #update(key: string, change: (record: OfflineCardRecord) => void): Promise<void> {
    return this.#withCard(key, async () => {
      const record = await this.#storage.getCard(key)
      if (!record) return
      change(record)
      await this.#storage.putCard(record)
    })
  }

  async #refreshSummaries(): Promise<void> {
    const scope = this.scope
    if (!scope) {
      this.cards = []
      return
    }
    const next = (await this.#storage.listCards(scope)).map(summarize).sort((a, b) => a.title.localeCompare(b.title))
    // Readers are not run again for a list that says the same.
    if (this.scope === scope && JSON.stringify(next) !== JSON.stringify(this.cards)) this.cards = next
  }
}
