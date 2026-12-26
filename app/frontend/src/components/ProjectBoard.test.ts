import { cleanup, render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend, type Stubs } from '../lib/api/mock'
import type { CategoryView, ProjectView } from '../lib/api/contract.gen'
import { boardFilter } from '../lib/boardFilter.svelte'
import { confirmState } from '../lib/confirm.svelte'
import * as download from '../lib/download'
import { VaultStore } from '../lib/vault.svelte'
import { viewport } from '../lib/viewport.svelte'
import ProjectBoard from './ProjectBoard.svelte'

const NOW = '2027-01-01T00:00:00Z'
const card = (id: string, type = 'note') => ({ id, type, title: `Card ${id}`, tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: NOW })
const category = (id: string, name: string, cards: string[], accepted?: string[]): CategoryView => ({ id, project_id: 'p1', name, slug: id, position: 0, created_at: NOW, updated_at: NOW, accepted_types: accepted, cards: cards.map((c) => card(c)) })
const view = (categories: CategoryView[]): ProjectView => ({ project: { id: 'p1', stream_id: 's1', brand_id: 'b1', name: 'BRUV', slug: 'bruv', position: 0, created_at: NOW, updated_at: NOW }, categories, tags: [] })

async function setup(repo: Stubs['repo'], project: string | null = 'p1') {
  const vault = new VaultStore('r1', mockBackend({ repo }).repo('r1'))
  await vault.showProject(project)
  const onopencard = vi.fn()
  render(ProjectBoard, { vault, onopencard })
  return { vault, onopencard }
}

beforeEach(() => {
  confirmState.answer(false)
  boardFilter.reset()
  localStorage.clear()
})
afterEach(() => (viewport.layout = 'wide'))

