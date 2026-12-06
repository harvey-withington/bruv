// Offline cards in the app: the one engine (lib/offline), how a vault's
// calls are sent through it, and the screen that lists what this device
// keeps.
//
// It is for a server that can go out of reach: a browser's, or the
// desktop app's when it uses another server. The desktop app's own server
// is in the same program, and takes no part.
import { fetchBlob } from './api/bytes'
import { bind, type Backend, type Call, type RepoBackend } from './api/client'
import { methods, type RepoApi, type RepoEvents } from './api/contract.gen'
import { formatSize } from './files'
import { t } from './i18n'
import { OfflineEngine, type OfflineLink } from './offline/engine.svelte'
import { defaultStorage, type OfflineSkip } from './offline/storage'
import { errorMessage, showToast } from './toast.svelte'

const storage = defaultStorage()

export const offline = new OfflineEngine({
  storage,
  onReport: (report) => {
    if (report.synced) showToast(t('offline.sync.done', { count: report.synced }), 'success')
    if (report.conflicts) showToast(t('offline.sync.conflicts', { count: report.conflicts }), 'error')
  },
})

/** The screen listing the cards kept on this device. */
class OfflineView {
  open = $state(false)
  /** It was opened by working offline: leaving it starts the app afresh, so everything is read from the server again. */
  afterOutage = $state(false)

  show(): void {
    this.open = true
  }

  close(): void {
    this.open = false
    this.afterOutage = false
  }
}

export const offlineView = new OfflineView()

/** What the engine keeps a vault's cards under: the server and the vault. */
export const offlineScope = (backend: Backend, repoId: string): string => `${backend.url}|${repoId}`

type AnyCall = (...params: unknown[]) => Promise<unknown>

/** The vault's backend with every call sent through the engine, and how the engine itself reaches the vault. */
function through(engine: OfflineEngine, repo: RepoBackend): { repo: RepoBackend; link: OfflineLink } {
  const api = repo.api as unknown as Record<string, AnyCall | undefined>
  const send: Call = (method, params) => {
    const call = api[method.charAt(0).toLowerCase() + method.slice(1)]
    return call ? call(...params) : Promise.reject(new Error(`no such call: ${method}`))
  }
  const wrapped: RepoBackend = {
    ...repo,
    api: bind<RepoApi>(methods.repo, (method, params) => engine.handle(method, params, send)),
    subscribe: (listener) => {
      let live = false
      return repo.subscribe({
        onEvent: (topic, payload) => {
          if (topic === 'card.updated') engine.noteServerCard((payload as RepoEvents['card.updated']).card)
          listener.onEvent(topic, payload)
        },
        onReset: () => listener.onReset(),
        onState: (state) => {
          // The server is in reach (again): what waits here goes home.
          if (state === 'live' && !live) {
            if (engine.working) engine.setWorking(false)
            else void engine.afterReconnect()
          }
          live = state === 'live'
          listener.onState?.(state)
        },
      })
    },
  }
  return { repo: wrapped, link: { send, fetchFile: (path) => fetchBlob(repo.resolve(path)) } }
}

/**
 * The backend a vault is opened with. For a server that can go out of
 * reach its calls go through the engine; a device with nowhere to keep
 * cards works as it would without them.
 */
export function withOffline(backend: Backend, repoId: string, engine: OfflineEngine = offline): RepoBackend {
  const repo = backend.repo(repoId)
  if (backend.local) {
    engine.detach()
    return repo
  }
  const made = through(engine, repo)
  void engine.attach(offlineScope(backend, repoId), made.link).catch(() => {})
  return made.repo
}

/** The backend of a vault opened with its server out of reach: the engine answers everything, from what this device keeps. */
export async function workingOffline(backend: Backend, repoId: string, engine: OfflineEngine = offline): Promise<RepoBackend> {
  const made = through(engine, backend.repo(repoId))
  await engine.attach(offlineScope(backend, repoId), made.link)
  engine.setWorking(true)
  offlineView.open = true
  offlineView.afterOutage = true
  return made.repo
}

