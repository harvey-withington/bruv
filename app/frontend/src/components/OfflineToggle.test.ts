import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { confirmState } from '../lib/confirm.svelte'
import { offline } from '../lib/offline.svelte'
import { goOffline, keptVault, offlineVault } from '../lib/offline.fixtures'
import { toasts } from '../lib/toast.svelte'
import OfflineToggle from './OfflineToggle.svelte'

const toggle = () => screen.getByRole('button', { name: /available offline/i })

beforeEach(() => {
  toasts.items = []
  confirmState.answer(false)
})

describe('OfflineToggle', () => {
  it('keeps the card on this device, then stops keeping it', async () => {
    offlineVault()
    render(OfflineToggle, { cardId: 'c1', title: 'Post' })
    expect(toggle()).toHaveAttribute('aria-pressed', 'false')
    await userEvent.click(toggle())
    await waitFor(() => expect(toggle()).toHaveAttribute('aria-pressed', 'true'))
    expect(toasts.items.at(-1)?.message).toBe('“Post” is available offline')
    await userEvent.click(toggle())
    await waitFor(() => expect(toggle()).toHaveAttribute('aria-pressed', 'false'))
  })

  it('asks before losing changes that have not reached the server', async () => {
    const { server, api } = await keptVault()
    server.down = true
    await api.updateCard('c1', { title: 'Edited in a tunnel' })
    render(OfflineToggle, { cardId: 'c1', title: 'Edited in a tunnel' })
    await userEvent.click(toggle())
    await waitFor(() => expect(confirmState.pending?.title).toBe("This card has changes made offline that haven't synced yet. Stop keeping it offline and discard them?"))
    confirmState.answer(false)
    await waitFor(() => expect(toggle()).toBeEnabled())
    expect(offline.isMarked('c1')).toBe(true)

    await userEvent.click(toggle())
    await waitFor(() => expect(confirmState.pending).not.toBeNull())
    confirmState.answer(true)
    await waitFor(() => expect(offline.isMarked('c1')).toBe(false))
  })

  it('cannot be changed while working offline, and says so', async () => {
    const { server } = await keptVault()
    goOffline(server)
    render(OfflineToggle, { cardId: 'c1', title: 'Post' })
    expect(toggle()).toBeDisabled()
    expect(toggle()).toHaveAttribute('title', 'This cannot be changed while working offline')
  })

  it('is not there where the server cannot go out of reach', () => {
    offlineVault({ local: true })
    render(OfflineToggle, { cardId: 'c1', title: 'Post' })
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })
})
