import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Notification, ServerApi } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { confirmState } from '../lib/confirm.svelte'
import { notifications } from '../lib/notifications.svelte'
import { session } from '../lib/session.svelte'
import { toasts } from '../lib/toast.svelte'
import NotificationPanel from './NotificationPanel.svelte'

const note = (id: string, patch: Partial<Notification> = {}): Notification => ({ id, title: `Note ${id}`, body: '', source: 'due_date', created_at: new Date(Date.now() - 2 * 3_600_000).toISOString(), read: false, ...patch })
const list = [
  note('a', { title: 'Due in 1 hour', body: 'Buy eggs is due at 5 pm', repo_id: 'r1', card_id: 'c1', card_title: 'Buy eggs' }),
  note('b', { title: 'Alarm', read: true }),
  note('c', { title: 'Overdue', repo_id: 'r2', card_id: 'c9', card_title: 'Tax return' }),
]

async function setup(server: Partial<ServerApi> = {}, items = list) {
  const updateNotification = vi.fn(async () => undefined)
  await session.start(
    mockBackend({
      server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [{ id: 'r1', name: 'Home', path: '/home' }, { id: 'r2', name: 'Work', path: '/work' }], listNotifications: async () => items, updateNotification, ...server },
      repo: { getTree: async () => ({ brands: [] }) },
    }),
  )
  await waitFor(() => expect(notifications.state).not.toBe('loading'))
  const onopencard = vi.fn()
  const onclose = vi.fn()
  render(NotificationPanel, { onopencard, onclose, titled: true })
  return { onopencard, onclose, updateNotification }
}

beforeEach(() => {
  session.close()
  confirmState.answer(false)
  toasts.items = []
})

describe('NotificationPanel', () => {
  it('lists the notifications newest first, with what each is about', async () => {
    await setup()
    const rows = screen.getAllByRole('listitem')
    expect(rows.map((row) => within(row).getAllByRole('button')[0]!.textContent)).toEqual([expect.stringContaining('Due in 1 hour'), expect.stringContaining('Alarm'), expect.stringContaining('Overdue')])
    expect(rows[0]).toHaveTextContent('Buy eggs is due at 5 pm')
    expect(rows[0]).toHaveTextContent('2h ago')
    expect(within(rows[0]!).getByRole('img', { name: 'Unread' })).toBeInTheDocument()
    expect(within(rows[1]!).queryByRole('img', { name: 'Unread' })).toBeNull()
    expect(rows[2]).toHaveTextContent('In another vault: Work')
    expect(screen.getByText('Unread: 2')).toBeInTheDocument()
  })

  it('opens the card of a notification in the open vault, marking it read', async () => {
    const { onopencard, onclose, updateNotification } = await setup()
    await userEvent.click(screen.getByRole('button', { name: /Due in 1 hour/ }))
    expect(updateNotification).toHaveBeenCalledWith('a', { read: true })
    expect(onopencard).toHaveBeenCalledWith('c1')
    expect(onclose).toHaveBeenCalled()
  })

  it('only marks read a notification with no card here', async () => {
    const { onopencard, onclose, updateNotification } = await setup()
    await userEvent.click(screen.getByRole('button', { name: /Overdue/ }))
    expect(updateNotification).toHaveBeenCalledWith('c', { read: true })
    expect(onopencard).not.toHaveBeenCalled()
    expect(onclose).not.toHaveBeenCalled()
  })

  it('marks one unread again, marks all read, and deletes one without asking', async () => {
    const updateNotifications = vi.fn(async () => undefined)
    const deleteNotification = vi.fn(async () => undefined)
    const { updateNotification } = await setup({ updateNotifications, deleteNotification })
    await userEvent.click(screen.getByRole('button', { name: 'Mark unread' }))
    expect(updateNotification).toHaveBeenCalledWith('b', { read: false })
    await userEvent.click(screen.getByRole('button', { name: /Mark all read/ }))
    expect(updateNotifications).toHaveBeenCalledWith({ read: true })
    expect(screen.getByText('Unread: 0')).toBeInTheDocument()
    await userEvent.click(screen.getAllByRole('button', { name: 'Delete this notification' })[0]!)
    expect(deleteNotification).toHaveBeenCalledWith('a')
    expect(screen.queryByText('Due in 1 hour')).toBeNull()
  })

  it('clears them all only after asking', async () => {
    const deleteNotifications = vi.fn(async () => undefined)
    await setup({ deleteNotifications })
    await userEvent.click(screen.getByRole('button', { name: /Clear/ }))
    expect(confirmState.pending?.title).toBe('Clear every notification?')
    expect(deleteNotifications).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(deleteNotifications).toHaveBeenCalled())
    expect(await screen.findByText(/No notifications yet/)).toBeInTheDocument()
  })

  it('keeps its actions visible but off when there is nothing to act on', async () => {
    await setup({}, [])
    expect(screen.getByRole('button', { name: /Mark all read/ })).toHaveProperty('disabled', true)
    expect(screen.getByRole('button', { name: /Clear/ })).toHaveProperty('disabled', true)
  })

  it('shows a failed load as a failure', async () => {
    await setup({ listNotifications: async () => Promise.reject(new Error('offline')) })
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't load the notifications: offline")
  })
})
