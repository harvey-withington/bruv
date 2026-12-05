import { describe, expect, it } from 'vitest'
import type { Block } from '../api/contract.gen'
import { canPrepopulate, clearPrepopulated, isPrepopulated, prepopulateKind } from './prepopulate'

const block = (type: string, value: unknown, meta?: Record<string, unknown>): Block => ({ id: 'b1', type, label: 'B', value, meta })

describe('prepopulate', () => {
  it('offers Pre-populate on the blocks 1.0 offered it on', () => {
    expect(['text', 'checklist', 'list', 'select', 'number', 'rating', 'radio', 'checkbox_group'].every(canPrepopulate)).toBe(true)
    expect(['date', 'url', 'media', 'divider', 'checkbox', 'alarm'].some(canPrepopulate)).toBe(false)
  })

  it('says what a block starts with', () => {
    expect(prepopulateKind('text')).toBe('value')
    expect(prepopulateKind('radio')).toBe('options')
    expect(prepopulateKind('rating')).toBe('settings')
  })

  it('ticks a block of a saved template that already sets something', () => {
    expect(isPrepopulated(block('text', 'Hi'))).toBe(true)
    expect(isPrepopulated(block('text', ''))).toBe(false)
    expect(isPrepopulated(block('checklist', [{ id: 'i1', text: 'a', done: false }]))).toBe(true)
    expect(isPrepopulated(block('list', []))).toBe(false)
    expect(isPrepopulated(block('select', '', { options: [], multi: true }))).toBe(true)
    expect(isPrepopulated(block('radio', '', { options: ['A'] }))).toBe(true)
    expect(isPrepopulated(block('number', 0, { suffix: 'kg' }))).toBe(true)
    expect(isPrepopulated(block('number', 0))).toBe(false)
    expect(isPrepopulated(block('rating', 0, { max: 5 }))).toBe(false)
    expect(isPrepopulated(block('rating', 0, { max: 10 }))).toBe(true)
  })

  it('clears what Pre-populate set when it is unticked', () => {
    expect(clearPrepopulated('text')).toEqual({ value: '' })
    expect(clearPrepopulated('list')).toEqual({ value: [] })
    expect(clearPrepopulated('select')).toEqual({ meta: { options: [], multi: undefined } })
    expect(clearPrepopulated('number')).toEqual({ meta: { min: undefined, max: undefined, suffix: undefined } })
    expect(clearPrepopulated('rating')).toEqual({ meta: { max: 5 } })
  })
})
