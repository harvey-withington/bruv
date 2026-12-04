import { describe, expect, it } from 'vitest'
import type { Block, Card } from '../api/contract.gen'
import type { ExportedCard } from './cardJson'
import { isMergeNoop, planCardMerge, type MergePlan } from './cardMerge'

const NOW = '2027-01-01T00:00:00Z'
const card = (patch: Partial<Card> = {}): Card => ({ id: 'c1', type: 'task', title: 'Mine', description: '', created_at: NOW, updated_at: NOW, context_level: 'project', due_date: null, tags: [], blocks: [], ...patch })
const file = (patch: Partial<ExportedCard> = {}): ExportedCard => ({ title: 'Theirs', description: '', type: 'note', tags: [], due_date: null, blocks: [], ...patch })
const block = (id: string, type: string, label: string, value: unknown, patch: Partial<Block> = {}): Block => ({ id, type, label, value, ...patch })

function plan(target: Card, source: ExportedCard): MergePlan {
  let next = 1
  return planCardMerge(target, source, { mergedSuffix: '(Merged)', mergedHeading: 'Merged from imported card', newId: (prefix) => `${prefix}-new${next++}` })
}
/** The card as it is once the plan is applied. */
const applied = (target: Card, merge: MergePlan): Card => ({ ...target, ...(merge.blocks && { blocks: merge.blocks }), ...(merge.tags && { tags: merge.tags }), ...(merge.description !== undefined && { description: merge.description }), ...(merge.due_date && { due_date: merge.due_date }) })

describe('planCardMerge: blocks of items', () => {
  it('gives a checklist only the items it lacks, and keeps its ticks', () => {
    const target = card({ blocks: [block('b1', 'checklist', 'Shops', [{ id: 'ck-1', text: 'Market', done: true }])] })
    const merge = plan(target, file({ blocks: [block('x1', 'checklist', ' shops ', [{ id: 'ck-9', text: ' market ', done: false }, { id: 'ck-8', text: 'Farm', done: true }, { id: 'ck-7', text: ' ', done: false }])] }))
    expect(merge.blocks).toEqual([block('b1', 'checklist', 'Shops', [{ id: 'ck-1', text: 'Market', done: true }, { id: 'ck-new1', text: 'Farm', done: true }])])
    expect(merge.summary).toMatchObject({ blocksMerged: 1, itemsAdded: 1, blocksCopied: 0, blocksAdded: 0 })
  })

  it('matches by key before label', () => {
    const target = card({ blocks: [block('b1', 'list', 'Steps', [], { key: 'other' }), block('b2', 'list', 'Renamed', [], { key: 'steps' })] })
    const merge = plan(target, file({ blocks: [block('x1', 'list', 'Steps', [{ id: 'li-1', text: 'One' }], { key: 'steps' })] }))
    expect(merge.blocks?.map((item) => item.value)).toEqual([[], [{ id: 'li-new1', text: 'One' }]])
  })

  it('compares media by address, a survey by prompt and workspace files by path', () => {
    const target = card({
      blocks: [
        block('b1', 'media', 'Media', [{ id: 'med-1', url: 'https://a.example/a.png' }]),
        block('b2', 'survey', 'Survey', [{ id: 'sq-1', prompt: 'Good?', type: 'text', answer: 'Yes' }]),
        block('b3', 'workspace_files', 'Files', [{ id: 'w1', workspace_id: 'ws', path: 'Docs/' }]),
      ],
    })
    const merge = plan(
      target,
      file({
        blocks: [
          block('x1', 'media', 'Media', [{ id: 'm', url: 'https://a.example/a.png' }, { id: 'n', url: 'https://a.example/b.png', caption: 'B' }]),
          block('x2', 'survey', 'Survey', [{ id: 'q', prompt: 'good?', type: 'text', answer: 'No' }, { id: 'r', prompt: 'Why?', type: 'text' }]),
          block('x3', 'workspace_files', 'Files', [{ id: 'w', workspace_id: 'ws', path: 'docs' }, { id: 'v', workspace_id: 'ws2', path: 'docs' }]),
        ],
      }),
    )
    expect(merge.blocks?.map((item) => item.value)).toEqual([
      [{ id: 'med-1', url: 'https://a.example/a.png' }, { id: 'med-new1', url: 'https://a.example/b.png', caption: 'B' }],
      [{ id: 'sq-1', prompt: 'Good?', type: 'text', answer: 'Yes' }, { id: 'sq-new2', prompt: 'Why?', type: 'text' }],
      [{ id: 'w1', workspace_id: 'ws', path: 'Docs/' }, { id: 'wsf-new3', workspace_id: 'ws2', path: 'docs' }],
    ])
    expect(merge.summary).toMatchObject({ blocksMerged: 3, itemsAdded: 3 })
  })

  it('gives a checkbox group the options and ticks it lacks', () => {
    const target = card({ blocks: [block('b1', 'checkbox_group', 'Pick', ['a'], { meta: { options: ['a', 'b'], orientation: 'horizontal' } })] })
    const merge = plan(target, file({ blocks: [block('x1', 'checkbox_group', 'Pick', ['B', 'c'], { meta: { options: ['a', 'c', 'd'] } })] }))
    expect(merge.blocks).toEqual([block('b1', 'checkbox_group', 'Pick', ['a', 'B', 'c'], { meta: { options: ['a', 'b', 'c', 'd'], orientation: 'horizontal' } })])
    expect(merge.summary).toMatchObject({ blocksMerged: 1, itemsAdded: 2 })
  })

  it('changes nothing when the card already has every item', () => {
    const target = card({ blocks: [block('b1', 'list', 'Buy', [{ id: 'li-1', text: 'Eggs' }])] })
    const merge = plan(target, file({ blocks: [block('x1', 'list', 'Buy', [{ id: 'li-9', text: 'eggs' }])] }))
    expect(merge.blocks).toBeUndefined()
    expect(isMergeNoop(merge.summary)).toBe(true)
  })
})

