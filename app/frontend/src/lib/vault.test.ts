import { describe, expect, it, vi } from 'vitest'
import { mockBackend, type MockBackend, type Stubs } from './api/mock'
import type { CardSummary, CategoryView, ProjectView, Tree } from './api/contract.gen'
import { DROP_END } from './reorder'
import { toasts } from './toast.svelte'
import { VaultStore } from './vault.svelte'

const NOW = '2027-01-01T00:00:00Z'

export function summary(id: string, title = id): CardSummary {
  return { id, type: 'note', title, tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: NOW }
}

export function category(id: string, cards: string[]): CategoryView {
  return { id, project_id: 'p1', name: id, slug: id, position: 0, created_at: NOW, updated_at: NOW, cards: cards.map((card) => summary(card)) }
}

export function projectView(categories: CategoryView[]): ProjectView {
  return {
    project: { id: 'p1', stream_id: 's1', brand_id: 'b1', name: 'BRUV', slug: 'bruv', position: 0, created_at: NOW, updated_at: NOW },
    categories,
    tags: [],
  }
}

export const tree: Tree = {
  brands: [
    {
      id: 'b1', name: 'Good Egg', slug: 'good-egg', position: 0, created_at: NOW, updated_at: NOW,
      streams: [
        {
          id: 's1', brand_id: 'b1', name: 'Apps', slug: 'apps', position: 0, created_at: NOW, updated_at: NOW,
          projects: [{ id: 'p1', stream_id: 's1', brand_id: 'b1', name: 'BRUV', slug: 'bruv', position: 0, created_at: NOW, updated_at: NOW, categories: [] }],
        },
      ],
    },
  ],
}

function open(repo: Stubs['repo']): { vault: VaultStore; backend: MockBackend } {
  const backend = mockBackend({ repo })
  return { vault: new VaultStore('r1', backend.repo('r1')), backend }
}

const titles = (vault: VaultStore, categoryId: string) => vault.category(categoryId)?.cards.map((card) => card.id)

