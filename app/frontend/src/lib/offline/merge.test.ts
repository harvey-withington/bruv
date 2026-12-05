import { describe, expect, it } from 'vitest'
import { card, checklist, text } from './fixtures'
import { applyResolutions, canKeepBoth, cardEditBetween, mergeCard, sameDueDate } from './merge'

describe('mergeCard', () => {
  it('merges fields changed on different sides', () => {
    const base = card({ tags: ['blog'] })
    const mine = card({ title: 'Post (draft 2)', tags: ['blog', 'travel'] })
    const theirs = card({ due_date: '2026-11-01T00:00:00Z', tags: ['blog'], rev: 5 })
    const { card: merged, conflicts } = mergeCard(base, mine, theirs)
    expect(conflicts).toEqual([])
    expect(merged).toMatchObject({ title: 'Post (draft 2)', due_date: '2026-11-01T00:00:00Z', tags: ['blog', 'travel'], rev: 5 })
  })

  it('reports conflicting titles and keeps the server value meanwhile', () => {
    const { card: merged, conflicts } = mergeCard(card(), card({ title: 'Mine' }), card({ title: 'Theirs' }))
    expect(conflicts.map((conflict) => conflict.id)).toEqual(['title'])
    expect(merged.title).toBe('Theirs')
  })

  it('takes removals on one side and additions on the other, for tags and for the project tags', () => {
    const base = card({ tags: ['a', 'b', 'c'], labels: ['t1'] })
    const { card: merged } = mergeCard(base, card({ tags: ['a', 'c', 'mine'], labels: ['t1', 't2'] }), card({ tags: ['a', 'b', 'c', 'theirs'], labels: [] }))
    expect(merged.tags).toEqual(['a', 'c', 'theirs', 'mine'])
    expect(merged.labels).toEqual(['t2'])
  })

  it('merges blocks by id: edits, additions and an untouched deletion', () => {
    const base = card({ blocks: [text('b1', 'one'), text('b2', 'two'), text('b3', 'three')] })
    const mine = card({ blocks: [text('b1', 'one, edited'), text('b2', 'two'), text('new', 'added offline'), text('b3', 'three')] })
    const theirs = card({ blocks: [text('b1', 'one'), text('b3', 'three'), text('agent', 'status: done')] })
    const { card: merged, conflicts } = mergeCard(base, mine, theirs)
    expect(conflicts).toEqual([])
    expect(merged.blocks.map((block) => [block.id, block.value])).toEqual([
      ['b1', 'one, edited'],
      ['new', 'added offline'],
      ['b3', 'three'],
      ['agent', 'status: done'],
    ])
  })

  it('is a conflict when a block is deleted on one side and edited on the other', () => {
    const base = card({ blocks: [text('b1', 'one')] })
    const deletedHere = mergeCard(base, card({ blocks: [] }), card({ blocks: [text('b1', 'one, changed at home')] }))
    expect(deletedHere.conflicts).toEqual([{ id: 'block:b1', kind: 'block', label: 'b1', mine: null, theirs: text('b1', 'one, changed at home') }])
    expect(deletedHere.card.blocks).toHaveLength(1)
    const deletedThere = mergeCard(base, card({ blocks: [text('b1', 'edited offline')] }), card({ blocks: [] }))
    expect(deletedThere.conflicts[0]?.theirs).toBeNull()
    expect(deletedThere.card.blocks).toHaveLength(0)
  })

  it('merges text blocks line by line and checklists item by item', () => {
    const base = card({ blocks: [text('t', 'a\nb\nc'), checklist('cl', [['i1', 'pack', false], ['i2', 'book', false]])] })
    const mine = card({ blocks: [text('t', 'A\nb\nc'), checklist('cl', [['i1', 'pack', true], ['i2', 'book', false], ['i3', 'write', false]])] })
    const theirs = card({ blocks: [text('t', 'a\nb\nC'), checklist('cl', [['i1', 'pack', false], ['i2', 'book', true]])] })
    const { card: merged, conflicts } = mergeCard(base, mine, theirs)
    expect(conflicts).toEqual([])
    expect(merged.blocks[0]?.value).toBe('A\nb\nC')
    expect(merged.blocks[1]?.value).toEqual([
      { id: 'i1', text: 'pack', done: true },
      { id: 'i2', text: 'book', done: true },
      { id: 'i3', text: 'write', done: false },
    ])
  })

  it('follows a reorder made on only one side', () => {
    const base = card({ blocks: [text('a', '1'), text('b', '2'), text('c', '3')] })
    const mine = card({ blocks: [text('c', '3'), text('a', '1'), text('b', '2')] })
    const theirs = card({ blocks: [text('a', '1'), text('b', '2 changed'), text('c', '3')] })
    expect(mergeCard(base, mine, theirs).card.blocks.map((block) => block.id)).toEqual(['c', 'a', 'b'])
  })

  it('ignores the order of keys when comparing', () => {
    const base = card({ blocks: [{ id: 'b', type: 'text', label: 'L', key: '', value: 'v', meta: { min: 1, max: 2 } }] })
    const reordered = card({ blocks: [{ value: 'v', meta: { max: 2, min: 1 }, key: '', label: 'L', type: 'text', id: 'b' }] })
    expect(mergeCard(base, reordered, base).conflicts).toEqual([])
  })
})

