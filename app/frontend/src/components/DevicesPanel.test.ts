import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Device, DeviceAddress, PairingRequest } from '../lib/api/contract.gen'
import { TOKEN_KEY } from '../lib/api/connection'
import { mockBackend, type Stubs } from '../lib/api/mock'
import { confirmState } from '../lib/confirm.svelte'
import { session } from '../lib/session.svelte'
import { toasts } from '../lib/toast.svelte'
import DevicesPanel from './DevicesPanel.svelte'

const NOW = '2027-01-01T00:00:00Z'
const NEVER = '0001-01-01T00:00:00Z'
const soon = () => new Date(Date.now() + 5 * 60_000).toISOString()
const phone: Device = { id: 'd1', name: 'Phone', created_at: NOW, last_seen_at: NOW, current: true }
const laptop: Device = { id: 'd2', name: 'Laptop', created_at: NOW, last_seen_at: NEVER }

async function start(server: Stubs['server'] = {}, rest: Omit<Stubs, 'server'> = {}) {
  const backend = mockBackend({
    server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [], listPairingRequests: async () => [], listDevices: async () => [phone, laptop], ...server },
    ...rest,
  })
  await session.start(backend)
  render(DevicesPanel)
  return backend
}

const found: DeviceAddress[] = [
  { url: 'http://ripped:9870', kind: 'host' },
  { url: 'http://192.168.1.20:9870', kind: 'network', interface: 'Ethernet' },
]
const LOCAL = 'http://127.0.0.1:9870'
const pairingAt = (address: string) => ({ code: 'ABCDE23456', url: `${address}/#/pair/ABCDE23456`, qr: 'data:image/png;base64,AAAA', expires_at: soon() })
const opensAt = vi.fn(async (draft: { address?: string }) => pairingAt(draft.address || 'https://saved.example'))

const row = (name: string) => screen.getByText(name).closest('li') as HTMLElement

beforeEach(() => {
  session.close()
  toasts.items = []
})

