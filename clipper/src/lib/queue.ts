// Offline queue: clip jobs that couldn't be sent wait in chrome.storage.local
// (media already embedded as base64, so nothing rots) and drain on a
// 1-minute alarm with per-job exponential backoff, or on an explicit Retry.
//
// Rules this module guarantees:
// - NOTHING is dropped silently. A job leaves the queue only by succeeding
//   or by the user discarding it in the popup; every failure stays listed
//   with its error.
// - The background service worker is the ONLY writer and drainer (the
//   popup messages it: see QueueDrainMessage). Within the worker, every
//   storage mutation runs through one in-memory lock, and drains are
//   single-flight, so no two drains ever run one job twice.
// - Storage is per job: the immutable payload under its own key, the small
//   mutable state (attempts, error, lease) under another. Updates touch one
//   job's state, never a whole-queue snapshot, so a clip enqueued during a
//   drain can't be overwritten by it.

import type { ClipJob, ClipperSettings, QueueDrainResult, QueueEntry } from './types'
import { errorText, isNetworkError } from './api'
import { executeJob, jobTitle } from './clip'

const IDS_KEY = 'bruv_queue_ids'
const STATE_PREFIX = 'bruv_qstate:'
const jobKey = (id: string): string => `bruv_qjob:${id}`
const stateKey = (id: string): string => `${STATE_PREFIX}${id}`

const MINUTE = 60_000
const MAX_BACKOFF_MS = 60 * MINUTE
// A drain holds a job's lease while it sends it. It only matters if the
// worker dies mid-job: the lease then lapses on its own and the next drain
// sends the job again.
const LEASE_MS = 5 * MINUTE

// backoffMs: 1, 2, 4 … minutes, capped at an hour. Forever, never expiring.
export function backoffMs(attempts: number): number {
  return Math.min(MAX_BACKOFF_MS, MINUTE * 2 ** Math.max(0, attempts - 1))
}

// --- reads (safe from any extension context) --------------------------------

async function readIds(): Promise<string[]> {
  const got = await chrome.storage.local.get(IDS_KEY)
  return (got[IDS_KEY] as string[] | undefined) ?? []
}

async function readState(id: string): Promise<QueueEntry | undefined> {
  const key = stateKey(id)
  const got = await chrome.storage.local.get(key)
  return got[key] as QueueEntry | undefined
}

// listQueue returns every queued job's state, oldest first, without
// loading any media payloads: the popup can list a queue holding hundreds
// of MB.
export async function listQueue(): Promise<QueueEntry[]> {
  const ids = await readIds()
  const got = await chrome.storage.local.get(ids.map(stateKey))
  return ids.map((id) => got[stateKey(id)] as QueueEntry | undefined).filter((e): e is QueueEntry => !!e)
}

// isQueueStorageKey lets the popup re-render when (and only when) the
// queue changed.
export function isQueueStorageKey(key: string): boolean {
  return key === IDS_KEY || key.startsWith(STATE_PREFIX)
}

// --- mutations (service worker only) ---------------------------------------

let lockChain: Promise<unknown> = Promise.resolve()

function locked<T>(fn: () => Promise<T>): Promise<T> {
  const run = lockChain.then(fn)
  lockChain = run.catch(() => undefined)
  return run
}

// enqueue adds a job whose first try, live, has just failed.
export function enqueue(job: ClipJob, lastError?: string): Promise<void> {
  return locked(async () => {
    const ids = await readIds()
    const entry: QueueEntry = {
      id: job.id,
      createdAt: job.createdAt,
      label: jobTitle(job),
      attempts: 1,
      nextAttemptAt: Date.now() + backoffMs(1),
      lastError,
    }
    await chrome.storage.local.set({
      [jobKey(job.id)]: job,
      [stateKey(job.id)]: entry,
      [IDS_KEY]: ids.includes(job.id) ? ids : [...ids, job.id],
    })
  })
}

async function removeJob(id: string): Promise<void> {
  const ids = await readIds()
  await chrome.storage.local.set({ [IDS_KEY]: ids.filter((x) => x !== id) })
  await chrome.storage.local.remove([jobKey(id), stateKey(id)])
}

// discardJobs removes the given jobs (all of them when `ids` is absent).
// Only ever the user's explicit decision.
export function discardJobs(ids?: string[]): Promise<void> {
  return locked(async () => {
    for (const id of ids ?? (await readIds())) await removeJob(id)
  })
}

// claim takes the lease on a job that is due (or on any job when forced),
// returning its payload and state; null to skip it.
function claim(id: string, force: boolean): Promise<{ job: ClipJob | undefined; entry: QueueEntry } | null> {
  return locked(async () => {
    const entry = await readState(id)
    if (!entry) return null
    const now = Date.now()
    if ((entry.leaseUntil ?? 0) > now) return null
    if (!force && entry.nextAttemptAt > now) return null
    const leased: QueueEntry = { ...entry, leaseUntil: now + LEASE_MS }
    await chrome.storage.local.set({ [stateKey(id)]: leased })
    const got = await chrome.storage.local.get(jobKey(id))
    return { job: got[jobKey(id)] as ClipJob | undefined, entry: leased }
  })
}

function succeed(id: string): Promise<void> {
  return locked(() => removeJob(id))
}

// fail records a failed attempt: a no-op when the job was discarded
// meanwhile, so a finishing drain can't bring it back. An unreachable
// server isn't an error to show (the job is simply waiting), so only
// other failures set lastError.
function fail(id: string, err: unknown): Promise<void> {
  const error = isNetworkError(err) ? undefined : errorText(err)
  return locked(async () => {
    const entry = await readState(id)
    if (!entry) return
    const attempts = entry.attempts + 1
    const next: QueueEntry = { ...entry, attempts, nextAttemptAt: Date.now() + backoffMs(attempts), lastError: error, leaseUntil: undefined }
    await chrome.storage.local.set({ [stateKey(id)]: next })
  })
}

async function drainOnce(s: ClipperSettings, force: boolean): Promise<QueueDrainResult> {
  let done = 0
  for (const id of await readIds()) {
    const claimed = await claim(id, force)
    if (!claimed) continue
    if (!claimed.job) {
      // Payload lost (storage cleared underneath us): keep it listed so
      // the user sees it and can discard it; never drop it quietly.
      await fail(id, new Error(chrome.i18n.getMessage('queue_err_missing_data')))
      continue
    }
    try {
      await executeJob(s, claimed.job)
      await succeed(id)
      done++
    } catch (err) {
      await fail(id, err)
    }
  }
  return { done, remaining: (await readIds()).length }
}

// Drains are single-flight: the alarm joins a drain already running; a
// forced (user) drain arriving mid-drain runs once more right after it, so
// a job the running pass skipped for backoff still gets its forced try.
let running: Promise<QueueDrainResult> | null = null
let forcedNext: Promise<QueueDrainResult> | null = null

export function drainQueue(s: ClipperSettings, force = false): Promise<QueueDrainResult> {
  if (!running) {
    running = drainOnce(s, force).finally(() => {
      running = null
    })
    return running
  }
  if (!force) return running
  forcedNext ??= running
    .catch(() => undefined)
    .then(() => {
      forcedNext = null
      return drainQueue(s, true)
    })
  return forcedNext
}
