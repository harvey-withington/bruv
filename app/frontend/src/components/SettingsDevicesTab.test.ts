import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { ApiError } from '../lib/api/client'
import type { DeviceAddress } from '../lib/api/contract.gen'
import type { Stubs } from '../lib/api/mock'
import { session } from '../lib/session.svelte'
import { toasts } from '../lib/toast.svelte'
import { loadedForm, preferences } from './settingsFixtures'
import SettingsDevicesTab from './SettingsDevicesTab.svelte'

const found: DeviceAddress[] = [
  { url: 'http://ripped:9870', kind: 'host' },
  { url: 'http://192.168.1.20:9870', kind: 'network', interface: 'Wi-Fi' },
]

async function setup(server: Stubs['server'] = {}) {
  const made = await loadedForm({
    server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [], listPairingRequests: async () => [], listDevices: async () => [], listDeviceAddresses: async () => found, ...server },
  })
  await session.start(made.backend)
  render(SettingsDevicesTab, { form: made.form })
  return made
}

beforeEach(() => {
  session.close()
  toasts.items = []
})

describe('SettingsDevicesTab', () => {
  it("offers the addresses found, the page's own by default, and keeps a choice until Save", async () => {
    const { form, updatePreferences } = await setup()
    expect(await screen.findByRole('radio', { name: /The address the page was opened on/ })).toBeChecked()
    expect(screen.getByRole('radio', { name: /On Wi-Fi/ })).not.toBeChecked()
    expect(screen.getByText(/A pairing code's link and QR code are built on it/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Pair a device' })).toBeInTheDocument()

    await userEvent.click(screen.getByRole('radio', { name: /On Wi-Fi/ }))
    expect(updatePreferences).not.toHaveBeenCalled()
    await form.save()
    expect(updatePreferences).toHaveBeenCalledExactlyOnceWith({ device_address: 'http://192.168.1.20:9870' })
  })

  it('shows an address that was typed as Another address, and takes a new one', async () => {
    const saved = 'https://vpn.example'
    const { form } = await setup({ getPreferences: async () => ({ ...preferences, device_address: saved }), listDeviceAddresses: async () => [{ url: saved, kind: 'saved' }, ...found] })
    expect(await screen.findByRole('radio', { name: 'Another address…' })).toBeChecked()
    expect(screen.queryByRole('radio', { name: /Saved in Settings/ })).not.toBeInTheDocument()
    const typed = screen.getByRole('textbox', { name: 'Another address…' })
    expect(typed).toHaveValue(saved)
    await userEvent.clear(typed)
    await userEvent.type(typed, 'https://bruv.example')
    expect(form.preferences.draft?.device_address).toBe('https://bruv.example')
  })

  it('says a server too old to list its addresses is older, with no error, and still takes one typed', async () => {
    const older = async (): Promise<DeviceAddress[]> => {
      throw new ApiError("this BRUV doesn't offer ListDeviceAddresses", 'unsupported')
    }
    await setup({ listDeviceAddresses: older })
    expect(await screen.findByText(/runs an older BRUV that can't list its addresses/)).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: 'Another address…' })).toBeInTheDocument()
    expect(toasts.items).toHaveLength(0)
  })
})
