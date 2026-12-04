// Edits to the open card: shown at once, saved one at a time.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Block, Card, CardEdit, RepoApi } from './api/contract.gen'
import { mockBackend } from './api/mock'
import { toasts } from './toast.svelte'
import { VaultStore, withEdit } from './vault.svelte'

const NOW = '2027-01-01T00:00:00Z'
const text = (id: string, value: string): Block => ({ id, type: 'text', label: id, value })
const card = (patch: Partial<Card> = {}): Card => ({ id: 'c1', type: 'task', title: 'Plan', created_at: NOW, updated_at: NOW, context_level: 'project', due_date: null, tags: [], blocks: [text('a', 'one')], ...patch })
const summary = { id: 'c1', type: 'task', title: 'Plan', tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: NOW }

/** A vault whose saves wait to be let through, one by one. */
async function open(repo: Partial<RepoApi> = {}) {
  const gates: { edit: CardEdit; finish: (card: Card) => void; fail: (error: Error) => void }[] = []
  const updateCard: RepoApi['updateCard'] = (_id, edit) => new Promise((finish, fail) => gates.push({ edit, finish, fail }))
  const backend = mockBackend({ repo: { getCard: async () => ({ card: card(), category_ids: [] }), updateCard, ...repo } })
  const vault = new VaultStore('r1', backend.repo('r1'))
  await vault.openCard('c1')
  return { vault, gates, backend }
}

beforeEach(() => (toasts.items = []))

describe('withEdit', () => {
  it('applies the fields an edit carries and leaves the rest', () => {
    const next = withEdit(card({ due_date: '2027-02-01' }), { title: 'New', due_date: '', tags: ['x'] })
    expect(next).toMatchObject({ title: 'New', due_date: null, tags: ['x'], blocks: [text('a', 'one')] })
  })
})

describe('editing the open card', () => {
  it('shows a change at once and takes the saved card when it comes back', async () => {
    const { vault, gates } = await open()
    const saving = vault.editCard({ title: 'Plan B' })
    expect(vault.card?.card.title).toBe('Plan B')
    gates[0]!.finish(card({ title: 'Plan B', rev: 7 }))
    expect(await saving).toBe(true)
    expect(vault.card?.card.rev).toBe(7)
  })

  it('sends one save at a time, merging what waits', async () => {
    const { vault, gates } = await open()
    void vault.editCard({ title: 'B' })
    void vault.editBlocks(() => [text('a', 'two')])
    const last = vault.editBlocks(() => [text('a', 'three')])
    expect(gates.map((gate) => gate.edit)).toEqual([{ title: 'B' }])

    gates[0]!.finish(card({ title: 'B' })) // an answer older than what is on show: not taken
    await vi.waitFor(() => expect(gates).toHaveLength(2))
    expect(gates[1]!.edit).toEqual({ blocks: [text('a', 'three')] })
    expect(vault.card?.card.blocks[0]!.value).toBe('three')

    gates[1]!.finish(card({ title: 'B', blocks: [text('a', 'three')] }))
    expect(await last).toBe(true)
  })

  it('saves nothing when a block change changes nothing', async () => {
    const { vault, gates } = await open()
    expect(await vault.editBlocks((blocks) => blocks)).toBe(true)
    expect(gates).toHaveLength(0)
  })

  it('ignores the echo of its own save while a newer edit waits', async () => {
    const { vault, gates, backend } = await open()
    void vault.editCard({ title: 'B' })
    backend.feed.emit('card.updated', { card: card({ title: 'stale' }), summary })
    expect(vault.card?.card.title).toBe('B')
    gates[0]!.finish(card({ title: 'B' }))
    await vault.cardSettled()
    backend.feed.emit('card.updated', { card: card({ title: 'From elsewhere' }), summary })
    expect(vault.card?.card.title).toBe('From elsewhere')
  })

  it('tells the user when a save fails, and shows the card as the vault has it', async () => {
    const { vault, gates } = await open()
    const saving = vault.editCard({ title: 'Lost' })
    gates[0]!.fail(new Error('disk full'))
    expect(await saving).toBe(false)
    expect(toasts.items.at(-1)).toMatchObject({ kind: 'error', message: "Couldn't save that: disk full" })
    await vi.waitFor(() => expect(vault.card?.card.title).toBe('Plan'))
  })

  it('waits for saves to settle', async () => {
    const { vault, gates } = await open()
    void vault.editCard({ title: 'B' })
    let settled = false
    void vault.cardSettled().then(() => (settled = true))
    await Promise.resolve()
    expect(settled).toBe(false)
    gates[0]!.finish(card({ title: 'B' }))
    await vi.waitFor(() => expect(settled).toBe(true))
  })
})
