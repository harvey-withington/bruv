// Where offline cards are kept on the device: IndexedDB in a browser and
// in the desktop app's window, memory in tests. Everything is keyed by a
// scope (the server and the vault), so two vaults or two servers never
// share a copy.
import type { Card } from '../api/contract.gen'
import type { ConflictChoice, OfflineConflict } from './merge'

/** An attachment whose bytes are kept on the device. */
export interface OfflineFileInfo {
  id: string
  name: string
  mime: string
  size: number
}

/** An attachment's bytes, kept apart from the card's record so records stay small. */
/** Why an attachment of a kept card is not on the device: bigger than the engine keeps, or it couldn't be downloaded. */
export type OfflineSkipReason = 'too_big' | 'failed'

/** An attachment of a kept card that is not on the device. */
export interface OfflineSkip {
  id: string
  name: string
  reason: OfflineSkipReason
}

export interface OfflineFile extends OfflineFileInfo {
  /** `${scope}|${cardId}|${attachmentId}` */
  key: string
  scope: string
  cardId: string
  blob: Blob
}

export interface OfflineCardRecord {
  /** `${scope}|${cardId}` */
  key: string
  scope: string
  cardId: string
  /** The server's card as last downloaded or taken home. */
  base: Card
  /** The copy edited on this device and not yet taken home; null when there are no such edits. */
  local: Card | null
  /** The categories it is filed in, as last seen. */
  categoryIds: string[]
  /** What a merge could not settle, and the server's card it was found against. While any is unsettled the card stays here. */
  conflicts: OfflineConflict[]
  conflictServer: Card | null
  /** The choices made so far, by conflict id. */
  resolutions: Record<string, ConflictChoice>
  markedAt: number
  fetchedAt: number
  syncedAt: number | null
  /** Why the last try at taking it home failed; null once one succeeds. */
  syncError: string | null
  /** The attachments whose bytes are kept, by attachment id. */
  files: Record<string, OfflineFileInfo>
  /** The card's attachments that are not kept, and why: absent on records kept before this was. */
  skipped?: OfflineSkip[]
  /** Made on this device while offline: the server has no such card until it is taken home, under the same id. */
  created: boolean
  /** Attachments added on this device while offline, in the order added, under ids of the device's own. */
  pendingAttachments: OfflineFileInfo[]
}

/** What the server answered a read with, kept to answer it again offline. */
export interface OfflineResponse {
  /** `${scope}|${method}|${params as JSON}` */
  key: string
  scope: string
  /** The card it is about; absent for a read about the whole vault. */
  cardId?: string
  value: unknown
  at: number
}

export interface OfflineStorage {
  getCard(key: string): Promise<OfflineCardRecord | undefined>
  putCard(record: OfflineCardRecord): Promise<void>
  deleteCard(key: string): Promise<void>
  listCards(scope: string): Promise<OfflineCardRecord[]>
  getResponse(key: string): Promise<OfflineResponse | undefined>
  putResponse(response: OfflineResponse): Promise<void>
  /** Drops what was kept about a card, or about the whole vault when `cardId` is undefined. */
  deleteResponses(scope: string, cardId: string | undefined): Promise<void>
  getFile(key: string): Promise<OfflineFile | undefined>
  putFile(file: OfflineFile): Promise<void>
  deleteFile(key: string): Promise<void>
}

export const cardKey = (scope: string, cardId: string): string => `${scope}|${cardId}`
export const responseKey = (scope: string, method: string, params: unknown[]): string => `${scope}|${method}|${JSON.stringify(params)}`
export const fileKey = (scope: string, cardId: string, attachmentId: string): string => `${scope}|${cardId}|${attachmentId}`

// A copy through JSON keeps what is stored apart from the objects the page
// goes on changing (and a Svelte proxy cannot be stored as it is).
function snapshot<T>(value: T): T {
  return JSON.parse(JSON.stringify(value)) as T
}

export class MemoryStorage implements OfflineStorage {
  readonly #cards = new Map<string, OfflineCardRecord>()
  readonly #responses = new Map<string, OfflineResponse>()
  readonly #files = new Map<string, OfflineFile>()

