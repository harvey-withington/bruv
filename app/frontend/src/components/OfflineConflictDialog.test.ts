import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { offline } from '../lib/offline.svelte'
import { goOffline, keptVault } from '../lib/offline.fixtures'
import OfflineConflictDialog from './OfflineConflictDialog.svelte'

/** The card's title and description changed here and at home, differently. */
async function clashing() {
  const made = await keptVault()
  goOffline(made.server)
  await made.api.updateCard('c1', { title: 'Mine', description: 'my intro' })
  made.server.homeEdit('c1', { title: 'Theirs', description: 'their intro' })
  made.server.down = false
  offline.working = false
  await offline.sync()
  const onclose = vi.fn()
  render(OfflineConflictDialog, { cardId: 'c1', onclose })
  await screen.findByRole('region', { name: 'Title' })
  return { ...made, onclose }
}

describe('OfflineConflictDialog', () => {
  it('shows both versions of each thing that clashed', async () => {
    await clashing()
    const title = within(screen.getByRole('region', { name: 'Title' }))
    expect(title.getByText('Mine')).toBeInTheDocument()
    expect(title.getByText('Theirs')).toBeInTheDocument()
    // Keeping both means something for a text, not for a title.
    expect(title.queryByRole('button', { name: 'Keep both' })).not.toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: 'Description' })).getByRole('button', { name: 'Keep both' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Keep these' })).toBeDisabled()
  })

  it('sends the card with what was chosen, once everything is chosen', async () => {
    const { server, onclose } = await clashing()
    await userEvent.click(within(screen.getByRole('region', { name: 'Title' })).getByRole('button', { name: "Keep this device's" }))
    expect(screen.getByRole('button', { name: 'Keep these' })).toBeDisabled()
    await userEvent.click(within(screen.getByRole('region', { name: 'Description' })).getByRole('button', { name: 'Keep both' }))
    await userEvent.click(screen.getByRole('button', { name: 'Keep these' }))
    await waitFor(() => expect(onclose).toHaveBeenCalledOnce())
    expect(server.cards.get('c1')).toMatchObject({ title: 'Mine', description: 'their intro\n\n---\n\nmy intro' })
    expect(offline.summary('c1')?.status).toBe('synced')
  })

  it('changes nothing when closed without choosing', async () => {
    const { server, onclose } = await clashing()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalledOnce()
    expect(server.cards.get('c1')?.title).toBe('Theirs')
    expect(offline.summary('c1')?.status).toBe('conflict')
  })
})
