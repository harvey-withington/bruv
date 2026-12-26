import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App.svelte'
import { ApiError } from './lib/api/client'
import { connect, TOKEN_KEY } from './lib/api/connection'
import { mockBackend } from './lib/api/mock'
import { appScreens } from './lib/appScreens.svelte'
import { offlineView } from './lib/offline.svelte'
import { keptVault, offlineVault } from './lib/offline.fixtures'
import { LAST_REPO_KEY, session } from './lib/session.svelte'

vi.mock('./lib/api/connection', async (original) => ({ ...(await original<typeof import('./lib/api/connection')>()), connect: vi.fn() }))

const soon = () => new Date(Date.now() + 5 * 60_000).toISOString()
type Stubs = NonNullable<Parameters<typeof mockBackend>[0]>
const backend = (server: Stubs['server'] = {}, rest: Omit<Stubs, 'server'> = {}) =>
  mockBackend({ ...rest, server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: true }), listRepos: async () => [], listPairingRequests: async () => [], ...server } })

beforeEach(() => {
  vi.mocked(connect).mockReset()
  session.close()
})
afterEach(() => history.replaceState(null, '', '/'))

describe('App', () => {
  it('connects, then shows the app', async () => {
    vi.mocked(connect).mockResolvedValue(backend())
    render(App)
    expect(screen.getByText('Connecting to BRUV…')).toBeInTheDocument()
    expect(await screen.findByRole('button', { name: 'About BRUV' })).toBeInTheDocument()
  })

  it('says why it could not connect, and connects when asked to try again', async () => {
    vi.mocked(connect).mockRejectedValueOnce(new ApiError("BRUV isn't answering.", 'unavailable'))
    vi.mocked(connect).mockResolvedValue(backend())
    render(App)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't reach BRUV: BRUV isn't answering.")
    await fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('button', { name: 'About BRUV' })).toBeInTheDocument()
  })

  it('shows the connect screen in a browser with no token, with the code from a pairing link', async () => {
    history.replaceState(null, '', '/#/pair/abcde23456')
    vi.mocked(connect).mockResolvedValue(null)
    render(App)
    expect(await screen.findByRole('heading', { name: 'Connect to BRUV' })).toBeInTheDocument()
    expect(screen.getByLabelText('Pairing code')).toHaveValue('ABCDE23456')
    expect(location.hash).toBe('') // the code does not stay in the address
  })

  it('shows the connect screen, and forgets the token, when the server does not know it', async () => {
    localStorage.setItem(TOKEN_KEY, 'stale')
    vi.mocked(connect).mockImplementation(async (onUnauthorized) =>
      backend({
        getBuildInfo: async () => {
          onUnauthorized?.() // what the client does on a 401
          throw new ApiError("This device isn't paired with BRUV.", 'unauthorized')
        },
      }),
    )
    render(App)
    expect(await screen.findByRole('heading', { name: 'Connect to BRUV' })).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(localStorage.getItem(TOKEN_KEY)).toBeNull()
  })

  it('goes back to the connect screen when this device is unpaired while the app is open', async () => {
    let unpaired: (() => void) | undefined
    vi.mocked(connect).mockImplementation(async (onUnauthorized) => {
      unpaired = onUnauthorized
      return backend()
    })
    render(App)
    await screen.findByRole('button', { name: 'About BRUV' })
    unpaired?.()
    expect(await screen.findByRole('heading', { name: 'Connect to BRUV' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'About BRUV' })).not.toBeInTheDocument()
  })

  it('in the desktop app using another server that is out of reach, offers its own instead', async () => {
    const updateActiveConnection = vi.fn(async () => ({ url: 'http://127.0.0.1:9870', token: 't', local: true, connection_id: '', name: '', local_name: 'DEVIANT' }))
    const remote = backend({ getBuildInfo: () => Promise.reject(new ApiError("BRUV isn't answering.", 'unavailable')) }, { shell: { updateActiveConnection }, local: false, serverName: 'Home' })
    vi.mocked(connect).mockResolvedValueOnce(remote)
    vi.mocked(connect).mockResolvedValue(backend({}, { shell: {} }))
    render(App)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't reach BRUV: BRUV isn't answering.")
    await fireEvent.click(screen.getByRole('button', { name: 'Switch to Local' }))
    expect(updateActiveConnection).toHaveBeenCalledExactlyOnceWith('')
    expect(await screen.findByRole('button', { name: 'About BRUV' })).toBeInTheDocument()
  })

  it('offers no other server when the one out of reach is its own', async () => {
    vi.mocked(connect).mockResolvedValue(backend({ getBuildInfo: () => Promise.reject(new ApiError("BRUV isn't answering.", 'unavailable')) }, { shell: {} }))
    render(App)
    await screen.findByRole('alert')
    expect(screen.queryByRole('button', { name: 'Switch to Local' })).toBeNull()
  })

  it('in the desktop app says so when another server has unpaired it, rather than asking for a code', async () => {
    vi.mocked(connect).mockImplementation(async (onUnauthorized) =>
      backend(
        {
          getBuildInfo: async () => {
            onUnauthorized?.()
            throw new ApiError("This device isn't paired with BRUV.", 'unauthorized')
          },
        },
        { shell: {}, local: false, serverName: 'Home' },
      ),
    )
    render(App)
    expect(await screen.findByRole('alert')).toHaveTextContent('Home no longer knows this device: it was unpaired there.')
    expect(screen.queryByRole('heading', { name: 'Connect to BRUV' })).toBeNull()
    expect(screen.getByRole('button', { name: 'Switch to Local' })).toBeInTheDocument()
  })

  it('asks whether a waiting device may come in, over the app', async () => {
    vi.mocked(connect).mockResolvedValue(backend({ listPairingRequests: async () => [{ id: 'q1', name: 'Tablet', address: '192.168.1.9', expires_at: soon() }] }))
    render(App)
    const prompt = await screen.findByRole('alertdialog', { name: 'Allow this device?' })
    expect(prompt).toHaveTextContent('Tablet')
    await waitFor(() => expect(screen.getByRole('button', { name: 'About BRUV' })).toBeInTheDocument())
  })

  it('with the server out of reach, offers the cards this device keeps of the vault it used last', async () => {
    const { backend: remote } = await keptVault()
    localStorage.setItem(LAST_REPO_KEY, 'r1')
    vi.mocked(connect).mockResolvedValue(remote)
    render(App)
    await screen.findByRole('alert')
    await fireEvent.click(await screen.findByRole('button', { name: 'Work offline' }))
    expect(await screen.findByRole('heading', { name: /Offline cards|Working offline/ })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Post/ })).toBeInTheDocument()
    expect(offlineView.afterOutage).toBe(true)
  })

  it('offers no offline work on a device that keeps no cards', async () => {
    const { backend: remote } = offlineVault()
    localStorage.setItem(LAST_REPO_KEY, 'r1')
    vi.mocked(connect).mockResolvedValue(remote)
    render(App)
    await screen.findByRole('alert')
    expect(screen.queryByRole('button', { name: 'Work offline' })).toBeNull()
  })

  it("follows a settings link once loaded: BRUV Server's tray opens Devices with a pairing code", async () => {
    history.replaceState(null, '', '/#/settings/devices/pair')
    const createPairing = vi.fn(async () => ({ code: 'ABCDE23456', expires_at: soon(), url: '' }))
    vi.mocked(connect).mockResolvedValue(backend({ createPairing, listDevices: async () => [] }))
    render(App)
    await waitFor(() => expect(createPairing).toHaveBeenCalledTimes(1))
    expect(appScreens.settingsTab).toBe('devices')
    expect(location.hash).toBe('') // followed once, not again on a reload
    appScreens.closeAll()
  })
})