describe('ProjectBoard', () => {
  it('asks for a project when none is on show', async () => {
    await setup({}, null)
    expect(screen.getByText('Pick a project on the left, or add one.')).toBeInTheDocument()
  })

  it('shows a failed load as a failure, never as an empty board', async () => {
    const getProjectView = vi.fn().mockRejectedValueOnce(new Error('disk on fire')).mockResolvedValue(view([category('todo', 'To do', [])]))
    await setup({ getProjectView })
    expect(screen.getByRole('alert')).toHaveTextContent('disk on fire')
    expect(screen.queryByRole('button', { name: /Add/ })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('region', { name: 'To do' })).toBeInTheDocument()
  })

  it('shows each category with its cards, and opens a card', async () => {
    const { onopencard } = await setup({ getProjectView: async () => view([category('todo', 'To do', ['a']), category('done', 'Done', [])]) })
    expect(screen.getAllByRole('region').map((region) => region.getAttribute('aria-label'))).toEqual(['To do', 'Done'])
    await userEvent.click(screen.getByRole('button', { name: /Card a/ }))
    expect(onopencard).toHaveBeenCalledWith('a')
  })

  it('remembers the column a card was opened from', async () => {
    const { vault } = await setup({ getProjectView: async () => view([category('todo', 'To do', ['a']), category('done', 'Done', ['a'])]) })
    await userEvent.click(within(screen.getByRole('region', { name: 'Done' })).getByRole('button', { name: /Card a/ }))
    expect(vault.openedFrom).toEqual({ cardId: 'a', categoryId: 'done' })
  })

  it('adds a category and goes straight into naming it; Escape throws it away', async () => {
    let categories = [category('todo', 'New Category', [])]
    const createCategory = vi.fn(async (_project: string, name: string) => {
      categories = [...categories, category('c2', name, [])]
      return categories[1]!
    })
    const deleteCategory = vi.fn(async () => {})
    await setup({ getProjectView: async () => view(categories), createCategory, deleteCategory })

    await userEvent.click(screen.getByRole('button', { name: '+ Add another category' }))
    expect(createCategory).toHaveBeenCalledWith('p1', 'New Category 2')
    expect(await screen.findByLabelText('Category name')).toHaveValue('New Category 2')
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(deleteCategory).toHaveBeenCalledWith('c2', {}))
  })

  it('keeps a category just added when its name is left as it is', async () => {
    let categories = [category('todo', 'New Category', [])]
    const createCategory = vi.fn(async (_project: string, name: string) => {
      categories = [...categories, category('c2', name, [])]
      return categories[1]!
    })
    const deleteCategory = vi.fn(async () => {})
    await setup({ getProjectView: async () => view(categories), createCategory, deleteCategory })

    await userEvent.click(screen.getByRole('button', { name: '+ Add another category' }))
    expect(createCategory).toHaveBeenCalledWith('p1', 'New Category 2')
    expect(await screen.findByLabelText('Category name')).toHaveValue('New Category 2')
    await userEvent.keyboard('{Enter}')
    expect(screen.queryByLabelText('Category name')).not.toBeInTheDocument()
    expect(deleteCategory).not.toHaveBeenCalled()
  })

  it('renames a category and saves its description', async () => {
    const updateCategory = vi.fn(async () => category('todo', 'x', []))
    await setup({ getProjectView: async () => view([category('todo', 'To do', [])]), updateCategory })
    await userEvent.click(screen.getByRole('button', { name: 'To do' }))
    await userEvent.keyboard('Next{Enter}')
    expect(updateCategory).toHaveBeenCalledWith('todo', { name: 'Next' })
    await userEvent.click(screen.getByRole('button', { name: 'Description' }))
    await userEvent.keyboard('Soon{Enter}')
    expect(updateCategory).toHaveBeenCalledWith('todo', { description: 'Soon' })
  })

  it('asks before deleting an empty category', async () => {
    const deleteCategory = vi.fn(async () => {})
    await setup({ getProjectView: async () => view([category('todo', 'To do', []), category('done', 'Done', ['a'])]), deleteCategory })
    await userEvent.click(screen.getAllByRole('button', { name: 'Delete this category' })[0]!)
    expect(confirmState.pending?.message).toContain('no cards')
    expect(deleteCategory).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(deleteCategory).toHaveBeenCalledWith('todo', {}))
  })

  it('will not delete the only category of a project', async () => {
    await setup({ getProjectView: async () => view([category('todo', 'To do', [])]) })
    expect(screen.getByRole('button', { name: 'Delete this category' })).toBeDisabled()
  })

  it('asks what becomes of the cards before deleting a category that has some', async () => {
    const deleteCategory = vi.fn(async () => {})
    await setup({ getProjectView: async () => view([category('todo', 'To do', ['a', 'b']), category('done', 'Done', [])]), deleteCategory })
    await userEvent.click(screen.getAllByRole('button', { name: 'Delete this category' })[0]!)
    expect(confirmState.pending).toBeNull()
    await userEvent.selectOptions(screen.getByLabelText('Move Cards To', { selector: 'select' }), 'Done')
    await userEvent.click(screen.getByRole('button', { name: 'Move & Delete' }))
    expect(deleteCategory).toHaveBeenCalledWith('todo', { move_to_category_id: 'done' })
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull())
  })

  it('adds a card of the only type the category takes, and opens it to be named', async () => {
    const createCard = vi.fn(async () => ({ id: 'new' }) as never)
    const { vault, onopencard } = await setup({ getProjectView: async () => view([category('todo', 'To do', [], ['task'])]), createCard })
    await userEvent.click(screen.getByRole('button', { name: '+ Add a card' }))
    expect(createCard).toHaveBeenCalledWith({ title: 'New Card', category_id: 'todo', type: 'task' })
    await waitFor(() => expect(onopencard).toHaveBeenCalledWith('new'))
    expect(vault.freshCardId).toBe('new')
  })

  it('stacks the categories on a phone and lets each fold', async () => {
    viewport.layout = 'phone'
    await setup({ getProjectView: async () => view([category('todo', 'To do', ['a'])]) })
    await userEvent.click(screen.getByRole('button', { name: 'Hide the cards' }))
    expect(screen.queryByRole('button', { name: /Card a/ })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Show the cards' }))
    expect(screen.getByRole('button', { name: /Card a/ })).toBeInTheDocument()
  })

  it('folds a category to a strip where they are side by side, and remembers it on the device', async () => {
    const repo = { getProjectView: async () => view([category('todo', 'To do', ['a']), category('done', 'Done', ['b'])]) }
    await setup(repo)
    await userEvent.click(within(screen.getByRole('region', { name: 'To do' })).getByRole('button', { name: 'Hide the cards' }))
    expect(screen.queryByText('Card a')).toBeNull()
    expect(screen.getByRole('region', { name: 'To do' })).toHaveTextContent('1')
    cleanup()
    await setup(repo)
    expect(screen.queryByText('Card a')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Show the cards' }))
    expect(screen.getByText('Card a')).toBeInTheDocument()
    expect(screen.getByText('Card b')).toBeInTheDocument()
  })

  it('opens one category at a time when asked to', async () => {
    await setup({ getProjectView: async () => view([category('todo', 'To do', ['a']), category('done', 'Done', ['b'])]) })
    await userEvent.click(screen.getByRole('button', { name: 'One open at a time' }))
    expect(screen.getByText('Card a')).toBeInTheDocument()
    expect(screen.queryByText('Card b')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Show the cards' }))
    expect(screen.queryByText('Card a')).toBeNull()
    expect(screen.getByText('Card b')).toBeInTheDocument()
  })

  it('opens folded categories while the search is on, so what it finds is in sight', async () => {
    await setup({ getProjectView: async () => view([category('todo', 'To do', ['a']), category('done', 'Done', ['b'])]) })
    await userEvent.click(screen.getByRole('button', { name: 'Collapse all' }))
    expect(screen.queryByText('Card a')).toBeNull()
    boardFilter.query = 'card a'
    expect(await screen.findByText('Card a')).toBeInTheDocument()
  })

  it('shows only the cards the search leaves, with how many of each category', async () => {
    await setup({ getProjectView: async () => view([category('todo', 'To do', ['a', 'b']), category('done', 'Done', ['c'])]) })
    boardFilter.query = 'card a'
    await waitFor(() => expect(screen.queryByText('Card b')).toBeNull())
    expect(screen.getByText('Card a')).toBeInTheDocument()
    expect(screen.getByText('1 of 2')).toBeInTheDocument()
    expect(screen.getByText('0 of 1')).toBeInTheDocument()
  })

  it('imports a card file into a category and opens the card it made', async () => {
    vi.spyOn(download, 'pickTextFile').mockResolvedValue(JSON.stringify({ format: 'bruv-card', version: 1, card: { title: 'Theirs', type: '' } }))
    const createCard = vi.fn(async () => ({ ...card('new'), created_at: NOW, context_level: 'project' as const, blocks: [] }))
    const updateCard = vi.fn(async () => ({ ...card('new'), created_at: NOW, context_level: 'project' as const, blocks: [] }))
    const { onopencard } = await setup({ getProjectView: async () => view([category('todo', 'To do', []), category('done', 'Done', [])]), createCard, updateCard })
    await userEvent.click(screen.getAllByRole('button', { name: 'Import a card from a BRUV or Trello card file' })[1]!)
    await waitFor(() => expect(onopencard).toHaveBeenCalledWith('new'))
    expect(createCard).toHaveBeenCalledWith({ title: 'Theirs', type: undefined, category_id: 'done' })
  })

  it('has the server make a card of a Trello card file, and opens it', async () => {
    const trello = JSON.stringify({ id: 'a', idBoard: 'b', idList: 'c', name: 'From Trello' })
    vi.spyOn(download, 'pickTextFile').mockResolvedValue(trello)
    const createCardFromTrello = vi.fn(async () => ({ card: { ...card('trello'), created_at: NOW, context_level: 'project' as const, blocks: [] }, comments: 0, linked_attachments: [] }))
    const { onopencard } = await setup({ getProjectView: async () => view([category('todo', 'To do', [])]), createCardFromTrello })
    await userEvent.click(screen.getByRole('button', { name: 'Import a card from a BRUV or Trello card file' }))
    await waitFor(() => expect(onopencard).toHaveBeenCalledWith('trello'))
    expect(createCardFromTrello).toHaveBeenCalledExactlyOnceWith('todo', { json: trello })
  })

  it('asks what a card should be when the category does not take its type, and makes nothing on Cancel', async () => {
    vi.spyOn(download, 'pickTextFile').mockResolvedValue(JSON.stringify({ format: 'bruv-card', version: 1, card: { title: 'Theirs', type: 'recipe' } }))
    const createCard = vi.fn()
    const { onopencard } = await setup({ getProjectView: async () => view([category('todo', 'To do', [])]), createCard })
    await userEvent.click(screen.getByRole('button', { name: 'Import a card from a BRUV or Trello card file' }))
    expect(await screen.findByRole('dialog', { name: 'Import card' })).toHaveTextContent('This vault has no "recipe" card type.')
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    expect(createCard).not.toHaveBeenCalled()
    expect(onopencard).not.toHaveBeenCalled()
  })

  it('saves the card types a category takes', async () => {
    const updateCategory = vi.fn(async () => category('todo', 'To do', []))
    const { vault } = await setup({ getProjectView: async () => view([category('todo', 'To do', [])]), updateCategory, listCardTypes: async () => [{ id: 'task', label: 'Task', color: '', description: '', builtin: true }], listCardTemplates: async () => [], getTagColors: async () => ({}) })
    await vault.loadCatalog()
    await userEvent.click(screen.getByRole('button', { name: 'Accepted card types' }))
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Task' }))
    expect(updateCategory).toHaveBeenCalledWith('todo', { accepted_types: ['task'] })
  })
})
