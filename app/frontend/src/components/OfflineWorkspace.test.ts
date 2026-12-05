import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { offline, offlineView } from '../lib/offline.svelte'
import { goOffline, keptVault, offlineVault } from '../lib/offline.fixtures'
import { session } from '../lib/session.svelte'
import { VaultStore } from '../lib/vault.svelte'
import OfflineWorkspace from './OfflineWorkspace.svelte'

/** A vault with a card kept on this device, open as the app has it: its store listening to the feed. */
async function setup() {
  const made = await keptVault()
  const vault = new VaultStore('r1', made.repo)
  const onopencard = vi.fn()
  return { ...made, onopencard, show: () => render(OfflineWorkspace, { vault, onopencard }) }
}

beforeEach(() => {
  session.restart = async () => {}
})

describe('OfflineWorkspace', () => {
  it('lists the cards kept on this device, each opening its card', async () => {
    const { onopencard, show } = await setup()
    offlineView.show()
    show()
    expect(screen.getByRole('heading', { name: 'Offline cards' })).toBeInTheDocument()
    expect(await screen.findByText(/Back online — everything is synced with/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /Post/ }))
    expect(onopencard).toHaveBeenCalledWith('c1')

    await userEvent.click(screen.getByRole('button', { name: 'Back to your projects' }))
    expect(offlineView.open).toBe(false)
  })

  it('says how to keep a card when none is kept', () => {
    const made = offlineVault()
    offlineView.show()
    render(OfflineWorkspace, { vault: new VaultStore('r1', made.repo), onopencard: vi.fn() })
    expect(screen.getByText(/No cards are kept offline on this device yet/)).toBeInTheDocument()
  })

  it('working offline, says so, adds a card to this device and tries the server when asked', async () => {
    const { server, onopencard, show } = await setup()
    goOffline(server)
    show()
    expect(screen.getByRole('heading', { name: 'Working offline' })).toBeInTheDocument()
    expect(screen.getByText(/1 cards are on this device/)).toBeInTheDocument()

    await userEvent.type(screen.getByLabelText('New card title — it goes in your Inbox'), 'Idea on the train{Enter}')
    await waitFor(() => expect(onopencard).toHaveBeenCalledOnce())
    expect(screen.getByRole('button', { name: /Idea on the train.*New — goes home on the next sync/ })).toBeInTheDocument()
    expect(offline.cards).toHaveLength(2)

    const reconnect = vi.spyOn(session, 'reconnect').mockImplementation(() => {})
    await userEvent.click(screen.getByRole('button', { name: 'Try to reconnect' }))
    expect(reconnect).toHaveBeenCalledOnce()
    reconnect.mockRestore()
  })

  it('after an outage, going back to the projects starts the app afresh', async () => {
    const { show } = await setup()
    offlineView.show()
    offlineView.afterOutage = true
    const restart = vi.fn(async () => {})
    session.restart = restart
    show()
    await userEvent.click(screen.getByRole('button', { name: 'Back to your projects' }))
    expect(restart).toHaveBeenCalledOnce()
  })
})