describe('planCardMerge: single values', () => {
  it('keeps a different value as a copy named "(Merged)", without its key', () => {
    const target = card({ blocks: [block('b1', 'text', 'Notes', 'Mine', { key: 'notes' })] })
    const merge = plan(target, file({ blocks: [block('x1', 'text', 'Notes', 'Theirs', { key: 'notes' })] }))
    expect(merge.blocks).toEqual([block('b1', 'text', 'Notes', 'Mine', { key: 'notes' }), block('blk-new1', 'text', 'Notes (Merged)', 'Theirs')])
    expect(merge.summary).toMatchObject({ blocksCopied: 1, blocksMerged: 0, blocksAdded: 0 })
  })

  it('skips one that is empty or says the same', () => {
    const target = card({ blocks: [block('b1', 'text', 'Notes', 'Same'), block('b2', 'url', 'Link', { url: 'https://a.example', caption: 'A' }), block('b3', 'number', 'Count', 3)] })
    const merge = plan(target, file({ blocks: [block('x1', 'text', 'Notes', ' Same '), block('x2', 'url', 'Link', { caption: 'A', url: 'https://a.example' }), block('x3', 'number', 'Count', null)] }))
    expect(merge.blocks).toBeUndefined()
    expect(isMergeNoop(merge.summary)).toBe(true)
  })

  it('keeps a block of another type under the same label as a copy', () => {
    const target = card({ blocks: [block('b1', 'text', 'Steps', 'One, two')] })
    const merge = plan(target, file({ blocks: [block('x1', 'list', 'Steps', [{ id: 'li-1', text: 'One' }])] }))
    expect(merge.blocks?.[1]).toEqual(block('blk-new1', 'list', 'Steps (Merged)', [{ id: 'li-1', text: 'One' }]))
  })

  it('treats an image, which is one picture, as a single value', () => {
    const target = card({ blocks: [block('b1', 'image', 'Cover', { url: 'https://a.example/a.png' })] })
    const merge = plan(target, file({ blocks: [block('x1', 'image', 'Cover', { url: 'https://a.example/b.png' })] }))
    expect(merge.blocks?.[1]).toEqual(block('blk-new1', 'image', 'Cover (Merged)', { url: 'https://a.example/b.png' }))
  })

  it('matches each of the card\'s blocks once', () => {
    const target = card({ blocks: [block('b1', 'text', 'Notes', 'One')] })
    const merge = plan(target, file({ blocks: [block('x1', 'text', 'Notes', 'One'), block('x2', 'text', 'Notes', 'Two')] }))
    expect(merge.blocks?.map((item) => [item.label, item.value])).toEqual([['Notes', 'One'], ['Notes', 'Two']])
    expect(merge.summary).toMatchObject({ blocksAdded: 1, blocksCopied: 0 })
  })
})

