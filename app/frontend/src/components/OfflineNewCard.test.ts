import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { offline } from '../lib/offline.svelte'
import { goOffline, keptVault } from '../lib/offline.fixtures'
import OfflineNewCard from './OfflineNewCard.svelte'

const input = () => screen.getByLabelText('New card title — it goes in your Inbox')

describe('OfflineNewCard', () => {
  it('makes a card on this device from the title typed, and hands it on to be opened', async () => {
    const { server } = await keptVault()
    goOffline(server)
    const oncreated = vi.fn()
    render(OfflineNewCard, { oncreated })
    expect(screen.getByRole('button', { name: 'New card' })).toBeDisabled()
    await userEvent.type(input(), 'Idea on the train{Enter}')
    await waitFor(() => expect(oncreated).toHaveBeenCalledOnce())
    expect(offline.cards.map((card) => card.title)).toContain('Idea on the train')
    expect(input()).toHaveValue('')
  })

  it('clears the title on Escape', async () => {
    const { server } = await keptVault()
    goOffline(server)
    render(OfflineNewCard, { oncreated: vi.fn() })
    await userEvent.type(input(), 'Never mind{Escape}')
    expect(input()).toHaveValue('')
  })
})