describe('cardEditBetween', () => {
  it('carries only the parts that differ', () => {
    const from = card({ description: 'old', due_date: '2026-11-01T00:00:00Z' })
    expect(cardEditBetween(from, card({ description: 'new', due_date: '2026-11-01' }))).toEqual({ description: 'new' })
    expect(cardEditBetween(from, card({ description: 'old', due_date: null }))).toEqual({ due_date: '' })
    expect(cardEditBetween(from, card({ description: 'old', due_date: '2026-11-01T00:00:00Z', labels: ['t1'] }))).toEqual({ project_tag_ids: ['t1'] })
    expect(cardEditBetween(from, from)).toEqual({})
  })

  it('compares due dates as moments, not as text', () => {
    expect(sameDueDate('2026-11-01', '2026-11-01T00:00:00Z')).toBe(true)
    expect(sameDueDate(null, '')).toBe(true)
    expect(sameDueDate('2026-11-01', null)).toBe(false)
  })
})

describe('applyResolutions', () => {
  const base = card({ title: 'Post', description: 'intro', blocks: [text('n', 'notes'), checklist('cl', [['i1', 'pack', false]])] })
  const mine = card({ title: 'Mine', description: 'my intro', blocks: [text('n', 'my notes'), checklist('cl', [['i1', 'pack it', false]])] })
  const theirs = card({ title: 'Theirs', description: 'their intro', blocks: [text('n', 'their notes'), checklist('cl', [['i1', 'pack them', false]])], rev: 4 })
  const { card: merged, conflicts } = mergeCard(base, mine, theirs)

  it('keeps the server value where nothing, or the server, was chosen', () => {
    expect(conflicts.map((conflict) => conflict.id)).toEqual(['title', 'description', 'block:n', 'block:cl'])
    expect(applyResolutions(merged, mine, conflicts, { title: 'theirs' })).toMatchObject({ title: 'Theirs', description: 'their intro' })
  })

  it("takes this device's value where it was chosen", () => {
    const settled = applyResolutions(merged, mine, conflicts, { title: 'mine', description: 'mine', 'block:n': 'mine', 'block:cl': 'mine' })
    expect(settled).toMatchObject({ title: 'Mine', description: 'my intro', rev: 4 })
    expect(settled.blocks).toEqual(mine.blocks)
  })

  it('keeps both: texts joined, another kind of block copied beside the server one', () => {
    const settled = applyResolutions(merged, mine, conflicts, { description: 'both', 'block:n': 'both', 'block:cl': 'both' })
    expect(settled.description).toBe('their intro\n\n---\n\nmy intro')
    expect(settled.blocks.map((block) => block.id)).toEqual(['n', 'cl', 'cl-offline'])
    expect(settled.blocks[0]?.value).toBe('their notes\n\n---\n\nmy notes')
    expect(conflicts.map(canKeepBoth)).toEqual([false, true, true, true])
  })

  it('puts back a block the server deleted, after the block it followed', () => {
    const was = card({ blocks: [text('a', '1'), text('b', '2')] })
    const here = card({ blocks: [text('a', '1'), text('b', '2 edited')] })
    const there = card({ blocks: [text('a', '1')] })
    const result = mergeCard(was, here, there)
    expect(applyResolutions(result.card, here, result.conflicts, { 'block:b': 'mine' }).blocks.map((block) => block.id)).toEqual(['a', 'b'])
    expect(canKeepBoth(result.conflicts[0]!)).toBe(false)
  })
})
