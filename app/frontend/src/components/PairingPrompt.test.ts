import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { access } from '../lib/access.svelte'
import type { PairingRequest } from '../lib/api/contract.gen'
import { mockBackend, type Stubs } from '../lib/api/mock'
import { toasts } from '../lib/toast.svelte'
import PairingPrompt from './PairingPrompt.svelte'

const soon = () => new Date(Date.now() + 5 * 60_000).toISOString()
const tablet = (): PairingRequest => ({ id: 'q1', name: 'Tablet', address: '192.168.1.9', expires_at: soon() })
const NOW = '2027-01-01T00:00:00Z'

function start(requests: PairingRequest[], server: Stubs['server'] = {}) {
  let list = requests
  const backend = mockBackend({ server: { listPairingRequests: async () => list, ...server } })
  access.attach(backend)
  render(PairingPrompt)
  return { backend, set: (next: PairingRequest[]) => (list = next) }
}

beforeEach(() => {
  access.detach()
  toasts.items = []
})

describe('PairingPrompt', () => {
  it('asks nothing while nobody is waiting, and asks when a device gives the code', async () => {
    const { backend, set } = start([])
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
    set([tablet()])
    backend.serverFeed.emit('pairing.changed', {})
    const dialog = await screen.findByRole('alertdialog', { name: 'Allow this device?' })
    expect(dialog).toHaveTextContent('Tablet')
    expect(dialog).toHaveTextContent('From 192.168.1.9')
    expect(dialog).toHaveTextContent('Time left:')
  })

  it('asks about an assistant signing in as such, and says what it may do once allowed', async () => {
    const assistant: PairingRequest = { id: 'q2', name: 'Claude Code', address: '100.64.0.9', expires_at: soon(), for: { client: 'Claude Code', vault_id: 'v1', vault_name: 'Home' } }
    const applyPairingRequest = vi.fn(async () => ({ id: '', name: 'Claude Code', created_at: NOW, last_seen_at: NOW }))
    start([assistant], { applyPairingRequest })
    const dialog = await screen.findByRole('alertdialog', { name: 'Allow this assistant?' })
    expect(dialog).toHaveTextContent('read and change the cards in Home, and nothing else')
    await userEvent.click(screen.getByRole('button', { name: 'Allow' }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(['Claude Code can sign in to the board tools of Home']))
  })

  it('allows the device and says it is paired', async () => {
    const applyPairingRequest = vi.fn(async () => ({ id: 'd9', name: 'Tablet', created_at: NOW, last_seen_at: NOW }))
    start([tablet()], { applyPairingRequest })
    await userEvent.click(await screen.findByRole('button', { name: 'Allow' }))
    expect(applyPairingRequest).toHaveBeenCalledWith('q1')
    await waitFor(() => expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument())
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Tablet is paired'])
  })

  it('turns the device away, then asks about the next one', async () => {
    const deletePairingRequest = vi.fn(async () => {})
    start([tablet(), { ...tablet(), id: 'q2', name: 'Stranger' }], { deletePairingRequest })
    await userEvent.click(await screen.findByRole('button', { name: 'Deny' }))
    expect(deletePairingRequest).toHaveBeenCalledWith('q1')
    expect(await screen.findByRole('alertdialog')).toHaveTextContent('Stranger')
  })

  it('never lets a device in on a stray Enter, and closing answers nothing', async () => {
    const applyPairingRequest = vi.fn()
    const deletePairingRequest = vi.fn()
    start([tablet()], { applyPairingRequest, deletePairingRequest })
    await screen.findByRole('alertdialog')
    await userEvent.keyboard('{Enter}')
    expect(screen.getByRole('alertdialog')).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument())
    expect(applyPairingRequest).not.toHaveBeenCalled()
    expect(deletePairingRequest).not.toHaveBeenCalled()
    expect(access.requests).toHaveLength(1) // still answerable from the devices list
  })

  it('says why when the answer could not be given', async () => {
    start([tablet()], { applyPairingRequest: async () => Promise.reject(new Error('that request was already answered')) })
    await userEvent.click(await screen.findByRole('button', { name: 'Allow' }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't allow that device: that request was already answered"]))
  })
})
