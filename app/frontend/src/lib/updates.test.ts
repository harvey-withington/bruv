import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend } from './api/mock'
import { toasts } from './toast.svelte'
import { updates } from './updates.svelte'
import { updateStatus } from './updates.fixtures'

beforeEach(() => {
  updates.disconnect()
  toasts.items = []
})

describe('updates', () => {
  it("reads the server's status, and takes the feed's", async () => {
    updates.connect(mockBackend({ server: { getUpdateStatus: async () => updateStatus({ available: false }) } }).server)
    await vi.waitFor(() => expect(updates.status).not.toBeNull())
    expect(updates.pending).toBe(false)
    updates.received(updateStatus())
    expect([updates.pending, updates.version]).toEqual([true, '2.1.0'])
    updates.received(updateStatus({ available: false, state: 'installing' }))
    expect(updates.pending).toBe(true)
  })

  it('stays quiet when an older server has no status to give', async () => {
    const getUpdateStatus = vi.fn(async () => Promise.reject(new Error('no such method')))
    updates.connect(mockBackend({ server: { getUpdateStatus } }).server)
    await vi.waitFor(() => expect(getUpdateStatus).toHaveBeenCalled())
    expect([updates.status, toasts.items]).toEqual([null, []])
  })

  it('checks now, and says why a check failed', async () => {
    const applyUpdateCheck = vi.fn().mockResolvedValueOnce(updateStatus()).mockRejectedValueOnce(new Error('offline'))
    updates.connect(mockBackend({ server: { getUpdateStatus: async () => updateStatus({ available: false }), applyUpdateCheck } }).server)
    await updates.check()
    expect([updates.pending, updates.checkError]).toEqual([true, ''])
    await updates.check()
    expect([updates.checking, updates.checkError]).toEqual([false, 'offline'])
  })

  it('installs, and says when it could not start', async () => {
    const applyUpdateInstall = vi.fn().mockResolvedValueOnce(updateStatus({ state: 'downloading' })).mockRejectedValueOnce(new Error('the task is gone'))
    updates.connect(mockBackend({ server: { getUpdateStatus: async () => updateStatus(), applyUpdateInstall } }).server)
    await updates.install()
    expect(updates.status?.state).toBe('downloading')
    await updates.install()
    expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't start the update: the task is gone"])
  })
})
