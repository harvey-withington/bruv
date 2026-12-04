import { describe, expect, it } from 'vitest'
import type { Block } from '../api/contract.gen'
import { DROP_END } from '../reorder'
import { changeBlock, clearBlock, newBlock, placeBlock, promoteBlock, promoteTargets, removeBlock, renameBlock, shownBlocks } from './ops'

const block = (id: string, patch: Partial<Block> = {}): Block => ({ id, type: 'text', label: id.toUpperCase(), value: id, ...patch })
const blocks = [block('a'), block('b'), block('c')]
const ids = (list: readonly Block[]) => list.map((item) => item.id).join('')

describe('newBlock', () => {
  it('starts empty, with its type settings and no key', () => {
    const made = newBlock('rating', 'Rating')
    expect(made).toEqual({ id: made.id, type: 'rating', label: 'Rating', value: 0, meta: { max: 5 } })
    expect(made.id).toMatch(/^blk-[0-9a-f]{8}$/)
    expect('meta' in newBlock('text', 'Text')).toBe(false)
  })
})

describe('changeBlock', () => {
  it('sets a value, leaving the other blocks as they were', () => {
    const next = changeBlock(blocks, 'b', { value: 'new' })
    expect(next[1]!.value).toBe('new')
    expect(next[0]).toBe(blocks[0])
  })

  it('can set a value of null', () => {
    expect(changeBlock(blocks, 'b', { value: null })[1]!.value).toBeNull()
  })

  it('merges settings and removes one set to undefined', () => {
    const start = [block('a', { meta: { options: ['x'], multi: true } })]
    expect(changeBlock(start, 'a', { meta: { multi: undefined, orientation: 'horizontal' } })[0]!.meta).toEqual({ options: ['x'], orientation: 'horizontal' })
  })

  it('returns the same list for a block that is not there', () => {
    expect(changeBlock(blocks, 'z', { value: 1 })).toBe(blocks)
  })
})

describe('renameBlock', () => {
  it('trims the name and keeps the key', () => {
    const next = renameBlock([block('a', { key: 'status' })], 'a', '  Stage ')
    expect(next[0]).toMatchObject({ label: 'Stage', key: 'status' })
  })

  it('ignores an empty or unchanged name', () => {
    expect(renameBlock(blocks, 'a', '   ')).toBe(blocks)
    expect(renameBlock(blocks, 'a', 'A')).toBe(blocks)
  })
})

describe('removeBlock and clearBlock', () => {
  it('removes one block', () => {
    expect(ids(removeBlock(blocks, 'b'))).toBe('ac')
    expect(removeBlock(blocks, 'z')).toBe(blocks)
  })

  it('empties the value and keeps the settings', () => {
    const start = [block('a', { type: 'select', value: 'x', meta: { options: ['x'] } })]
    expect(clearBlock(start, 'a')[0]).toMatchObject({ value: '', meta: { options: ['x'] } })
  })

  it('also forgets when an alarm was due and that it rang', () => {
    const start = [block('a', { type: 'alarm', value: '2026-01-01T10:00', meta: { alarm_time: 'x', alarm_fired: true, alarm_channels: 'in-app' } })]
    expect(clearBlock(start, 'a')[0]).toMatchObject({ value: null, meta: { alarm_channels: 'in-app' } })
  })
})

describe('placeBlock', () => {
  it('moves a block before another, or to the end', () => {
    expect(ids(placeBlock(blocks, 'c', 'a'))).toBe('cab')
    expect(ids(placeBlock(blocks, 'a', DROP_END))).toBe('bca')
  })

  it('returns the same list when the drop changes nothing', () => {
    expect(placeBlock(blocks, 'a', 'b')).toBe(blocks)
  })

  it('copies with a new id, even right beside the original', () => {
    const next = placeBlock(blocks, 'a', 'b', true)
    expect(next.map((item) => item.value)).toEqual(['a', 'a', 'b', 'c'])
    expect(next[1]!.id).not.toBe('a')
    expect(placeBlock(blocks, 'a', DROP_END, true)).toHaveLength(4)
  })

  it('copies deeply, so the two never share items', () => {
    const start = [block('a', { type: 'list', value: [{ id: 'li-1', text: 'x' }] })]
    const next = placeBlock(start, 'a', DROP_END, true)
    expect(next[1]!.value).toEqual(start[0]!.value)
    expect(next[1]!.value).not.toBe(start[0]!.value)
  })
})

describe('promotion', () => {
  it('runs one way: list, checklist, slide deck', () => {
    expect([promoteTargets('list'), promoteTargets('checklist'), promoteTargets('text')]).toEqual([['checklist', 'slide_deck'], ['slide_deck'], []])
  })

  it('turns a list into a checklist, keeping ids and dropping blank items', () => {
    const start = [block('a', { type: 'list', value: [{ id: 'li-1', text: ' One ' }, { id: 'li-2', text: '  ' }] })]
    expect(promoteBlock(start, 'a', 'checklist')[0]).toMatchObject({ type: 'checklist', value: [{ id: 'li-1', text: 'One', done: false }] })
  })

  it('turns a checklist into a deck of title slides', () => {
    const start = [block('a', { type: 'checklist', value: [{ id: 'c1', text: 'Intro', done: true }] })]
    const deck = promoteBlock(start, 'a', 'slide_deck')[0]!
    expect(deck.type).toBe('slide_deck')
    expect(deck.value).toMatchObject({ slides: [{ contentTypeId: 'title', values: { title: 'Intro' } }] })
  })

  it('refuses a step that is not on the path', () => {
    const start = [block('a', { type: 'checklist', value: [] })]
    expect(promoteBlock(start, 'a', 'checklist')).toBe(start)
    expect(promoteBlock(blocks, 'a', 'checklist')).toBe(blocks)
  })
})

it('keeps the description out of the blocks on show', () => {
  expect(ids(shownBlocks([block('a'), block('d', { key: 'description' })]))).toBe('a')
})
