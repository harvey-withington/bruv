import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { access } from '../lib/access.svelte'
import { mockBackend } from '../lib/api/mock'
import { session } from '../lib/session.svelte'
import PairingAddress from './PairingAddress.svelte'

async function start(url: string) {
  await session.start(mockBackend({ url, server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [], listPairingRequests: async () => [], listDeviceAddresses: async () => [{ url: 'http://ripped:9870', kind: 'host' }] } }))
  await access.loadAddresses()
}

beforeEach(() => session.close())

describe('PairingAddress', () => {
  it("on the server's computer, explains why, starts on the first address found and remembers it", async () => {
    await start('http://127.0.0.1:9870')
    const onchoose = vi.fn(async () => {})
    render(PairingAddress, { initial: '', oncancel: vi.fn(), onchoose })
    expect(screen.getByText(/This page's address only works on this computer/)).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: /http:\/\/ripped:9870/ })).toBeChecked()
    await userEvent.click(screen.getByRole('button', { name: 'Show the code' }))
    expect(onchoose).toHaveBeenCalledWith('http://ripped:9870', true)
  })

  it("elsewhere, offers the page's own address and leaves Remember to the user", async () => {
    await start('https://bruv.example')
    const onchoose = vi.fn(async () => {})
    const oncancel = vi.fn()
    render(PairingAddress, { initial: 'https://bruv.example', remember: false, oncancel, onchoose })
    expect(screen.getByText(/This page's own address is used unless you choose another/)).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: /The address this page is open on/ })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Remember this address' })).not.toBeChecked()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(oncancel).toHaveBeenCalledTimes(1)
    expect(onchoose).not.toHaveBeenCalled()
  })
})
