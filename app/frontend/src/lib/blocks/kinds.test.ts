import { describe, expect, it } from 'vitest'
import en from '../../locales/en.json'
import type { Block } from '../api/contract.gen'
import { BLOCK_TYPES, blockBadge, blockName, emptyValue, hasOptions, isBlockType, isCollapsible, isEmpty, startingMeta } from './kinds'

const block = (patch: Partial<Block>): Block => ({ id: 'b', type: 'text', label: '', value: '', ...patch })

describe('block types', () => {
  it('names every type in the picker', () => {
    const strings: Record<string, string> = en
    expect(BLOCK_TYPES.filter((type) => !strings[`block.type.${type}`])).toEqual([])
    expect(BLOCK_TYPES).toHaveLength(17)
  })

  it('knows its own types from a stranger, a retired one included (a picture goes in media)', () => {
    expect([isBlockType('media'), isBlockType('video'), isBlockType('image'), isBlockType('survey')]).toEqual([true, false, false, false])
  })

  it('starts each type empty', () => {
    expect(BLOCK_TYPES.filter((type) => !isEmpty(emptyValue(type)))).toEqual([])
    expect(emptyValue('video')).toBeNull()
  })

  it('gives choice types three options, ratings five stars and alarms their channels', () => {
    expect(startingMeta('select')).toEqual({ options: ['Option 1', 'Option 2', 'Option 3'] })
    expect(startingMeta('rating')).toEqual({ max: 5 })
    expect(startingMeta('alarm')).toEqual({ alarm_channels: 'in-app,system' })
    expect(startingMeta('text')).toBeUndefined()
  })
})

describe('isEmpty', () => {
  it.each([null, undefined, '', 0, false, [], { slides: [] }])('%j is empty', (value) => expect(isEmpty(value)).toBe(true))
  it.each(['a', 1, true, [1], { slides: [{}] }, { url: '' }])('%j is not', (value) => expect(isEmpty(value)).toBe(false))
})

describe('what a block shows in its header', () => {
  it('is called by its label, else its key, else its type', () => {
    expect([blockName(block({ label: 'Notes', key: 'notes' })), blockName(block({ key: 'notes' })), blockName(block({}))]).toEqual(['Notes', 'notes', 'text'])
  })

  it('counts a checklist as done/total and a list by its items', () => {
    expect(blockBadge(block({ type: 'checklist', value: [{ id: '1', text: 'a', done: true }, { id: '2', text: 'b', done: false }] }))).toBe('1/2')
    expect(blockBadge(block({ type: 'list', value: [{ id: '1', text: 'a' }] }))).toBe('1')
    expect(blockBadge(block({ type: 'list', value: [] }))).toBe('')
    expect(blockBadge(block({ type: 'checkbox_group', value: ['a'] }))).toBe('')
  })

  it('folds everything but a divider, and edits options on choice types only', () => {
    expect([isCollapsible(block({})), isCollapsible(block({ type: 'divider' }))]).toEqual([true, false])
    expect(['select', 'radio', 'checkbox_group', 'text'].map(hasOptions)).toEqual([true, true, true, false])
  })
})
