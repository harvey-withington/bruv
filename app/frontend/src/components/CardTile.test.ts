import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CardSummary } from '../lib/api/contract.gen'
import CardTile from './CardTile.svelte'

const card: CardSummary = {
  id: 'c1', type: 'task', title: 'Write the tests', tags: [], project_tag_ids: [], due_date: null,
  has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: '2027-01-01T00:00:00Z',
}

describe('CardTile', () => {
  it('shows the type and title, and opens on click', async () => {
    const onopen = vi.fn()
    render(CardTile, { card, categoryId: 'todo', onopen })
    expect(screen.getByText('task')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /Write the tests/ }))
    expect(onopen).toHaveBeenCalledTimes(1)
  })

  it('says so when the card has no type', () => {
    render(CardTile, { card: { ...card, type: '' }, categoryId: 'todo', onopen: vi.fn() })
    expect(screen.getByText('None')).toBeInTheDocument()
  })

  it('shows the due date and checklist progress only when there are any', () => {
    const { unmount } = render(CardTile, { card, categoryId: 'todo', onopen: vi.fn() })
    expect(screen.queryByText(/\d+\/\d+/)).toBeNull()
    unmount()

    render(CardTile, { card: { ...card, due_date: '2027-03-04T00:00:00Z', checklist_done: 2, checklist_total: 2 }, categoryId: 'todo', onopen: vi.fn() })
    expect(screen.getByText('2027-03-04')).toBeInTheDocument()
    expect(screen.getByText('✓ 2/2')).toHaveClass('done')
  })

  it('shows three tags and counts the rest, project tags first and in their colour', () => {
    const tags = [{ id: 't1', name: 'Urgent', color: 'rgb(200, 0, 0)' }]
    render(CardTile, { card: { ...card, project_tag_ids: ['t1', 'gone'], tags: ['a', 'b', 'c'] }, categoryId: 'todo', tags, onopen: vi.fn() })
    expect(screen.getByText('Urgent').parentElement).toHaveClass('colored')
    expect(screen.getByText('a')).toBeInTheDocument()
    expect(screen.getByText('b')).toBeInTheDocument()
    expect(screen.queryByText('c')).toBeNull()
    expect(screen.getByText('+1')).toBeInTheDocument()
  })

  it('shows a tag once when the card names it both by id and by name, as a Trello import does', () => {
    const tags = [{ id: 't1', name: 'Urgent', color: 'rgb(200, 0, 0)' }]
    render(CardTile, { card: { ...card, project_tag_ids: ['t1'], tags: ['urgent', 'later'] }, categoryId: 'todo', tags, onopen: vi.fn() })
    expect(screen.getAllByText(/^urgent$/i)).toHaveLength(1)
    expect(screen.getByText('later')).toBeInTheDocument()
  })

  it('colours a tag by the project tag of its name, or by what the vault remembers', () => {
    const tags = [{ id: 't1', name: 'Bug', color: 'rgb(200, 0, 0)' }]
    render(CardTile, { card: { ...card, tags: ['bug', 'later', 'plain'] }, categoryId: 'todo', tags, tagColors: { Later: 'rgb(0, 0, 200)' }, onopen: vi.fn() })
    expect(screen.getByText('bug').parentElement).toHaveClass('colored')
    expect(screen.getByText('later').parentElement).toHaveClass('colored')
    expect(screen.getByText('plain').parentElement).not.toHaveClass('colored')
  })

  it('shows the type by its label, in its colour', () => {
    const type = { id: 'task', label: 'Task', color: 'rgb(0, 120, 0)', description: '', builtin: true }
    render(CardTile, { card, categoryId: 'todo', type, onopen: vi.fn() })
    expect(screen.getByText('Task')).toHaveClass('colored')
  })

  it('carries what a drag needs', () => {
    render(CardTile, { card, categoryId: 'todo', onopen: vi.fn() })
    expect(screen.getByRole('button').dataset).toMatchObject({ dragKind: 'card', dragId: 'c1' })
  })
})
