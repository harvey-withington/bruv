import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { card, cardTypes, openVault, tree } from './cardFixtures'
import CardTypePicker from './CardTypePicker.svelte'

async function setup(detail: Parameters<typeof openVault>[0] = {}) {
  const applyCardType = vi.fn(async (_id: string, type: string) => card({ type }))
  const { vault } = await openVault(detail, { applyCardType })
  render(CardTypePicker, { vault, detail: vault.card! })
  return { vault, applyCardType }
}

describe('CardTypePicker', () => {
  it('shows the card type by its label, as the badge that changes it', async () => {
    await setup()
    expect(screen.getByRole('button', { name: 'Change card type' }).parentElement).toHaveTextContent('Task')
  })

  it('offers None and every type, and applies the one picked', async () => {
    const { vault, applyCardType } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Change card type' }))
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent?.trim())).toEqual(['None', 'Task', 'Reference', 'Create card type from this card…'])
    await userEvent.click(screen.getByRole('menuitem', { name: 'Reference' }))
    expect(applyCardType).toHaveBeenCalledWith('c1', 'reference')
    await waitFor(() => expect(vault.card?.card.type).toBe('reference'))
  })

  it("opens on an older vault whose own types repeat a built-in's id, listing it once", async () => {
    const own = { id: 'task', label: 'Task', color: '#6366f1', description: 'Something to actually do.', builtin: false }
    const { vault } = await openVault({}, { listCardTypes: async () => [...cardTypes, own] })
    render(CardTypePicker, { vault, detail: vault.card! })
    await userEvent.click(screen.getByRole('button', { name: 'Change card type' }))
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent?.trim())).toEqual(['None', 'Task', 'Reference', 'Create card type from this card…'])
  })

  it('does nothing when the type picked is the one it has', async () => {
    const { applyCardType } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Change card type' }))
    await userEvent.click(screen.getByRole('menuitem', { name: 'Task' }))
    expect(applyCardType).not.toHaveBeenCalled()
  })

  it('offers only the types every category the card is pinned in takes', async () => {
    const menu = async () => {
      await userEvent.click(screen.getByRole('button', { name: 'Change card type' }))
      const items = screen.getAllByRole('menuitem').map((item) => item.textContent?.trim())
      await userEvent.keyboard('{Escape}')
      return items
    }
    // To do takes any type: every one is offered.
    await setup({ category_ids: ['todo'] })
    expect(await menu()).toEqual(['None', 'Task', 'Reference', 'Create card type from this card…'])
  })

  it('narrows to what a pinned category takes, whichever it was opened from', async () => {
    const { vault } = await setup({ category_ids: ['todo', 'done'] })
    vault.openedFrom = { cardId: 'c1', categoryId: 'todo' }
    await userEvent.click(screen.getByRole('button', { name: 'Change card type' }))
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent?.trim())).toEqual(['None', 'Task', 'Create card type from this card…'])
  })

  it('keeps the type a card has on offer where its categories agree on none', async () => {
    const project = tree.brands[0]!.streams[0]!.projects[0]!
    const library = { ...project.categories[1]!, id: 'library', name: 'Library', accepted_types: ['reference'] }
    const withLibrary = { brands: [{ ...tree.brands[0]!, streams: [{ ...tree.brands[0]!.streams[0]!, projects: [{ ...project, categories: [...project.categories, library] }] }] }] }
    const { vault } = await openVault({ category_ids: ['done', 'library'] }, { getTree: async () => withLibrary })
    render(CardTypePicker, { vault, detail: vault.card! })
    await userEvent.click(screen.getByRole('button', { name: 'Change card type' }))
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent?.trim())).toEqual(['None', 'Task', 'Create card type from this card…'])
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
    await userEvent.click(screen.getByRole('menuitem', { name: 'Create card type from this card…' }))
    expect(screen.getByRole('dialog', { name: 'Create card type from card' })).toBeTruthy()
    expect(screen.queryByRole('menu')).toBeNull()
  })
})
