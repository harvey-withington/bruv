import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { confirmState } from '../lib/confirm.svelte'
import { route } from '../lib/route.svelte'
import { openVault } from './cardFixtures'
import PinPanel from './PinPanel.svelte'

async function setup(categoryIds: string[], repo: Parameters<typeof openVault>[1] = {}) {
  const opened = await openVault({ category_ids: categoryIds }, repo)
  render(PinPanel, { vault: opened.vault, detail: opened.vault.card! })
  return opened
}

beforeEach(() => confirmState.answer(false))
afterEach(() => route.replace({ project: null, card: null }))

describe('PinPanel', () => {
  it('shows each place the card is filed, by its path', async () => {
    await setup(['todo'])
    expect(screen.getByRole('button', { name: 'Good Egg › Apps › BRUV › To do' })).toBeInTheDocument()
  })

  it('says a card filed nowhere is unfiled, and offers to file it', async () => {
    await setup([])
    expect(screen.getByText('Unfiled')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'File in a category' })).toBeInTheDocument()
  })

  it('files the card in another category', async () => {
    const pinCard = vi.fn(async () => {})
    const { getCard, stored } = await setup(['todo'], { pinCard })
    await userEvent.click(screen.getByRole('button', { name: 'File in another category' }))
    stored({ category_ids: ['todo', 'done'] })
    await userEvent.click(screen.getByRole('button', { name: /Done/ }))
    expect(pinCard).toHaveBeenCalledWith('c1', 'done', '')
    await waitFor(() => expect(getCard).toHaveBeenCalledTimes(2))
  })

  it('moves the card, and goes where it went', async () => {
    const moveCard = vi.fn(async () => {})
    await setup(['todo'], { moveCard })
    await userEvent.click(screen.getByRole('button', { name: 'Move from To do to another category' }))
    await userEvent.click(screen.getByRole('button', { name: /Done/ }))
    expect(moveCard).toHaveBeenCalledWith('c1', 'todo', 'done', '')
    await waitFor(() => expect(route.project).toBe('p1'))
    expect(route.card).toBe('c1')
  })

  it('asks before unpinning, and warns when it is the last place', async () => {
    const unpinCard = vi.fn(async () => {})
    await setup(['todo'], { unpinCard })
    await userEvent.click(screen.getByRole('button', { name: 'Unpin from "To do"' }))
    expect(confirmState.pending).toMatchObject({ title: 'Unpin from "To do"?', message: 'The card will be unfiled. It stays in the vault.' })
    expect(unpinCard).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(unpinCard).toHaveBeenCalledWith('c1', 'todo'))
  })

  it('goes to a place the card is filed', async () => {
    await setup(['todo'])
    await userEvent.click(screen.getByRole('button', { name: 'Good Egg › Apps › BRUV › To do' }))
    expect(route.project).toBe('p1')
  })
})