describe('planCardMerge: blocks with no match', () => {
  it('adds one with content, with a new id, and drops an empty one', () => {
    const target = card({ blocks: [block('b1', 'text', 'Notes', 'Mine', { key: 'taken' })] })
    const merge = plan(target, file({ blocks: [block('x1', 'text', 'Extra', 'More', { key: 'extra' }), block('x2', 'text', 'Blank', ''), block('x3', 'divider', '', null), block('x4', 'slide_deck', 'Deck', { slides: [] }), block('x5', 'number', 'Zero', 0)] }))
    expect(merge.blocks?.slice(1)).toEqual([block('blk-new1', 'text', 'Extra', 'More', { key: 'extra' }), block('blk-new2', 'number', 'Zero', 0)])
    expect(merge.summary).toMatchObject({ blocksAdded: 2 })
  })

  it('never gives two blocks the same key', () => {
    const target = card({ blocks: [block('b1', 'text', 'Notes', 'Mine', { key: 'notes' })] })
    const merge = plan(target, file({ blocks: [block('x1', 'text', 'Notes', 'A', { key: 'notes' }), block('x2', 'text', 'Other', 'B', { key: 'notes' })] }))
    expect(merge.blocks?.map((item) => item.key)).toEqual(['notes', undefined, undefined])
  })
})

describe('planCardMerge: the rest of the card', () => {
  it('leaves the title and type alone, and unites the tags', () => {
    const merge = plan(card({ tags: ['Food', 'home'] }), file({ tags: ['food', ' urgent ', ''] }))
    expect(merge.tags).toEqual(['Food', 'home', 'urgent'])
    expect(merge.summary.tagsAdded).toBe(1)
    expect(Object.keys(merge).sort()).toEqual(['summary', 'tags'])
  })

  it('fills in an empty description, and adds to one that is there under a heading', () => {
    expect(plan(card(), file({ description: ' Theirs ' })).description).toBe('Theirs')
    expect(plan(card({ description: 'Mine' }), file({ description: 'Theirs' })).description).toBe('Mine\n\n---\n\n**Merged from imported card**\n\nTheirs')
    expect(plan(card({ description: 'Mine' }), file({ description: 'Mine' })).description).toBeUndefined()
  })

  it('fills in a due date only where there is none, as a full timestamp', () => {
    expect(plan(card(), file({ due_date: '2027-02-01' })).due_date).toBe('2027-02-01T00:00:00Z')
    expect(plan(card({ due_date: '2027-03-01T00:00:00Z' }), file({ due_date: '2027-02-01' })).due_date).toBeUndefined()
    expect(plan(card(), file({ due_date: 'soon' })).summary.dueDateSet).toBe(false)
  })

  it('changes nothing the second time the same file is merged', () => {
    const target = card({ description: 'Mine', tags: ['a'], blocks: [block('b1', 'text', 'Notes', 'Mine', { key: 'notes' }), block('b2', 'checklist', 'Shops', [{ id: 'ck-1', text: 'Market', done: true }])] })
    const source = file({
      description: 'Theirs',
      tags: ['b'],
      due_date: '2027-02-01',
      blocks: [block('x1', 'text', 'Notes', 'Theirs', { key: 'notes' }), block('x2', 'checklist', 'Shops', [{ id: 'ck-9', text: 'Farm', done: false }]), block('x3', 'list', 'New', [{ id: 'li-1', text: 'One' }]), block('x4', 'text', '', 'Nameless')],
    })
    const first = plan(target, source)
    expect(isMergeNoop(first.summary)).toBe(false)
    const second = plan(applied(target, first), source)
    expect(isMergeNoop(second.summary)).toBe(true)
    expect(Object.keys(second)).toEqual(['summary'])
  })

  it('never changes the card it was given', () => {
    const target = card({ blocks: [block('b1', 'checklist', 'Shops', [{ id: 'ck-1', text: 'Market', done: true }])] })
    const before = structuredClone(target)
    plan(target, file({ tags: ['x'], blocks: [block('x1', 'checklist', 'Shops', [{ id: 'ck-9', text: 'Farm', done: false }])] }))
    expect(target).toEqual(before)
  })
})
