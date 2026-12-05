import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import { offline } from '../lib/offline.svelte'
import { goOffline, keptVault, offlineVault } from '../lib/offline.fixtures'
import OfflineMark from './OfflineMark.svelte'

describe('OfflineMark', () => {
  it('shows nothing on a card that is not kept', () => {
    offlineVault()
    render(OfflineMark, { cardId: 'c1' })
    expect(screen.queryByRole('img')).not.toBeInTheDocument()
  })

  it('marks a kept card quietly, and says where it stands', async () => {
    await keptVault()
    render(OfflineMark, { cardId: 'c1' })
    expect(screen.getByRole('img', { name: 'Kept on this device. Up to date just now' })).toHaveClass('quiet')
  })

  it('is louder on a card with changes waiting', async () => {
    const { server, api } = await keptVault()
    goOffline(server)
    await api.updateCard('c1', { title: 'Edited' })
    render(OfflineMark, { cardId: 'c1' })
    expect(screen.getByRole('img', { name: 'Kept on this device. Changes saved on this device' })).toHaveClass('pending')
    expect(offline.pendingCount).toBe(1)
  })
})
