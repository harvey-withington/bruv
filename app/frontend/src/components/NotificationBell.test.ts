import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Notification } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { notifications } from '../lib/notifications.svelte'
import { viewport } from '../lib/viewport.svelte'
import NotificationBell from './NotificationBell.svelte'

const note = (id: string, read = false): Notification => ({ id, title: `Note ${id}`, body: '', source: 'due_date', created_at: '2027-01-01T00:00:00Z', read })

async function setup(items: Notification[]) {
  notifications.connect(mockBackend({ server: { listNotifications: async () => items } }).server)
  await waitFor(() => expect(notifications.state).toBe('ready'))
  render(NotificationBell, { onopencard: vi.fn() })
}

beforeEach(() => notifications.disconnect())
afterEach(() => (viewport.layout = 'wide'))

describe('NotificationBell', () => {
  it('counts the unread on the bell', async () => {
    await setup([note('a'), note('b'), note('c', true)])
    expect(screen.getByRole('button', { name: 'Notifications, unread: 2' })).toHaveTextContent('2')
  })

  it('has no badge when everything is read, and stops counting at 99', async () => {
    await setup([note('a', true)])
    expect(screen.getByRole('button', { name: 'Notifications' })).toHaveTextContent('')
    notifications.disconnect()
    notifications.connect(mockBackend({ server: { listNotifications: async () => Array.from({ length: 120 }, (_, index) => note(`n${index}`)) } }).server)
    expect(await screen.findByText('99+')).toBeInTheDocument()
  })

  it('opens the notifications beside it, and closes them on Escape', async () => {
    await setup([note('a')])
    await userEvent.click(screen.getByRole('button', { name: 'Notifications, unread: 1' }))
    expect(await screen.findByRole('dialog', { name: 'Notifications' })).toHaveTextContent('Note a')
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
  })

  it('opens them as a whole screen on a phone', async () => {
    viewport.layout = 'phone'
    await setup([note('a')])
    await userEvent.click(screen.getByRole('button', { name: 'Notifications, unread: 1' }))
    const dialog = await screen.findByRole('dialog', { name: 'Notifications' })
    expect(dialog).toHaveAttribute('aria-modal', 'true')
    expect(dialog).toHaveTextContent('Note a')
  })
})
