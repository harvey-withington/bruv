import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CategoryView } from '../lib/api/contract.gen'
import CategoryColumn from './CategoryColumn.svelte'

const NOW = '2027-01-01T00:00:00Z'
const card = (id: string) => ({ id, type: 'note', title: `Card ${id}`, tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: NOW })
const category: CategoryView = { id: 'todo', project_id: 'p1', name: 'To do', slug: 'to-do', position: 0, created_at: NOW, updated_at: NOW, cards: [card('a'), card('b')] }

function setup(props: Record<string, unknown> = {}) {
  const handlers = {
    accepts: () => true,
    onrename: vi.fn(), oncancelrename: vi.fn(), onstartrename: vi.fn(), ondescribe: vi.fn(),
    onaccept: vi.fn(), onicon: vi.fn(), ondelete: vi.fn(), onimport: vi.fn(), onaddcard: vi.fn(), onopencard: vi.fn(), ondropcard: vi.fn(), ontogglefold: vi.fn(),
  }
  render(CategoryColumn, { category, ...handlers, ...props })
  return handlers
}

describe('CategoryColumn', () => {
  it('shows its name, how many cards it holds, and the cards in order', () => {
    setup()
    const column = screen.getByRole('region', { name: 'To do' })
    expect(within(column).getByTitle('Cards: 2')).toHaveTextContent('2')
    expect(within(column).getAllByRole('button', { name: /Card / }).map((tile) => tile.textContent?.includes('Card a'))).toEqual([true, false])
  })

  it('starts a rename from the name, and shows the editor while renaming', async () => {
    const { onstartrename } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'To do' }))
    expect(onstartrename).toHaveBeenCalledTimes(1)
  })

  it('commits a rename', async () => {
    const { onrename } = setup({ renaming: true })
    await userEvent.keyboard('Next up{Enter}')
    expect(onrename).toHaveBeenCalledWith('Next up')
  })

  it('edits the description in place, and offers a placeholder when there is none', async () => {
    const { ondescribe } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Description' }))
    await userEvent.keyboard('Things to do{Enter}')
    expect(ondescribe).toHaveBeenCalledWith('Things to do')
    expect(screen.getByRole('button', { name: 'Description' })).toBeInTheDocument()
  })

  it('adds, opens and deletes through its handlers', async () => {
    const { onaddcard, onopencard, ondelete } = setup()
    await userEvent.click(screen.getByRole('button', { name: '+ Add a card' }))
    await userEvent.click(screen.getByRole('button', { name: /Card b/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Delete this category' }))
    expect(onaddcard).toHaveBeenCalledTimes(1)
    expect(onopencard).toHaveBeenCalledWith('b')
    expect(ondelete).toHaveBeenCalledTimes(1)
  })

  it('folds its cards away where columns fold', async () => {
    const { ontogglefold } = setup({ folded: true })
    expect(screen.queryByRole('button', { name: /Card a/ })).toBeNull()
    expect(screen.queryByRole('button', { name: '+ Add a card' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Show the cards' }))
    expect(ontogglefold).toHaveBeenCalledTimes(1)
  })

  it('has no fold control where columns do not fold', () => {
    setup()
    expect(screen.queryByRole('button', { name: 'Hide the cards' })).toBeNull()
  })

  it('offers its icon, and says how many of its cards a search left', async () => {
    const { onicon } = setup({ total: 5 })
    await userEvent.click(screen.getByRole('button', { name: 'Pick icon' }))
    expect(onicon).toHaveBeenCalled()
    expect(screen.getByText('2 of 5')).toBeInTheDocument()
  })

  it('offers to import a card from a file, and is busy while one is', async () => {
    const { onimport } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Import a card from a BRUV or Trello card file' }))
    expect(onimport).toHaveBeenCalledTimes(1)
  })

  it('shows that a card is being imported, and takes no second one meanwhile', () => {
    setup({ importing: true })
    const button = screen.getByRole('button', { name: 'Importing card…' })
    expect(button).toBeDisabled()
    expect(button).toHaveAttribute('title', 'Importing card…')
  })

  it('hands on a change to the card types it takes', async () => {
    const { onaccept } = setup({ cardTypes: [{ id: 'task', label: 'Task', color: '', description: '', builtin: true }] })
    await userEvent.click(screen.getByRole('button', { name: 'Accepted card types' }))
    await userEvent.click(screen.getByRole('checkbox', { name: 'Task' }))
    expect(onaccept).toHaveBeenCalledWith(['task'])
  })

  it('keeps the delete of a project’s only category out of reach, and says why', () => {
    setup({ last: true })
    const remove = screen.getByRole('button', { name: 'Delete this category' })
    expect(remove).toBeDisabled()
    expect(remove).toHaveAttribute('title', 'A project needs at least one category')
  })
})
