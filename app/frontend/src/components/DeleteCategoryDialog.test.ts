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
  return { ondelete, onclose, confirm: screen.getByRole('button', { name: 'Delete' }) }
}

describe('DeleteCategoryDialog', () => {
  it('leaves the cards in the vault unless told otherwise', async () => {
    const { ondelete, confirm } = setup()
    expect(screen.getByText('"To do" has cards in it (2). What happens to them?')).toBeInTheDocument()
    await userEvent.click(confirm)
    expect(ondelete).toHaveBeenCalledWith({})
  })

  it('moves the cards to the category picked, and waits for one to be picked', async () => {
    const { ondelete, confirm } = setup()
    await userEvent.click(screen.getByRole('radio', { name: /Move them/ }))
    expect(confirm).toHaveProperty('disabled', true)
    await userEvent.selectOptions(screen.getByLabelText('Move the cards to'), 'Done')
    await userEvent.click(confirm)
    expect(ondelete).toHaveBeenCalledWith({ move_to_category_id: 'done' })
  })

  it('deletes the cards with the category when asked', async () => {
    const { ondelete, confirm } = setup()
    await userEvent.click(screen.getByRole('radio', { name: /Delete them too/ }))
    await userEvent.click(confirm)
    expect(ondelete).toHaveBeenCalledWith({ delete_cards: true })
  })

  it('keeps moving visible but off when there is nowhere to move to', () => {
    setup([])
    expect(screen.getByRole('radio', { name: /Move them/ })).toHaveProperty('disabled', true)
    expect(screen.getByText('This project has no other category.')).toBeInTheDocument()
  })

  it('cancels without deleting', async () => {
    const { ondelete, onclose } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalled()
    expect(ondelete).not.toHaveBeenCalled()
  })
})
