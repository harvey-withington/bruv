import { describe, expect, it } from 'vitest'
import type { Block } from '../api/contract.gen'
import { slugKey, withKeys } from './keys'

const block = (label: string, patch: Partial<Block> = {}): Block => ({ id: label, type: 'text', label, value: '', ...patch })

describe('slugKey', () => {
  it('makes a lower-case key of a label', () => {
    expect(slugKey('  Due Date (UTC)! ')).toBe('due_date_utc')
    expect(slugKey('?!')).toBe('')
  })
})

describe('withKeys', () => {
  it('keeps the keys blocks already have', () => {
    expect(withKeys([block('Notes', { key: 'body' })])[0]!.key).toBe('body')
  })

  it('gives each keyless block a key no other has', () => {
    const keys = withKeys([block('Notes', { key: 'notes' }), block('Notes'), block('Notes'), block('')]).map((item) => item.key)
    expect(keys).toEqual(['notes', 'notes_2', 'notes_3', 'text'])
  })
})
