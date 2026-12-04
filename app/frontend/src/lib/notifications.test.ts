import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Notification, ServerApi } from './api/contract.gen'
import { mockBackend } from './api/mock'
import { notifications } from './notifications.svelte'
import { toasts } from './toast.svelte'

const note = (id: string, patch: Partial<Notification> = {}): Notification => ({ id, title: `Note ${id}`, body: '', source: 'due_date', created_at: '2027-01-01T00:00:00Z', read: false, ...patch })

async function connect(server: Partial<ServerApi> = {}, list = [note('a'), note('b', { read: true })]) {
  const listNotifications = vi.fn(async () => list)
  notifications.connect(mockBackend({ server: { listNotifications, ...server } }).server)
  await vi.waitFor(() => expect(notifications.state).toBe('ready'))
  return { listNotifications }
}

beforeEach(() => {
  notifications.disconnect()
  toasts.items = []
})

describe('notifications', () => {
  it('reads the history and counts the unread', async () => {
    await connect()
    expect(notifications.items.map((item) => item.id)).toEqual(['a', 'b'])
    expect(notifications.unread).toBe(1)
  })

  it('says when the history could not be read, without a toast', async () => {
    notifications.connect(mockBackend({ server: { listNotifications: async () => Promise.reject(new Error('offline')) } }).server)
    await vi.waitFor(() => expect(notifications.state).toBe('error'))
    expect(notifications.error).toBe('offline')
    expect(toasts.items).toEqual([])
  })

  it('marks one read or unread, and all read', async () => {
    const updateNotification = vi.fn(async () => undefined)
    const updateNotifications = vi.fn(async () => undefined)
    await connect({ updateNotification, updateNotifications })
    await notifications.setRead('b', false)
    expect(updateNotification).toHaveBeenCalledWith('b', { read: false })
    expect(notifications.unread).toBe(2)
    await notifications.markAllRead()
    expect(updateNotifications).toHaveBeenCalledWith({ read: true })
    expect(notifications.unread).toBe(0)
  })

  it('deletes one, and clears them all', async () => {
    const deleteNotification = vi.fn(async () => undefined)
    const deleteNotifications = vi.fn(async () => undefined)
    await connect({ deleteNotification, deleteNotifications })
    await notifications.remove('a')
    expect(deleteNotification).toHaveBeenCalledWith('a')
    expect(notifications.items.map((item) => item.id)).toEqual(['b'])
    await notifications.clear()
    expect(deleteNotifications).toHaveBeenCalled()
    expect(notifications.items).toEqual([])
  })

  it('says when a change failed and reads the history again', async () => {
    const { listNotifications } = await connect({ deleteNotification: async () => Promise.reject(new Error('disk full')) })
    await notifications.remove('a')
    expect(toasts.items.at(-1)).toMatchObject({ kind: 'error', message: "Couldn't delete the notification: disk full" })
    await vi.waitFor(() => expect(notifications.items).toHaveLength(2))
    expect(listNotifications).toHaveBeenCalledTimes(2)
  })

  it('puts a new notification on top and announces it, once', async () => {
    await connect()
    const fresh = note('c', { title: 'Due in 1 hour: Buy eggs' })
    notifications.created({ notification: fresh, unread: 2 })
    notifications.created({ notification: fresh, unread: 2 })
    expect(notifications.items.map((item) => item.id)).toEqual(['c', 'a', 'b'])
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Due in 1 hour: Buy eggs'])
  })

  it('reads the history again when something else changed it', async () => {
    const { listNotifications } = await connect()
    notifications.changed()
    await vi.waitFor(() => expect(listNotifications).toHaveBeenCalledTimes(2))
  })
})
