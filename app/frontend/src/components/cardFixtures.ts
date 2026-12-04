// What the card dialog's tests share: a vault with one project, two
// categories and a card open.
import { vi } from 'vitest'
import type { Card, CardDetail, CardTypeInfo, Comment, RepoApi, Tree } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { VaultStore } from '../lib/vault.svelte'

export const NOW = '2027-01-01T00:00:00Z'
const node = (id: string, name: string) => ({ id, name, slug: id, position: 0, created_at: NOW, updated_at: NOW })

export const tree: Tree = {
  brands: [
    {
      ...node('b1', 'Good Egg'),
      streams: [
        {
          ...node('s1', 'Apps'),
          brand_id: 'b1',
          projects: [
            {
              ...node('p1', 'BRUV'),
              stream_id: 's1',
              brand_id: 'b1',
              categories: [
                { ...node('todo', 'To do'), project_id: 'p1' },
                { ...node('done', 'Done'), project_id: 'p1', accepted_types: ['task'] },
              ],
            },
          ],
        },
      ],
    },
  ],
}

export const cardTypes: CardTypeInfo[] = [
  { id: 'task', label: 'Task', color: 'green', description: 'Something to do', builtin: true },
  { id: 'reference', label: 'Reference', color: 'navy', description: '', builtin: true },
]

export const card = (patch: Partial<Card> = {}): Card => ({ id: 'c1', type: 'task', title: 'Buy eggs', description: '', created_at: '2026-12-25T10:00:00Z', updated_at: NOW, context_level: 'project', due_date: null, tags: [], blocks: [], ...patch })

export const comment = (id: string, text: string, patch: Partial<Comment> = {}): Comment => ({ id, author: 'You', text, created_at: NOW, updated_at: NOW, ...patch })

/** A vault with the tree and card types loaded and the card open. */
export async function openVault(detail: Partial<CardDetail> = {}, repo: Partial<RepoApi> = {}) {
  let current: CardDetail = { card: card(), category_ids: ['todo'], ...detail }
  const getCard = vi.fn(async () => current)
  const backend = mockBackend({
    repo: { getTree: async () => tree, listCardTypes: async () => cardTypes, listCardTemplates: async () => [], getTagColors: async () => ({}), listCardComments: async () => [], getCard, ...repo },
  })
  const vault = new VaultStore('r1', backend.repo('r1'))
  await Promise.all([vault.loadTree(), vault.loadCatalog()])
  await vault.openCard('c1')
  return {
    vault,
    backend,
    getCard,
    /** Changes what the vault answers the next time the card is read. */
    stored: (next: Partial<CardDetail>) => (current = { ...current, ...next }),
  }
}
