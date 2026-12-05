import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { installChrome, installFetch, type FakeChrome } from '../testing/chrome'
import { job, settings } from '../testing/fixtures'
import { backoffMs, discardJobs, drainQueue, enqueue, isQueueStorageKey, listQueue } from './queue'

const MINUTE = 60_000
const landed = { body: { cardId: 'c1', slideAppended: false, pending: false } }
let fake: FakeChrome

beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(new Date('2026-12-05T09:00:00Z'))
  fake = installChrome()
})
afterEach(() => {
  vi.useRealTimers()
})

describe('the offline queue', () => {
  it('waits longer after each failure, up to an hour', () => {
    expect([1, 2, 3, 7, 30].map(backoffMs)).toEqual([MINUTE, 2 * MINUTE, 4 * MINUTE, 60 * MINUTE, 60 * MINUTE])
  })

  it('lists what is waiting, oldest first, without its media', async () => {
    await enqueue(job({ id: 'a', title: 'First' }))
    await enqueue(job({ id: 'b' }), 'that category is gone')
    expect(await listQueue()).toEqual([
      { id: 'a', createdAt: '2026-12-05T09:00:00.000Z', label: 'First', attempts: 1, nextAttemptAt: Date.now() + MINUTE },
      { id: 'b', createdAt: '2026-12-05T09:00:00.000Z', label: '@ada: Notes on the analytical engine', attempts: 1, nextAttemptAt: Date.now() + MINUTE, lastError: 'that category is gone' },
    ])
    expect(isQueueStorageKey('bruv_queue_ids')).toBe(true)
    expect(isQueueStorageKey('bruv_qstate:a')).toBe(true)
    expect(isQueueStorageKey('bruv_qjob:a')).toBe(false)
  })

  it('leaves a job that isn’t due yet alone, unless the user asks', async () => {
    const calls = installFetch(() => landed)
    await enqueue(job({ id: 'a' }))
    expect(await drainQueue(settings())).toEqual({ done: 0, remaining: 1 })
    expect(calls).toEqual([])
    expect(await drainQueue(settings(), true)).toEqual({ done: 1, remaining: 0 })
    expect(calls).toHaveLength(1)
    expect(fake.stored).toEqual({ bruv_queue_ids: [] })
  })

  it('sends a job once it is due, and forgets it once it lands', async () => {
    installFetch(() => landed)
    await enqueue(job({ id: 'a' }))
    vi.advanceTimersByTime(MINUTE)
    expect(await drainQueue(settings())).toEqual({ done: 1, remaining: 0 })
    expect(await listQueue()).toEqual([])
  })

  it('keeps a job the server refused, with why, and tries later', async () => {
    installFetch(() => ({ status: 400, body: { error: 'a captured file can be at most 64 MB' } }))
    await enqueue(job({ id: 'a' }))
    expect(await drainQueue(settings(), true)).toEqual({ done: 0, remaining: 1 })
    expect(await listQueue()).toMatchObject([{ id: 'a', attempts: 2, lastError: 'a captured file can be at most 64 MB', nextAttemptAt: Date.now() + 2 * MINUTE }])
    expect((await listQueue())[0]?.leaseUntil).toBeUndefined()
  })

  it('shows no error for a job that is only waiting for the server', async () => {
    installFetch(() => new TypeError('Failed to fetch'))
    await enqueue(job({ id: 'a' }), 'an older failure')
    await drainQueue(settings(), true)
    expect((await listQueue())[0]).toMatchObject({ attempts: 2 })
    expect((await listQueue())[0]?.lastError).toBeUndefined()
  })

  it('keeps a job whose media was lost listed, saying so', async () => {
    installFetch(() => landed)
    await enqueue(job({ id: 'a' }))
    delete fake.stored['bruv_qjob:a']
    expect(await drainQueue(settings(), true)).toEqual({ done: 0, remaining: 1 })
    expect((await listQueue())[0]?.lastError).toBe(chrome.i18n.getMessage('queue_err_missing_data'))
  })

  it('discards the jobs named, or all of them', async () => {
    await enqueue(job({ id: 'a' }))
    await enqueue(job({ id: 'b' }))
    await enqueue(job({ id: 'c' }))
    await discardJobs(['b'])
    expect((await listQueue()).map((entry) => entry.id)).toEqual(['a', 'c'])
    await discardJobs()
    expect(fake.stored).toEqual({ bruv_queue_ids: [] })
  })

  it('never sends one job twice when two drains are asked for at once', async () => {
    const calls = installFetch(() => landed)
    await enqueue(job({ id: 'a' }))
    const [first, second] = await Promise.all([drainQueue(settings(), true), drainQueue(settings(), true)])
    expect(calls).toHaveLength(1)
    expect(first).toEqual({ done: 1, remaining: 0 })
    expect(second).toEqual({ done: 0, remaining: 0 })
  })

  it('doesn’t bring back a job discarded while it was being sent', async () => {
    installFetch(() => {
      delete fake.stored['bruv_qstate:a'] // the user discards it mid-flight
      return { status: 400, body: { error: 'no' } }
    })
    await enqueue(job({ id: 'a' }))
    await drainQueue(settings(), true)
    expect(fake.stored['bruv_qstate:a']).toBeUndefined()
  })
})