/** Goes over to this device's copies while the server is out of reach, and shows them. */
export function workOffline(engine: OfflineEngine = offline): void {
  engine.setWorking(true)
  offlineView.open = true
  offlineView.afterOutage = true
}

/** True when this device keeps cards of a vault on a server: with the server out of reach, they can still be worked on. */
export async function keepsCards(backend: Backend, repoId: string | null): Promise<boolean> {
  if (!repoId || backend.local) return false
  try {
    return (await storage.listCards(offlineScope(backend, repoId))).length > 0
  } catch {
    return false
  }
}

/** Keeps a card on this device, or stops keeping it, and says how it went. */
export async function setKept(cardId: string, title: string, keep: boolean): Promise<void> {
  try {
    if (keep) {
      await offline.mark(cardId)
      void requestPersistentStorage()
      const skipped = offline.summary(cardId)?.skipped ?? []
      // A file that isn't there is found out at the worst moment: said so it stays on screen.
      if (skipped.length > 0) showToast(t('offline.kept_without', { title, files: skippedList(skipped) }), 'error')
      else showToast(t('offline.kept', { title }), 'success')
    } else {
      await offline.unmark(cardId)
      showToast(t('offline.dropped', { title }), 'success')
    }
  } catch (error) {
    showToast(t(keep ? 'offline.error.keep' : 'offline.error.drop', { error: errorMessage(error) }), 'error')
  }
}

/** The size above which attachments aren't kept, as said to people: "25 MB". */
export function keptFileLimit(): string {
  return formatSize(offline.maxFileBytes).replace(/\.0 /, ' ')
}

/** The attachments a kept card is without, each with why: "visa.pdf (over 25 MB)". */
export function skippedList(skipped: readonly OfflineSkip[]): string {
  const size = keptFileLimit()
  return skipped.map((file) => t(`offline.skip.${file.reason}`, { name: file.name, size })).join(', ')
}

/** Keeps a batch of cards on this device: a category's, before a trip. */
export async function keepAll(cardIds: readonly string[]): Promise<void> {
  const todo = cardIds.filter((id) => !offline.isMarked(id))
  if (todo.length === 0) {
    showToast(t('offline.all_kept'), 'info')
    return
  }
  let failed = 0
  for (const id of todo) {
    try {
      await offline.mark(id)
    } catch {
      failed++
    }
  }
  void requestPersistentStorage()
  if (todo.length > failed) showToast(t('offline.kept_many', { count: todo.length - failed }), 'success')
  if (failed) showToast(t('offline.error.keep_many', { count: failed }), 'error')
  const without = todo.filter((id) => (offline.summary(id)?.skipped.length ?? 0) > 0).length
  if (without) showToast(t('offline.kept_many_without', { count: without }), 'error')
}

/** Asks the browser not to clear what is kept when it runs short of room. It may say no, and nothing depends on the answer. */
export async function requestPersistentStorage(): Promise<void> {
  try {
    if (!(await navigator.storage.persisted())) await navigator.storage.persist()
  } catch {
    // A browser without the question to ask.
  }
}

/**
 * True on an iPhone or iPad when BRUV is in a browser tab, not opened
 * from the Home Screen. Safari clears a site's storage after about a week
 * without a visit, so cards kept in a tab do not last; Home Screen apps
 * are spared. (Every browser on iOS is Safari underneath.)
 */
export function isIosBrowserTab(): boolean {
  const agent = navigator.userAgent
  const ios = /iPhone|iPad|iPod/i.test(agent) || (/Macintosh/i.test(agent) && navigator.maxTouchPoints > 1)
  if (!ios) return false
  const standalone = (typeof window.matchMedia === 'function' && window.matchMedia('(display-mode: standalone)').matches) || (navigator as Navigator & { standalone?: boolean }).standalone === true
  return !standalone
}