describe('VaultStore', () => {
  it('loads the tree and finds a project in it', async () => {
    const { vault } = open({ getTree: async () => tree })
    await vault.loadTree()
    expect(vault.treeState).toBe('ready')
    expect(vault.path('p1')?.brand.name).toBe('Good Egg')
    expect(vault.path('nope')).toBeNull()
  })

  it('says so when the tree cannot be loaded', async () => {
    const { vault } = open({ getTree: async () => Promise.reject(new Error('disk on fire')) })
    await vault.loadTree()
    expect(vault.treeState).toBe('error')
    expect(vault.treeError).toBe('disk on fire')
  })

  it('shows a project, and an error in its place when it cannot be loaded', async () => {
    const getProjectView = vi.fn().mockResolvedValueOnce(projectView([category('todo', ['a'])])).mockRejectedValueOnce(new Error('gone'))
    const { vault } = open({ getProjectView })
    await vault.showProject('p1')
    expect(vault.viewState).toBe('ready')
    expect(titles(vault, 'todo')).toEqual(['a'])

    await vault.showProject('p2')
    expect(vault.viewState).toBe('error')
    expect(vault.view).toBeNull()
  })

  it('reloads the project on show when the feed says it changed, and only then', async () => {
    const getProjectView = vi.fn(async () => projectView([category('todo', ['a'])]))
    const { vault, backend } = open({ getProjectView, getTree: async () => tree })
    await vault.showProject('p1')

    backend.feed.emit('project.changed', { project_id: 'other' })
    expect(getProjectView).toHaveBeenCalledTimes(1)
    backend.feed.emit('project.changed', { project_id: 'p1' })
    backend.feed.emit('project.changed', { project_id: 'p1' })
    backend.feed.emit('project.changed', { project_id: 'p1' })
    await vi.waitFor(() => expect(getProjectView).toHaveBeenCalledTimes(3)) // one running, one more for all the rest
    expect(vault.viewState).toBe('ready')
  })

  it('sees the open card from the column it was opened from, else from its pin on the board', async () => {
    const card = { id: 'a', type: 'note', title: 'a', created_at: NOW, updated_at: NOW, context_level: 'project' as const, due_date: null, tags: [], blocks: [] }
    const { vault } = open({
      getProjectView: async () => projectView([category('todo', []), category('done', ['a'])]),
      getCard: async () => ({ card, category_ids: ['elsewhere', 'done'] }),
    })
    await vault.openCard('a')
    expect(vault.cardCategoryId).toBeNull() // no board on show: the Inbox
    await vault.showProject('p1')
    expect(vault.cardCategoryId).toBe('done')
    vault.openedFrom = { cardId: 'a', categoryId: 'todo' }
    expect(vault.cardCategoryId).toBe('todo')
    vault.openedFrom = { cardId: 'other', categoryId: 'todo' }
    expect(vault.cardCategoryId).toBe('done')
  })

  it('patches a tile and the open card from a card update, and drops a deleted card', async () => {
    const card = { id: 'a', type: 'note', title: 'a', created_at: NOW, updated_at: NOW, context_level: 'project' as const, due_date: null, tags: [], blocks: [] }
    const { vault, backend } = open({
      getProjectView: async () => projectView([category('todo', ['a', 'b'])]),
      getCard: async () => ({ card, category_ids: ['todo'] }),
    })
    await vault.showProject('p1')
    await vault.openCard('a')

    backend.feed.emit('card.updated', { card: { ...card, title: 'Renamed' }, summary: summary('a', 'Renamed') })
    expect(vault.category('todo')?.cards[0]?.title).toBe('Renamed')
    expect(vault.card?.card.title).toBe('Renamed')
    expect(vault.card?.category_ids).toEqual(['todo'])

    backend.feed.emit('card.deleted', { card_id: 'a' })
    expect(titles(vault, 'todo')).toEqual(['b'])
  })

  it('reloads everything when the feed resets', async () => {
    const getTree = vi.fn(async () => tree)
    const getProjectView = vi.fn(async () => projectView([]))
    const { vault, backend } = open({ getTree, getProjectView })
    await vault.showProject('p1')
    backend.feed.reset()
    await vi.waitFor(() => expect(getTree).toHaveBeenCalledTimes(1))
    expect(getProjectView).toHaveBeenCalledTimes(2)
  })

  it('moves a card at once and tells the server where', async () => {
    const moveCard = vi.fn(async () => {})
    const { vault } = open({ getProjectView: async () => projectView([category('todo', ['a', 'b', 'c']), category('done', ['d'])]), moveCard })
    await vault.showProject('p1')

    const within = vault.placeCard('c', 'todo', 'todo', 'a')
    expect(titles(vault, 'todo')).toEqual(['c', 'a', 'b'])
    await within
    expect(moveCard).toHaveBeenLastCalledWith('c', 'todo', 'todo', 'a')

    const across = vault.placeCard('a', 'todo', 'done', DROP_END)
    expect(titles(vault, 'todo')).toEqual(['c', 'b'])
    expect(titles(vault, 'done')).toEqual(['d', 'a'])
    await across
    expect(moveCard).toHaveBeenLastCalledWith('a', 'todo', 'done', '')
  })

  it('copies instead when asked, leaving the original where it was', async () => {
    const copyCard = vi.fn(async () => ({}) as never)
    const { vault } = open({ getProjectView: async () => projectView([category('todo', ['a']), category('done', [])]), copyCard })
    await vault.showProject('p1')
    await vault.placeCard('a', 'todo', 'done', DROP_END, true)
    expect(copyCard).toHaveBeenCalledWith('a', 'done', '')
    expect(titles(vault, 'todo')).toEqual(['a'])
  })

  it('shows a failed change and puts back what it showed', async () => {
    toasts.items = []
    const getProjectView = vi.fn(async () => projectView([category('todo', ['a', 'b'])]))
    const { vault } = open({ getProjectView, getTree: async () => tree, listCardTypes: async () => [], listCardTemplates: async () => [], getTagColors: async () => ({}), moveCard: async () => Promise.reject(new Error('locked')) })
    await vault.showProject('p1')

    await vault.placeCard('b', 'todo', 'todo', 'a')
    expect(toasts.items.at(-1)).toMatchObject({ kind: 'error', message: expect.stringContaining('locked') })
    await vi.waitFor(() => expect(titles(vault, 'todo')).toEqual(['a', 'b']))
  })

  it('reorders categories at once and tells the server the new order', async () => {
    const reorderCategories = vi.fn(async () => {})
    const { vault } = open({ getProjectView: async () => projectView([category('todo', []), category('doing', []), category('done', [])]), reorderCategories })
    await vault.showProject('p1')
    await vault.placeCategory('done', 'todo')
    expect(vault.view?.categories.map((c) => c.id)).toEqual(['done', 'todo', 'doing'])
    expect(reorderCategories).toHaveBeenCalledWith('p1', ['done', 'todo', 'doing'])
    await vault.placeCategory('done', 'todo') // already there: nothing to do
    expect(reorderCategories).toHaveBeenCalledTimes(1)
  })

  it('stops listening when closed', () => {
    const { vault, backend } = open({})
    expect(backend.feed.listeners).toBe(1)
    vault.close()
    expect(backend.feed.listeners).toBe(0)
  })

  it('reads the Inbox feeds only once the Inbox has asked, then keeps them current', async () => {
    const listRecentCards = vi.fn(async () => [])
    const listActivity = vi.fn(async () => [])
    const { vault, backend } = open({ listUnfiledCards: async () => [], listRecentCards, listActivity })
    backend.feed.emit('card.deleted', { card_id: 'a' })
    expect(listRecentCards).not.toHaveBeenCalled()
    await Promise.all([vault.recent.refresh(), vault.activity.refresh()])
    expect(listRecentCards).toHaveBeenCalledWith(21)
    expect(listActivity).toHaveBeenCalledWith(25)
    backend.feed.emit('project.changed', { project_id: 'p1' })
    backend.feed.emit('comments.changed', { card_id: 'a' })
    await vi.waitFor(() => expect(listActivity).toHaveBeenCalledTimes(2))
    await vi.waitFor(() => expect(listRecentCards).toHaveBeenCalledTimes(2))
  })
})
