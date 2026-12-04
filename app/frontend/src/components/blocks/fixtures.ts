// What the block tests share: a block of a type, and a vault with a card
// open on it.
import { vi } from 'vitest'
import type { Block, Card, CardDetail, RepoApi } from '../../lib/api/contract.gen'
import { mockBackend } from '../../lib/api/mock'
import { VaultStore } from '../../lib/vault.svelte'

const NOW = '2027-01-01T00:00:00Z'

export function block(type: string, value: unknown, patch: Partial<Block> = {}): Block {
  return { id: `blk-${type}`, type, label: type, value, ...patch }
}

export function card(blocks: Block[]): Card {
  return { id: 'c1', type: 'task', title: 'Plan the launch', created_at: NOW, updated_at: NOW, context_level: 'project', due_date: null, tags: [], blocks }
}

/** A vault with the card open; `updateCard` answers with the card as edited. */
export async function openCard(blocks: Block[], repo: Partial<RepoApi> = {}) {
  let current = card(blocks)
  const updateCard = vi.fn<RepoApi['updateCard']>(async (_id, edit) => {
    current = { ...current, ...(edit.blocks ? { blocks: edit.blocks } : {}) }
    return current
  })
  const detail: CardDetail = { card: current, category_ids: ['todo'] }
  const vault = new VaultStore('r1', mockBackend({ repo: { getCard: async () => detail, updateCard, ...repo } }).repo('r1'))
  await vault.openCard('c1')
  /** The blocks as last sent to be saved. */
  const saved = (): Block[] => updateCard.mock.lastCall?.[1].blocks ?? []
  return { vault, updateCard, saved }
}
