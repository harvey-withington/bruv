import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { SharingStatus } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { session } from '../lib/session.svelte'
import { SharingState } from '../lib/sharing.svelte'
import { toasts } from '../lib/toast.svelte'
import { sharingStatus } from './settingsFixtures'
import SharingHttps from './SharingHttps.svelte'

const running = { installed: true, running: true, url: '' }

async function setup(status: SharingStatus, listening = true, applySharingTailscale = vi.fn(async () => ({ ...status, tailscale: { ...running, url: 'https://laptop.tail1.ts.net' } }))) {
  const listDeviceAddresses = vi.fn(async () => [])
  const backend = mockBackend({
    server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: true }), listRepos: async () => [], listPairingRequests: async () => [], listDeviceAddresses },
    shell: { getSharingStatus: async () => status, applySharingTailscale },
  })
  await session.start(backend)
  const state = new SharingState(backend.shell!)
  await state.load()
  render(SharingHttps, { state, listening })
  return { applySharingTailscale, listDeviceAddresses }
}

beforeEach(() => {
  session.close()
  toasts.items = []
})

describe('SharingHttps', () => {
  it('has Tailscale set https up, and pairing then uses the address', async () => {
    const { applySharingTailscale, listDeviceAddresses } = await setup({ ...sharingStatus, listening: true, tailscale: running })
    await userEvent.click(screen.getByRole('button', { name: 'Set up https with Tailscale' }))
    expect(applySharingTailscale).toHaveBeenCalledOnce()
    expect(await screen.findByText('Tailscale gives it https at https://laptop.tail1.ts.net.')).toBeInTheDocument()
    expect(toasts.items).toMatchObject([{ kind: 'success', message: 'BRUV is set up at https://laptop.tail1.ts.net, and pairing codes use it' }])
    await waitFor(() => expect(listDeviceAddresses).toHaveBeenCalled())
  })

  it('waits for other devices to be able to connect first', async () => {
    await setup({ ...sharingStatus, tailscale: running }, false)
    expect(screen.getByRole('button', { name: 'Set up https with Tailscale' })).toBeDisabled()
    expect(screen.getByText('Turn on Let other devices connect and save first.')).toBeInTheDocument()
  })

  it('says what Tailscale said when it could not', async () => {
    const refuse = vi.fn(async (): Promise<SharingStatus> => {
      throw new Error('Serve is not enabled on your tailnet')
    })
    await setup({ ...sharingStatus, listening: true, tailscale: running }, true, refuse)
    await userEvent.click(screen.getByRole('button', { name: 'Set up https with Tailscale' }))
    await waitFor(() => expect(toasts.items).toMatchObject([{ kind: 'error', message: "Couldn't set up https with Tailscale: Serve is not enabled on your tailnet" }]))
  })

  it('says what else gives https without Tailscale, and what to do when it is signed out', async () => {
    await setup(sharingStatus)
    expect(screen.getByText(/Tailscale Serve, or a reverse proxy/)).toBeInTheDocument()
    session.close()
    document.body.innerHTML = ''
    await setup({ ...sharingStatus, tailscale: { installed: true, running: false, url: '' } })
    expect(screen.getByText(/Tailscale is installed but not connected/)).toBeInTheDocument()
  })
})
