import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CategoryView } from '../lib/api/contract.gen'
import DeleteCategoryDialog from './DeleteCategoryDialog.svelte'

const NOW = '2027-01-01T00:00:00Z'
const card = (id: string) => ({ id, type: '', title: id, tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: NOW })
const category = (id: string, name: string, cards: string[] = []): CategoryView => ({ id, project_id: 'p1', name, slug: id, position: 0, created_at: NOW, updated_at: NOW, cards: cards.map(card) })

function setup(others: CategoryView[] = [category('done', 'Done')]) {
  const ondelete = vi.fn()
  const onclose = vi.fn()
  render(DeleteCategoryDialog, { category: category('todo', 'To do', ['a', 'b']), others, ondelete, onclose })
  return { ondelete, onclose }
}

describe('DeleteCategoryDialog', () => {
  it("asks as 1.0 did, and by default moves the cards to the Inbox (they stay in the vault)", async () => {
    const { ondelete } = setup()
    expect(screen.getByRole('alertdialog', { name: 'Delete "To do"?' })).toBeInTheDocument()
    expect(screen.getByText('This category has 2 card(s).')).toBeInTheDocument()
    expect(screen.getByLabelText('Move Cards To', { selector: 'select' })).toHaveDisplayValue('Inbox')
    await userEvent.click(screen.getByRole('button', { name: 'Move & Delete' }))
    expect(ondelete).toHaveBeenCalledWith({})
  })

  it('moves the cards to the category picked', async () => {
    const { ondelete } = setup()
    await userEvent.selectOptions(screen.getByLabelText('Move Cards To', { selector: 'select' }), 'Done')
    await userEvent.click(screen.getByRole('button', { name: 'Move & Delete' }))
    expect(ondelete).toHaveBeenCalledWith({ move_to_category_id: 'done' })
  })

  it('deletes the cards with the category once moving is unticked, saying so', async () => {
    const { ondelete } = setup()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Move Cards To' }))
    expect(screen.getByText('All 2 card(s) will be permanently deleted.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Delete All' }))
    expect(ondelete).toHaveBeenCalledWith({ delete_cards: true })
  })

  it('offers only the Inbox when there is no other category', () => {
    setup([])
    expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual(['Inbox'])
  })

  it('cancels without deleting', async () => {
    const { ondelete, onclose } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalled()
    expect(ondelete).not.toHaveBeenCalled()
  })
})
