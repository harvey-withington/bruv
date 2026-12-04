import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { access, LOST_AFTER_MS } from '../lib/access.svelte'
import { mockBackend } from '../lib/api/mock'
import { PROTOCOL } from '../lib/api/pairing'
import ConnectionNotice from './ConnectionNotice.svelte'

const speaking = (protocol: number) => mockBackend({ server: { listPairingRequests: async () => [] }, version: async () => ({ version: '2.0.0', desktop: false, protocol, capabilities: [] }) })

beforeEach(() => access.detach())
afterEach(() => vi.useRealTimers())

describe('ConnectionNotice', () => {
  it('says nothing while the line is up and the versions agree', async () => {
    access.attach(speaking(PROTOCOL))
    render(ConnectionNotice)
    await vi.waitFor(() => expect(access.serverProtocol).toBe(PROTOCOL))
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('says the connection is lost once it has been down a while, and reconnects when asked', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const backend = speaking(PROTOCOL)
    access.attach(backend)
    render(ConnectionNotice)
    backend.serverFeed.state('retrying')
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
    await vi.advanceTimersByTimeAsync(LOST_AFTER_MS)
    expect(await screen.findByRole('status')).toHaveTextContent('Connection lost. Reconnecting…')

    await userEvent.setup({ advanceTimers: vi.advanceTimersByTime }).click(screen.getByRole('button', { name: 'Try again' }))
    expect(backend.reconnects).toBe(1)

    backend.serverFeed.state('live')
    await vi.waitFor(() => expect(screen.queryByRole('status')).not.toBeInTheDocument())
  })

  it('warns of an older server until dismissed, and remembers that for this pair of versions', async () => {
    access.attach(speaking(PROTOCOL - 1))
    const first = render(ConnectionNotice)
    expect(await screen.findByRole('status')).toHaveTextContent('This server runs an older BRUV than this app.')
    expect(screen.queryByRole('button', { name: 'Reload' })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Dismiss' }))
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
    first.unmount()

    render(ConnectionNotice)
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('offers to reload a page the server has outgrown', async () => {
    access.attach(speaking(PROTOCOL + 1))
    render(ConnectionNotice)
    expect(await screen.findByRole('status')).toHaveTextContent('The server has been updated since this page was loaded.')
    expect(screen.getByRole('button', { name: 'Reload' })).toBeInTheDocument()
  })
})
