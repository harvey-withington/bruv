import { describe, expect, it, vi } from 'vitest'
import type { CardSummary } from './api/contract.gen'
import { UnfiledCards } from './unfiled.svelte'

const card = (id: string): CardSummary => ({ id, type: '', title: id, tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: '' })

describe('UnfiledCards', () => {
  it('reads the cards', async () => {
    const unfiled = new UnfiledCards(async () => [card('a')])
    expect(unfiled.state).toBe('idle')
    await unfiled.refresh()
    expect(unfiled.state).toBe('ready')
    expect(unfiled.cards.map((item) => item.id)).toEqual(['a'])
  })

  it('folds refreshes asked for mid-read into one more read', async () => {
    let release: (cards: CardSummary[]) => void = () => {}
    const read = vi.fn<() => Promise<CardSummary[]>>(() => new Promise((resolve) => (release = resolve)))
    const unfiled = new UnfiledCards(read)
    const first = unfiled.refresh()
    void unfiled.refresh()
    void unfiled.refresh()
    release([card('a')])
    await vi.waitFor(() => expect(read).toHaveBeenCalledTimes(2))
    release([card('a'), card('b')])
    await first
    expect(read).toHaveBeenCalledTimes(2)
    expect(unfiled.cards).toHaveLength(2)
  })

  it('says when the read failed, keeps what it had, and recovers', async () => {
    const read = vi.fn<() => Promise<CardSummary[]>>().mockResolvedValueOnce([card('a')]).mockRejectedValueOnce(new Error('offline')).mockResolvedValue([])
    const unfiled = new UnfiledCards(read)
    await unfiled.refresh()
    await unfiled.refresh()
    expect(unfiled.state).toBe('error')
    expect(unfiled.error).toBe('offline')
    expect(unfiled.cards).toHaveLength(1)
    await unfiled.refresh()
    expect(unfiled.state).toBe('ready')
  })
})
