import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { SharingStatus } from '../lib/api/contract.gen'
import type { Stubs } from '../lib/api/mock'
import { session } from '../lib/session.svelte'
import { loadedForm, sharingStatus } from './settingsFixtures'
import SharingSettings from './SharingSettings.svelte'

const server = { getBuildInfo: async () => ({ version: '2.0.0', desktop: true }), listRepos: async () => [], listPairingRequests: async () => [], listDevices: async () => [], listDeviceAddresses: async () => [] }

async function setup(stubs: Stubs = {}, status: SharingStatus = sharingStatus) {
  const getSharingStatus = vi.fn(async () => status)
  const made = await loadedForm({ ...stubs, server: { ...server, ...stubs.server }, shell: { getSharingStatus, ...stubs.shell } }, true)
  await session.start(made.backend)
  render(SharingSettings, { form: made.form })
  return { ...made, getSharingStatus }
}

beforeEach(() => session.close())

describe('SharingSettings', () => {
  it('lets other devices connect on Save, and reads how sharing stands again after', async () => {
    const { form, updateSharing, getSharingStatus } = await setup()
    const toggle = await screen.findByRole('checkbox', { name: 'Let other devices connect' })
    expect(toggle).not.toBeChecked()
    expect(screen.getByRole('combobox', { name: 'Keep this computer awake while sharing' })).toBeDisabled()

    await userEvent.click(toggle)
    expect(updateSharing).not.toHaveBeenCalled()
    expect(screen.getByRole('combobox', { name: 'Keep this computer awake while sharing' })).toBeEnabled()
    const before = getSharingStatus.mock.calls.length
    await form.save()
    expect(updateSharing).toHaveBeenCalledExactlyOnceWith({ enabled: true })
    await waitFor(() => expect(getSharingStatus.mock.calls.length).toBeGreaterThan(before))
  })

  it('says where other devices connect, or why they cannot', async () => {
    await setup({}, { ...sharingStatus, listening: true })
    expect(await screen.findByText(/Other devices can connect, on port 9870/)).toBeInTheDocument()
    session.close()
    document.body.innerHTML = ''
    await setup({}, { ...sharingStatus, error: 'port 9870 is in use' })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't let other devices connect: port 9870 is in use")
  })

  it('is shown disabled while the window uses another server, saying why', async () => {
    await setup({ local: false, serverName: 'RIPPED' })
    expect(await screen.findByRole('checkbox', { name: 'Let other devices connect' })).toBeDisabled()
    expect(screen.getByText(/This window is using RIPPED/)).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Start BRUV when you sign in' })).toBeEnabled()
  })
})