describe('DevicesPanel', () => {
  it('lists the paired devices, marks this one, and says when each was seen', async () => {
    await start()
    expect(await screen.findByText('Phone')).toBeInTheDocument()
    expect(within(row('Phone')).getByText('This device')).toBeInTheDocument()
    expect(row('Phone')).toHaveTextContent(/Paired .*2027.* · last seen .*2027/)
    expect(within(row('Laptop')).queryByText('This device')).not.toBeInTheDocument()
    expect(row('Laptop')).toHaveTextContent('never seen')
  })

  it('says an assistant signed in may use one vault\'s board tools only', async () => {
    const assistant: Device = { id: 'd3', name: 'Claude Code', created_at: NOW, last_seen_at: NOW, vault: 'v1' }
    await start({ listDevices: async () => [phone, assistant], listRepos: async () => [{ id: 'v1', name: 'Home', path: 'C:/vault' }] })
    expect(await screen.findByText('Claude Code')).toBeInTheDocument()
    expect(row('Claude Code')).toHaveTextContent('Board tools for Home only, signed in by an assistant')
    expect(row('Phone')).not.toHaveTextContent('Board tools')
  })

  it('says why the list could not be loaded, and loads it on Try again', async () => {
    const listDevices = vi.fn<() => Promise<Device[]>>().mockRejectedValueOnce(new Error('disk full')).mockResolvedValue([phone])
    await start({ listDevices })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load the devices: disk full")
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('Phone')).toBeInTheDocument()
  })

  it('renames a device in place: Enter commits, Escape leaves it', async () => {
    const updateDevice = vi.fn(async (_id: string, edit: { name?: string | null }) => ({ ...laptop, name: edit.name ?? '' }))
    await start({ updateDevice })
    await userEvent.click(await screen.findByRole('button', { name: 'Rename Laptop' }))
    await userEvent.keyboard('{Escape}')
    expect(updateDevice).not.toHaveBeenCalled()
    expect(screen.getByText('Laptop')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Rename Laptop' }))
    await userEvent.clear(screen.getByLabelText('Device name'))
    await userEvent.keyboard('Work laptop{Enter}')
    expect(updateDevice).toHaveBeenCalledWith('d2', { name: 'Work laptop' })
    expect(await screen.findByText('Work laptop')).toBeInTheDocument()
  })

  it('unpairs another device only once confirmed', async () => {
    const deleteDevice = vi.fn(async () => {})
    await start({ deleteDevice })
    await userEvent.click(await screen.findByRole('button', { name: 'Unpair Laptop' }))
    expect(confirmState.pending).toMatchObject({ title: 'Unpair Laptop?', confirmLabel: 'Unpair' })
    confirmState.answer(false)
    await Promise.resolve()
    expect(deleteDevice).not.toHaveBeenCalled()

    await userEvent.click(screen.getByRole('button', { name: 'Unpair Laptop' }))
    confirmState.answer(true)
    await waitFor(() => expect(screen.queryByText('Laptop')).not.toBeInTheDocument())
    expect(deleteDevice).toHaveBeenCalledWith('d2')
    expect(session.unpaired).toBe(false)
  })

  it('signs this browser out when it unpairs itself', async () => {
    localStorage.setItem(TOKEN_KEY, 'tok')
    const deleteDevice = vi.fn(async () => {})
    await start({ deleteDevice })
    await userEvent.click(await screen.findByRole('button', { name: 'Unpair Phone' }))
    expect(confirmState.pending?.message).toContain('This is the device you are using.')
    confirmState.answer(true)
    await waitFor(() => expect(session.unpaired).toBe(true))
    expect(deleteDevice).toHaveBeenCalledWith('d1')
    expect(localStorage.getItem(TOKEN_KEY)).toBeNull()
  })

  it("keeps the desktop app's own pairing: its Unpair is there, disabled, saying why", async () => {
    await start({}, { shell: {} })
    await screen.findByText('Phone')
    const unpair = screen.getByRole('button', { name: 'Unpair Phone' })
    expect(unpair).toBeDisabled()
    expect(unpair).toHaveAttribute('title', 'The desktop app is always paired with its own server')
    expect(screen.getByRole('button', { name: 'Unpair Laptop' })).toBeEnabled()
  })

  it('opens a pairing code with its link and QR code, and cancels it', async () => {
    const createPairing = vi.fn(async () => ({ code: 'ABCDE23456', url: 'https://bruv.example/#/pair/ABCDE23456', qr: 'data:image/png;base64,AAAA', expires_at: soon() }))
    const deletePairing = vi.fn(async () => {})
    await start({ createPairing, deletePairing }, { url: 'https://bruv.example' })
    await userEvent.click(screen.getByRole('button', { name: 'Pair a device' }))
    expect(createPairing).toHaveBeenCalledWith({ address: 'https://bruv.example' })
    expect(await screen.findByText('ABCDE23456')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'QR code of the pairing link' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Pair a device' })).toBeDisabled()

    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(deletePairing).toHaveBeenCalledTimes(1)
    expect(screen.queryByText('ABCDE23456')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Pair a device' })).toBeEnabled()
  })

  it('says why a code could not be opened', async () => {
    await start({ createPairing: async () => Promise.reject(new Error('no entropy')) })
    await userEvent.click(screen.getByRole('button', { name: 'Pair a device' }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't open a pairing code: no entropy"]))
  })

  it('lists the devices waiting to be allowed, with Allow and Deny', async () => {
    const waiting: PairingRequest[] = [{ id: 'q1', name: 'Tablet', address: '192.168.1.9', expires_at: soon() }]
    const applyPairingRequest = vi.fn(async () => ({ id: 'd3', name: 'Tablet', created_at: NOW, last_seen_at: NOW }))
    await start({ listPairingRequests: async () => waiting, applyPairingRequest })
    expect(await screen.findByText('Waiting to be allowed')).toBeInTheDocument()
    expect(row('Tablet')).toHaveTextContent('From 192.168.1.9')
    expect(within(row('Tablet')).getByRole('button', { name: 'Deny' })).toBeInTheDocument()
    await userEvent.click(within(row('Tablet')).getByRole('button', { name: 'Allow' }))
    expect(applyPairingRequest).toHaveBeenCalledWith('q1')
    await waitFor(() => expect(screen.queryByText('Waiting to be allowed')).not.toBeInTheDocument())
  })

  describe('the address a new device opens', () => {
    it('on the server\'s own computer with none set, asks for one first and remembers it', async () => {
      const createPairing = vi.fn(opensAt)
      const updatePreferences = vi.fn(async () => ({}) as never)
      await start({ createPairing, updatePreferences, listDeviceAddresses: async () => found }, { url: LOCAL })
      await userEvent.click(screen.getByRole('button', { name: 'Pair a device' }))
      expect(await screen.findByText(/This page's address only works on this computer/)).toBeInTheDocument()
      expect(createPairing).not.toHaveBeenCalled()
      expect(screen.getByRole('radio', { name: /http:\/\/ripped:9870/ })).toBeChecked()
      expect(screen.getByRole('radio', { name: /On Ethernet/ })).not.toBeChecked()
      expect(screen.getByRole('checkbox', { name: 'Remember this address' })).toBeChecked()

      await userEvent.click(screen.getByRole('radio', { name: /On Ethernet/ }))
      await userEvent.click(screen.getByRole('button', { name: 'Show the code' }))
      expect(updatePreferences).toHaveBeenCalledWith({ device_address: 'http://192.168.1.20:9870' })
      expect(createPairing).toHaveBeenCalledWith({ address: 'http://192.168.1.20:9870' })
      expect(await screen.findByText('Devices open http://192.168.1.20:9870')).toBeInTheDocument()
    })

    it('takes another address typed in, and keeps it only when asked', async () => {
      const createPairing = vi.fn(opensAt)
      const updatePreferences = vi.fn(async () => ({}) as never)
      await start({ createPairing, updatePreferences, listDeviceAddresses: async () => [] }, { url: LOCAL })
      await userEvent.click(screen.getByRole('button', { name: 'Pair a device' }))
      expect(await screen.findByText(/found no address of this computer/)).toBeInTheDocument()
      expect(screen.getByRole('radio', { name: 'Another address…' })).toBeChecked()
      await userEvent.type(screen.getByRole('textbox', { name: 'Another address…' }), 'https://vpn.example')
      await userEvent.click(screen.getByRole('checkbox', { name: 'Remember this address' }))
      await userEvent.click(screen.getByRole('button', { name: 'Show the code' }))
      expect(createPairing).toHaveBeenCalledWith({ address: 'https://vpn.example' })
      expect(updatePreferences).not.toHaveBeenCalled()
    })

    it('uses the address set, saying which, with Change to choose another', async () => {
      const createPairing = vi.fn(opensAt)
      await start({ createPairing, listDeviceAddresses: async () => [{ url: 'https://saved.example', kind: 'saved' }, ...found] }, { url: LOCAL })
      await userEvent.click(screen.getByRole('button', { name: 'Pair a device' }))
      expect(createPairing).toHaveBeenCalledWith({ address: '' })
      expect(await screen.findByText('Devices open https://saved.example')).toBeInTheDocument()

      await userEvent.click(screen.getByRole('button', { name: 'Change' }))
      expect(await screen.findByRole('radio', { name: /https:\/\/saved.example/ })).toBeChecked()
      await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
      expect(screen.getByText('ABCDE23456')).toBeInTheDocument()
    })

    it("elsewhere uses the page's own address, and Change can choose another without keeping it", async () => {
      const createPairing = vi.fn(opensAt)
      const updatePreferences = vi.fn(async () => ({}) as never)
      await start({ createPairing, updatePreferences, listDeviceAddresses: async () => found }, { url: 'https://bruv.example' })
      await userEvent.click(screen.getByRole('button', { name: 'Pair a device' }))
      expect(createPairing).toHaveBeenCalledWith({ address: 'https://bruv.example' })
      await userEvent.click(await screen.findByRole('button', { name: 'Change' }))
      expect(await screen.findByRole('radio', { name: /The address this page is open on/ })).toBeChecked()
      expect(screen.getByRole('checkbox', { name: 'Remember this address' })).not.toBeChecked()
      await userEvent.click(screen.getByRole('radio', { name: /This computer's name/ }))
      await userEvent.click(screen.getByRole('button', { name: 'Show the code' }))
      expect(createPairing).toHaveBeenLastCalledWith({ address: 'http://ripped:9870' })
      expect(updatePreferences).not.toHaveBeenCalled()
      expect(await screen.findByText('Devices open http://ripped:9870')).toBeInTheDocument()
    })
  })
})