  async getCard(key: string): Promise<OfflineCardRecord | undefined> {
    const record = this.#cards.get(key)
    return record && snapshot(record)
  }
  async putCard(record: OfflineCardRecord): Promise<void> {
    this.#cards.set(record.key, snapshot(record))
  }
  async deleteCard(key: string): Promise<void> {
    this.#cards.delete(key)
  }
  async listCards(scope: string): Promise<OfflineCardRecord[]> {
    return [...this.#cards.values()].filter((record) => record.scope === scope).map(snapshot)
  }
  async getResponse(key: string): Promise<OfflineResponse | undefined> {
    const response = this.#responses.get(key)
    return response && snapshot(response)
  }
  async putResponse(response: OfflineResponse): Promise<void> {
    this.#responses.set(response.key, snapshot(response))
  }
  async deleteResponses(scope: string, cardId: string | undefined): Promise<void> {
    for (const [key, response] of this.#responses) if (response.scope === scope && response.cardId === cardId) this.#responses.delete(key)
  }
  // A Blob never changes: it is kept as it is.
  async getFile(key: string): Promise<OfflineFile | undefined> {
    return this.#files.get(key)
  }
  async putFile(file: OfflineFile): Promise<void> {
    this.#files.set(file.key, file)
  }
  async deleteFile(key: string): Promise<void> {
    this.#files.delete(key)
  }
}

// Not the name BRUV 1.0's phone app used: the two keep different records,
// and can be served from the same address.
const DB_NAME = 'bruv2-offline'
const DB_VERSION = 1
const STORES = ['cards', 'responses', 'files'] as const
type Store = (typeof STORES)[number]

export class IdbStorage implements OfflineStorage {
  #db: Promise<IDBDatabase> | null = null

  #open(): Promise<IDBDatabase> {
    if (this.#db) return this.#db
    const opening = new Promise<IDBDatabase>((resolve, reject) => {
      const request = indexedDB.open(DB_NAME, DB_VERSION)
      request.onupgradeneeded = () => {
        for (const name of STORES) {
          if (!request.result.objectStoreNames.contains(name)) request.result.createObjectStore(name, { keyPath: 'key' }).createIndex('scope', 'scope')
        }
      }
      request.onsuccess = () => resolve(request.result)
      request.onerror = () => reject(request.error ?? new Error('offline storage could not be opened'))
      request.onblocked = () => reject(new Error('offline storage is held by another open copy of BRUV'))
    })
    this.#db = opening
    // One failure to open must not fail every later call.
    opening.catch(() => {
      if (this.#db === opening) this.#db = null
    })
    return opening
  }

  async #run<T>(store: Store, mode: IDBTransactionMode, work: (store: IDBObjectStore) => IDBRequest<T> | void): Promise<T> {
    const db = await this.#open()
    return new Promise<T>((resolve, reject) => {
      const transaction = db.transaction(store, mode)
      const request = work(transaction.objectStore(store))
      transaction.oncomplete = () => resolve(request ? request.result : (undefined as T))
      transaction.onerror = () => reject(transaction.error ?? new Error('offline storage failed'))
      transaction.onabort = () => reject(transaction.error ?? new Error('offline storage gave up on a write'))
    })
  }

  getCard(key: string): Promise<OfflineCardRecord | undefined> {
    return this.#run<OfflineCardRecord | undefined>('cards', 'readonly', (store) => store.get(key) as IDBRequest<OfflineCardRecord | undefined>)
  }
  putCard(record: OfflineCardRecord): Promise<void> {
    return this.#run<void>('cards', 'readwrite', (store) => void store.put(snapshot(record)))
  }
  deleteCard(key: string): Promise<void> {
    return this.#run<void>('cards', 'readwrite', (store) => void store.delete(key))
  }
  listCards(scope: string): Promise<OfflineCardRecord[]> {
    return this.#run<OfflineCardRecord[]>('cards', 'readonly', (store) => store.index('scope').getAll(scope) as IDBRequest<OfflineCardRecord[]>)
  }
  getResponse(key: string): Promise<OfflineResponse | undefined> {
    return this.#run<OfflineResponse | undefined>('responses', 'readonly', (store) => store.get(key) as IDBRequest<OfflineResponse | undefined>)
  }
  putResponse(response: OfflineResponse): Promise<void> {
    return this.#run<void>('responses', 'readwrite', (store) => void store.put(snapshot(response)))
  }
  deleteResponses(scope: string, cardId: string | undefined): Promise<void> {
    return this.#run<void>('responses', 'readwrite', (store) => {
      const request = store.index('scope').openCursor(scope)
      request.onsuccess = () => {
        const cursor = request.result
        if (!cursor) return
        if ((cursor.value as OfflineResponse).cardId === cardId) cursor.delete()
        cursor.continue()
      }
    })
  }
  // IndexedDB keeps a Blob as it is.
  getFile(key: string): Promise<OfflineFile | undefined> {
    return this.#run<OfflineFile | undefined>('files', 'readonly', (store) => store.get(key) as IDBRequest<OfflineFile | undefined>)
  }
  putFile(file: OfflineFile): Promise<void> {
    return this.#run<void>('files', 'readwrite', (store) => void store.put(file))
  }
  deleteFile(key: string): Promise<void> {
    return this.#run<void>('files', 'readwrite', (store) => void store.delete(key))
  }
}

/** IndexedDB where there is one; otherwise memory, which lasts as long as the page. */
export function defaultStorage(): OfflineStorage {
  return typeof indexedDB === 'undefined' ? new MemoryStorage() : new IdbStorage()
}
