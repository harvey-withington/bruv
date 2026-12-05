import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { access, LOST_AFTER_MS } from './access.svelte'
import type { Device, Pairing, PairingRequest } from './api/contract.gen'
import { mockBackend, type Stubs } from './api/mock'
import { PROTOCOL } from './api/pairing'
import { toasts } from './toast.svelte'

const NOW = '2027-01-01T00:00:00Z'
const phone: Device = { id: 'd1', name: 'Phone', created_at: NOW, last_seen_at: NOW, current: true }
const laptop: Device = { id: 'd2', name: 'Laptop', created_at: NOW, last_seen_at: NOW }
const waiting: PairingRequest = { id: 'q1', name: 'Tablet', address: '192.168.1.9', expires_at: '2027-01-01T00:05:00Z' }
const pairing: Pairing = { code: 'ABCDE23456', url: 'https://bruv.example/#/pair/ABCDE23456', qr: 'data:image/png;base64,AAAA', expires_at: '2027-01-01T00:05:00Z' }

function backend(server: Stubs['server'] = {}, rest: Omit<Stubs, 'server'> = {}) {
  return mockBackend({ server: { listPairingRequests: async () => [], listDevices: async () => [phone, laptop], ...server }, ...rest })
}

const settle = () => new Promise((resolve) => setTimeout(resolve, 0))

beforeEach(() => {
  access.detach()
  toasts.items = []
})
afterEach(() => vi.useRealTimers())

