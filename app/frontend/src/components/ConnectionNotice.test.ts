import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { access, LOST_AFTER_MS } from '../lib/access.svelte'
import { mockBackend } from '../lib/api/mock'
import { PROTOCOL } from '../lib/api/pairing'
import { usingServer } from '../lib/session.fixtures'
import { offline, offlineView } from '../lib/offline.svelte'
import { keptVault, offlineVault } from '../lib/offline.fixtures'
import ConnectionNotice from './ConnectionNotice.svelte'

const speaking = (protocol: number) => mockBackend({ server: { listPairingRequests: async () => [] }, version: async () => ({ version: '2.0.0', desktop: false, protocol, capabilities: [] }) })

beforeEach(() => access.detach())
afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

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
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
    await vi.advanceTimersByTimeAsync(LOST_AFTER_MS)
    const overlay = await screen.findByRole('alertdialog', { name: "Can't reach the server" })
    expect(overlay).toHaveTextContent("We'll reconnect automatically — or retry now.")

    await userEvent.setup({ advanceTimers: vi.advanceTimersByTime }).click(screen.getByRole('button', { name: 'Try again' }))
    expect(backend.reconnects).toBe(1)

    backend.serverFeed.state('live')
    await vi.waitFor(() => expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument())
  })

  it('warns of an older server until dismissed, and remembers that for this pair of versions', async () => {
    usingServer('RIPPED')
    access.attach(speaking(PROTOCOL - 1))
    const first = render(ConnectionNotice)
    expect(await screen.findByRole('status')).toHaveTextContent('RIPPED runs an older BRUV than this app.')
    expect(screen.queryByRole('button', { name: 'Reload' })).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Dismiss' }))
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
    first.unmount()

    render(ConnectionNotice)
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('offers to reload a page the server has outgrown', async () => {
    usingServer('RIPPED')
    access.attach(speaking(PROTOCOL + 1))
    render(ConnectionNotice)
    expect(await screen.findByRole('status')).toHaveTextContent('RIPPED has been updated since this page was loaded.')
    expect(screen.getByRole('button', { name: 'Reload' })).toBeInTheDocument()
  })

  it('offers to reload a page the server was updated past while it was away', async () => {
    const builds = ['2.0.0', '2.1.0']
    const backend = mockBackend({ server: { listPairingRequests: async () => [] }, version: async () => ({ version: builds.shift() ?? '2.1.0', desktop: false, protocol: PROTOCOL, capabilities: [] }) })
    access.attach(backend)
    render(ConnectionNotice)
    await vi.waitFor(() => expect(access.serverBuild).toBe('2.0.0|'))
    backend.serverFeed.state('retrying')
    backend.serverFeed.state('live')
    expect(await screen.findByRole('status')).toHaveTextContent('BRUV has been updated since this page was loaded. Reload to use the new version.')
    expect(screen.getByRole('button', { name: 'Reload' })).toBeInTheDocument()
  })

  it('offers to work offline while the line is down, on a device that keeps cards', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const { server } = await keptVault()
    const backend = speaking(PROTOCOL)
    access.attach(backend)
    render(ConnectionNotice)
    server.down = true
    backend.serverFeed.state('retrying')
    await vi.advanceTimersByTimeAsync(LOST_AFTER_MS)
    await userEvent.setup({ advanceTimers: vi.advanceTimersByTime }).click(await screen.findByRole('button', { name: /^Work offline \(\d+ cards\)$/ }))
    expect(offline.working).toBe(true)
    expect(offlineView.open).toBe(true)
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
  })

  it('keeps Work offline visible but off on a device that keeps none, and says how to keep one', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    offlineVault()
    const backend = speaking(PROTOCOL)
    access.attach(backend)
    render(ConnectionNotice)
    backend.serverFeed.state('retrying')
    await vi.advanceTimersByTimeAsync(LOST_AFTER_MS)
    await screen.findByRole('alertdialog')
    expect(screen.getByRole('button', { name: 'Work offline (0 cards)' })).toHaveProperty('disabled', true)
    expect(screen.getByText(/No cards are kept offline on this device yet/)).toBeInTheDocument()
  })
})
