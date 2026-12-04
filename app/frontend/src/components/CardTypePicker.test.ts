import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { card, openVault } from './cardFixtures'
import CardTypePicker from './CardTypePicker.svelte'

async function setup(detail: Parameters<typeof openVault>[0] = {}) {
  const applyCardType = vi.fn(async (_id: string, type: string) => card({ type }))
  const { vault } = await openVault(detail, { applyCardType })
  render(CardTypePicker, { vault, detail: vault.card! })
  return { vault, applyCardType }
}

describe('CardTypePicker', () => {
  it('shows the card type by its label', async () => {
    await setup()
    expect(screen.getByRole('button', { name: 'Change card type' })).toHaveTextContent('Task')
  })

  it('offers None and every type, and applies the one picked', async () => {
    const { vault, applyCardType } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Change card type' }))
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent?.trim())).toEqual(['None', 'Task', 'Reference', 'New type from this card…'])
    await userEvent.click(screen.getByRole('menuitem', { name: 'Reference' }))
    expect(applyCardType).toHaveBeenCalledWith('c1', 'reference')
    await waitFor(() => expect(vault.card?.card.type).toBe('reference'))
  })

  it('does nothing when the type picked is the one it has', async () => {
    const { applyCardType } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Change card type' }))
    await userEvent.click(screen.getByRole('menuitem', { name: 'Task' }))
    expect(applyCardType).not.toHaveBeenCalled()
  })

  it('offers only the types its categories take', async () => {
    await setup({ category_ids: ['todo', 'done'] })
    await userEvent.click(screen.getByRole('button', { name: 'Change card type' }))
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent?.trim())).toEqual(['None', 'Task', 'New type from this card…'])
  })

  it('re-applies the type a card has, and has nothing to re-apply without one', async () => {
    const { applyCardType } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Re-apply the type' }))
    expect(applyCardType).toHaveBeenCalledWith('c1', 'task')
  })

  it('has nothing to re-apply on a card with no type', async () => {
    await setup({ card: card({ type: '' }) })
    expect(screen.queryByRole('button', { name: 'Re-apply the type' })).toBeNull()
  })

  it('offers to make a new type of the card', async () => {
    await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Change card type' }))
    await userEvent.click(screen.getByRole('menuitem', { name: 'New type from this card…' }))
    expect(screen.getByRole('dialog', { name: 'New type from this card' })).toBeTruthy()
    expect(screen.queryByRole('menu')).toBeNull()
  })
})
