import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { offline } from '../lib/offline.svelte'
import { offlineVault } from '../lib/offline.fixtures'
import { card } from '../lib/offline/fixtures'
import { toasts } from '../lib/toast.svelte'
import OfflineKeepAll from './OfflineKeepAll.svelte'

const button = () => screen.getByRole('button', { name: 'Keep these cards on this device' })

beforeEach(() => {
  toasts.items = []
})

describe('OfflineKeepAll', () => {
  it('keeps every card it is given on this device', async () => {
    const { server } = offlineVault()
    server.add(card({ id: 'c2', title: 'Second' }))
    render(OfflineKeepAll, { cardIds: ['c1', 'c2'] })
    await userEvent.click(button())
    await waitFor(() => expect(offline.cards).toHaveLength(2))
    await waitFor(() => expect(toasts.items.at(-1)?.message).toBe('Cards now kept on this device: 2'))
    expect(button()).toBeEnabled()
  })

  it('stays visible but off with no cards to keep, saying why', () => {
    offlineVault()
    render(OfflineKeepAll, { cardIds: [] })
    expect(button()).toBeDisabled()
    expect(button()).toHaveAttribute('title', 'There are no cards here to keep')
  })

  it('is not there where the server cannot go out of reach', () => {
    offlineVault({ local: true })
    render(OfflineKeepAll, { cardIds: ['c1'] })
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })
})