describe('access', () => {
  it('learns who is waiting when it attaches, and again on pairing.changed', async () => {
    let list: PairingRequest[] = [waiting]
    const mock = backend({ listPairingRequests: async () => list })
    access.attach(mock)
    await vi.waitFor(() => expect(access.requests).toEqual([waiting]))

    list = []
    mock.serverFeed.emit('pairing.changed', {})
    await vi.waitFor(() => expect(access.requests).toEqual([]))
  })

  it('hands on what the feed says that is not about devices, and says when some of it was missed', async () => {
    const listDevices = vi.fn(async () => [phone])
    const mock = backend({ listDevices })
    const machine = { onEvent: vi.fn(), onMissed: vi.fn() }
    access.attach(mock, machine)
    await access.loadDevices()
    mock.serverFeed.emit('notifications.changed', { unread: 3 })
    mock.serverFeed.emit('settings.changed', { kind: 'profile' })
    mock.serverFeed.emit('pairing.changed', {})
    expect(machine.onEvent.mock.calls).toEqual([[{ topic: 'notifications.changed', payload: { unread: 3 } }], [{ topic: 'settings.changed', payload: { kind: 'profile' } }]])
    await settle()
    expect(listDevices).toHaveBeenCalledTimes(1)

    mock.serverFeed.reset()
    expect(machine.onMissed).toHaveBeenCalledTimes(1)
  })

  it('reloads the devices on devices.changed only once they have been asked for', async () => {
    const listDevices = vi.fn(async () => [phone])
    const mock = backend({ listDevices })
    access.attach(mock)
    mock.serverFeed.emit('devices.changed', {})
    await settle()
    expect(listDevices).not.toHaveBeenCalled()
    expect(access.devicesState).toBe('idle')

    await access.loadDevices()
    expect(access.devices).toEqual([phone])
    mock.serverFeed.emit('devices.changed', {})
    await vi.waitFor(() => expect(listDevices).toHaveBeenCalledTimes(2))
    mock.serverFeed.reset()
    await vi.waitFor(() => expect(listDevices).toHaveBeenCalledTimes(3))
  })

  it('says why the devices could not be loaded', async () => {
    access.attach(backend({ listDevices: async () => Promise.reject(new Error('disk full')) }))
    await access.loadDevices()
    expect(access.devicesState).toBe('failed')
    expect(access.devicesError).toBe('disk full')
  })

  it('renames and unpairs, keeping the list in step', async () => {
    const updateDevice = vi.fn(async (_id: string, edit: { name?: string | null }) => ({ ...laptop, name: edit.name ?? '' }))
    const deleteDevice = vi.fn(async () => {})
    access.attach(backend({ updateDevice, deleteDevice }))
    await access.loadDevices()

    await access.rename('d2', 'Work laptop')
    expect(updateDevice).toHaveBeenCalledWith('d2', { name: 'Work laptop' })
    expect(access.devices.map((device) => device.name)).toEqual(['Phone', 'Work laptop'])

    await expect(access.revoke('d2')).resolves.toBe(true)
    expect(access.devices).toEqual([phone])
  })

  it('shows a failed change as a toast and reports it', async () => {
    access.attach(backend({ deleteDevice: async () => Promise.reject(new Error('no such device')) }))
    await access.loadDevices()
    await expect(access.revoke('d2')).resolves.toBe(false)
    expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't unpair that device: no such device"])
    expect(access.devices).toHaveLength(2)
  })

  it("opens a code with the server's address, and closes it", async () => {
    const createPairing = vi.fn(async () => pairing)
    const deletePairing = vi.fn(async () => {})
    access.attach(backend({ createPairing, deletePairing }, { url: 'https://bruv.example' }))
    await access.startPairing()
    expect(createPairing).toHaveBeenCalledWith({ address: 'https://bruv.example' })
    expect(access.pairing).toEqual(pairing)

    await access.endPairing()
    expect(deletePairing).toHaveBeenCalledTimes(1)
    expect(access.pairing).toBeNull()

    await access.startPairing()
    await access.endPairing(true) // out of time: the server has dropped it already
    expect(deletePairing).toHaveBeenCalledTimes(1)
    expect(access.pairing).toBeNull()
  })

  it('offers no address when the server is only reachable on this machine', async () => {
    const createPairing = vi.fn(async () => ({ code: 'ABCDE23456', expires_at: NOW }))
    access.attach(backend({ createPairing }, { url: 'http://127.0.0.1:9870' }))
    expect(access.address).toBe('')
    await access.startPairing()
    expect(createPairing).toHaveBeenCalledWith({ address: '' })
  })

  it('drops the code on show once a device has used it', async () => {
    let list: PairingRequest[] = []
    const mock = backend({ createPairing: async () => pairing, listPairingRequests: async () => list })
    access.attach(mock)
    await access.startPairing()
    list = [waiting]
    mock.serverFeed.emit('pairing.changed', {})
    await vi.waitFor(() => expect(access.requests).toEqual([waiting]))
    expect(access.pairing).toBeNull()
  })

  it('allows and denies a waiting device', async () => {
    const applyPairingRequest = vi.fn(async () => ({ ...laptop, id: 'd3', name: 'Tablet' }))
    const deletePairingRequest = vi.fn(async () => {})
    access.attach(backend({ listPairingRequests: async () => [waiting, { ...waiting, id: 'q2', name: 'Stranger' }], applyPairingRequest, deletePairingRequest }))
    await vi.waitFor(() => expect(access.requests).toHaveLength(2))

    await access.allow('q1')
    expect(applyPairingRequest).toHaveBeenCalledWith('q1')
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Tablet is paired'])
    await access.deny('q2')
    expect(deletePairingRequest).toHaveBeenCalledWith('q2')
    expect(access.requests).toEqual([])
  })

  it('says the line is lost only after it has been down a while, and not once it is back', () => {
    vi.useFakeTimers()
    const mock = backend()
    access.attach(mock)
    expect(access.feed).toBe('live')

    mock.serverFeed.state('retrying')
    vi.advanceTimersByTime(LOST_AFTER_MS - 1)
    expect(access.lost).toBe(false)
    vi.advanceTimersByTime(1)
    expect(access.lost).toBe(true)

    mock.serverFeed.state('live')
    expect(access.lost).toBe(false)

    mock.serverFeed.state('retrying')
    mock.serverFeed.state('live') // a blip
    vi.advanceTimersByTime(LOST_AFTER_MS)
    expect(access.lost).toBe(false)
  })

  it('asks the backend to reconnect now', () => {
    const mock = backend()
    access.attach(mock)
    access.retry()
    expect(mock.reconnects).toBe(1)
  })

  it('notices a server on another protocol, either way', async () => {
    const version = (protocol: number) => async () => ({ version: '2.0.0', desktop: false, protocol, capabilities: [] })
    access.attach(backend({}, { version: version(PROTOCOL) }))
    await vi.waitFor(() => expect(access.serverProtocol).toBe(PROTOCOL))
    expect(access.skew).toBeNull()

    access.attach(backend({}, { version: version(PROTOCOL - 1) }))
    await vi.waitFor(() => expect(access.skew).toBe('older'))
    access.attach(backend({}, { version: version(PROTOCOL + 1) }))
    await vi.waitFor(() => expect(access.skew).toBe('newer'))
  })

  it('notices the server came back on another build than the page was loaded from, in a browser only', async () => {
    // The page's build is the first one heard (the mock backend's own, 'test').
    const builds = ['test', 'test', '2.1.0']
    const version = vi.fn(async () => ({ version: builds.shift() ?? '2.1.0', desktop: false, protocol: PROTOCOL, capabilities: [] }))
    const mock = backend({}, { version })
    access.attach(mock)
    await vi.waitFor(() => expect(access.serverBuild).toBe('test|'))
    mock.serverFeed.state('retrying')
    mock.serverFeed.state('live') // the same build: nothing to reload
    await vi.waitFor(() => expect(version).toHaveBeenCalledTimes(2))
    expect(access.upgraded).toBe(false)
    mock.serverFeed.state('retrying')
    mock.serverFeed.state('live')
    await vi.waitFor(() => expect(access.upgraded).toBe(true))

    // The desktop app's page is updated with the app.
    access.attach(backend({}, { version, shell: {} }))
    await vi.waitFor(() => expect(access.serverBuild).toBe('2.1.0|'))
    expect(access.upgraded).toBe(false)
  })

  it('forgets everything when detached', async () => {
    const mock = backend({ listPairingRequests: async () => [waiting] })
    access.attach(mock)
    await access.loadDevices()
    access.detach()
    expect(mock.serverFeed.listeners).toBe(0)
    expect([access.requests, access.devices, access.devicesState, access.pairing, access.serverProtocol]).toEqual([[], [], 'idle', null, null])
  })
})
