import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { confirmState } from '../lib/confirm.svelte'
import { route } from '../lib/route.svelte'
import { openVault } from './cardFixtures'
import PinPanel from './PinPanel.svelte'

/** Opens the card pinned in categoryIds, seen from `from` (as if opened from that column) or from nowhere (the Inbox). */
async function setup(categoryIds: string[], repo: Parameters<typeof openVault>[1] = {}, from: string | null = null) {
  const opened = await openVault({ category_ids: categoryIds }, repo)
  if (from) opened.vault.openedFrom = { cardId: 'c1', categoryId: from }
  const { rerender } = render(PinPanel, { vault: opened.vault, detail: opened.vault.card! })
  /** Shows the card as the vault now has it, as the card dialog would. */
  const refresh = () => rerender({ vault: opened.vault, detail: opened.vault.card! })
  return { ...opened, refresh }
}

beforeEach(() => confirmState.answer(false))
afterEach(() => route.replace({ project: null, card: null }))

describe('PinPanel', () => {
  describe('seen from nowhere (the Inbox)', () => {
    it('lists each place the card is pinned, by its path', async () => {
      await setup(['todo', 'done'])
      expect(screen.getByRole('button', { name: 'Good Egg › Apps › BRUV › To do' })).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Good Egg › Apps › BRUV › Done' })).toBeInTheDocument()
      expect(screen.getByRole('button', { name: '+ Pin to another category' })).toBeInTheDocument()
    })

    it('offers to pin a card pinned nowhere, and then sees it from there', async () => {
      const pinCard = vi.fn(async () => {})
      const { vault } = await setup([], { pinCard })
      await userEvent.click(screen.getByRole('button', { name: 'Pin to...' }))
      await userEvent.click(screen.getByRole('button', { name: /Done/ }))
      expect(pinCard).toHaveBeenCalledWith('c1', 'done', '')
      await waitFor(() => expect(vault.openedFrom).toEqual({ cardId: 'c1', categoryId: 'done' }))
      expect(route.project).toBe('p1')
    })

    it('asks before unpinning, and warns when it is the last place', async () => {
      const unpinCard = vi.fn(async () => {})
      await setup(['todo'], { unpinCard })
      await userEvent.click(screen.getByRole('button', { name: 'Unpin "To do"' }))
      expect(confirmState.pending).toMatchObject({ title: 'Unpin from "To do"?', message: 'The card will move to the Inbox. It stays in the vault.' })
      expect(unpinCard).not.toHaveBeenCalled()
      confirmState.answer(true)
      await waitFor(() => expect(unpinCard).toHaveBeenCalledWith('c1', 'todo'))
    })

    it('goes to a place the card is pinned, and sees it from there', async () => {
      const { vault } = await setup(['todo'])
      await userEvent.click(screen.getByRole('button', { name: 'Good Egg › Apps › BRUV › To do' }))
      expect(route.project).toBe('p1')
      expect(vault.openedFrom).toEqual({ cardId: 'c1', categoryId: 'todo' })
    })
  })

  describe('seen from a category', () => {
    it('leads with that category, and folds the other pins away', async () => {
      await setup(['todo', 'done'], {}, 'todo')
      expect(screen.getByRole('button', { name: 'To do' })).toHaveAttribute('aria-pressed', 'true')
      expect(screen.queryByRole('button', { name: 'Good Egg › Apps › BRUV › Done' })).toBeNull()
      await userEvent.click(screen.getByRole('button', { name: 'Other pins (1) ▼' }))
      expect(screen.getByRole('button', { name: 'Good Egg › Apps › BRUV › Done' })).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: 'Good Egg › Apps › BRUV › To do' })).toBeNull()
    })

    it('unpins there after asking, and pins back again from the same chip', async () => {
      const unpinCard = vi.fn(async () => {})
      const pinCard = vi.fn(async () => {})
      const { vault, stored, refresh } = await setup(['todo', 'done'], { unpinCard, pinCard }, 'todo')
      await userEvent.click(screen.getByRole('button', { name: 'To do' }))
      expect(confirmState.pending?.title).toBe('Unpin from "To do"?')
      stored({ category_ids: ['done'] })
      confirmState.answer(true)
      await waitFor(() => expect(vault.card?.category_ids).toEqual(['done']))
      await refresh()
      const chip = await screen.findByRole('button', { name: 'To do', pressed: false })
      expect(chip).toHaveAttribute('title', 'Pin to... "To do"')
      expect(screen.queryByRole('button', { name: 'Move from To do to another category' })).toBeNull()
      await userEvent.click(chip)
      expect(pinCard).toHaveBeenCalledWith('c1', 'todo', '')
    })

    it('moves the card from there, and sees it from where it went', async () => {
      const moveCard = vi.fn(async () => {})
      const { vault } = await setup(['todo'], { moveCard }, 'todo')
      await userEvent.click(screen.getByRole('button', { name: 'Move from To do to another category' }))
      await userEvent.click(screen.getByRole('button', { name: /Done/ }))
      expect(moveCard).toHaveBeenCalledWith('c1', 'todo', 'done', '')
      await waitFor(() => expect(vault.openedFrom).toEqual({ cardId: 'c1', categoryId: 'done' }))
      expect(route.project).toBe('p1')
      expect(route.card).toBe('c1')
    })

    it('pins the card somewhere more without leaving where it is seen from', async () => {
      const pinCard = vi.fn(async () => {})
      const { vault } = await setup(['todo'], { pinCard }, 'todo')
      await userEvent.click(screen.getByRole('button', { name: 'Other pins (0) ▼' }))
      await userEvent.click(screen.getByRole('button', { name: '+ Pin to another category' }))
      await userEvent.click(screen.getByRole('button', { name: /Done/ }))
      expect(pinCard).toHaveBeenCalledWith('c1', 'done', '')
      expect(vault.openedFrom).toEqual({ cardId: 'c1', categoryId: 'todo' })
    })
  })
})
