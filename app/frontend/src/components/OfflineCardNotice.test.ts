import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { offline } from '../lib/offline.svelte'
import { goOffline, keptVault } from '../lib/offline.fixtures'
import { VaultStore } from '../lib/vault.svelte'
import OfflineCardNotice from './OfflineCardNotice.svelte'

async function setup() {
  const made = await keptVault()
  const vault = new VaultStore('r1', made.repo)
  return { ...made, vault, show: () => render(OfflineCardNotice, { vault, cardId: 'c1' }) }
}

describe('OfflineCardNotice', () => {
  it('says nothing of a kept card that is up to date', async () => {
    const { show } = await setup()
    show()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
    expect(screen.queryByRole('note')).not.toBeInTheDocument()
  })

  it('says, working offline, that changes are saved here and where the card is filed', async () => {
    const { server, api, show } = await setup()
    goOffline(server)
    await api.updateCard('c1', { title: 'Edited' })
    show()
    expect(screen.getByRole('status')).toHaveTextContent('Changes are saved on this device')
    expect(screen.getByRole('note')).toHaveTextContent('Pinned in Inbox (not in a project)')
  })

  it('offers to settle a clash with the server', async () => {
    const { server, api, show } = await setup()
    goOffline(server)
    await api.updateCard('c1', { title: 'Mine' })
    server.homeEdit('c1', { title: 'Theirs' })
    server.down = false
    offline.working = false
    await offline.sync()
    show()
    expect(screen.getByRole('status')).toHaveTextContent('changed here and on the server in the same place')
    await userEvent.click(screen.getByRole('button', { name: 'Resolve' }))
    expect(await screen.findByRole('dialog', { name: 'Changes made offline' })).toBeInTheDocument()
  })

  it('says why changes could not be sent, and tries again when asked', async () => {
    const { server, api, show } = await setup()
    goOffline(server)
    await api.updateCard('c1', { title: 'Edited' })
    const kept = server.cards.get('c1')
    server.cards.delete('c1')
    server.down = false
    offline.working = false
    await offline.sync()
    show()
    expect(screen.getByRole('status')).toHaveTextContent("Couldn't sync the changes made offline: no such card")
    if (kept) server.add(kept)
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    await waitFor(() => expect(screen.queryByRole('status')).not.toBeInTheDocument())
    expect(server.cards.get('c1')?.title).toBe('Edited')
  })
})
