import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App.svelte'
import { ApiError } from './lib/api/client'
import { connect, TOKEN_KEY } from './lib/api/connection'
import { mockBackend } from './lib/api/mock'
import { session } from './lib/session.svelte'

vi.mock('./lib/api/connection', async (original) => ({ ...(await original<typeof import('./lib/api/connection')>()), connect: vi.fn() }))

const soon = () => new Date(Date.now() + 5 * 60_000).toISOString()
const backend = (server: NonNullable<Parameters<typeof mockBackend>[0]>['server'] = {}) =>
  mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: true }), listRepos: async () => [], listPairingRequests: async () => [], ...server } })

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
    expect(await screen.findByText('Version 2.0.0')).toBeInTheDocument()
  })

  it('says why it could not connect, and connects when asked to try again', async () => {
    vi.mocked(connect).mockRejectedValueOnce(new ApiError("BRUV isn't answering.", 'unavailable'))
    vi.mocked(connect).mockResolvedValue(backend())
    render(App)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't reach BRUV: BRUV isn't answering.")
    await fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('Version 2.0.0')).toBeInTheDocument()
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
    await screen.findByText('Version 2.0.0')
    unpaired?.()
    expect(await screen.findByRole('heading', { name: 'Connect to BRUV' })).toBeInTheDocument()
    expect(screen.queryByText('Version 2.0.0')).not.toBeInTheDocument()
  })

  it('asks whether a waiting device may come in, over the app', async () => {
    vi.mocked(connect).mockResolvedValue(backend({ listPairingRequests: async () => [{ id: 'q1', name: 'Tablet', address: '192.168.1.9', expires_at: soon() }] }))
    render(App)
    const prompt = await screen.findByRole('alertdialog', { name: 'Allow this device?' })
    expect(prompt).toHaveTextContent('Tablet')
    await waitFor(() => expect(screen.getByText('Version 2.0.0')).toBeInTheDocument())
  })
})
