import { describe, expect, it } from 'vitest'
import { DROP_END, dropIndex, reorder, wouldReorder } from './reorder'

const items = [{ id: 'a' }, { id: 'b' }, { id: 'c' }, { id: 'd' }]
const ids = (list: readonly { id: string }[]) => list.map((item) => item.id).join('')

describe('reorder', () => {
  it('moves an item up', () => {
    expect(ids(reorder(items, 'c', 'a'))).toBe('cabd')
  })
  it('moves an item down', () => {
    expect(ids(reorder(items, 'a', 'd'))).toBe('bcad')
  })
  it('moves an item to the end', () => {
    expect(ids(reorder(items, 'a', DROP_END))).toBe('bcda')
  })
  it('returns the same list when nothing would change', () => {
    expect(reorder(items, 'b', 'b')).toBe(items)
    expect(reorder(items, 'b', 'c')).toBe(items)
    expect(reorder(items, 'd', DROP_END)).toBe(items)
    expect(reorder(items, 'zz', 'a')).toBe(items)
    expect(reorder(items, 'a', 'zz')).toBe(items)
  })
})

describe('wouldReorder', () => {
  it('is false for a drop onto itself or the gap after itself', () => {
    expect(wouldReorder(items, 'b', 'b')).toBe(false)
    expect(wouldReorder(items, 'b', 'c')).toBe(false)
    expect(wouldReorder(items, 'b', 'a')).toBe(true)
    expect(wouldReorder(items, 'b', DROP_END)).toBe(true)
  })
})

describe('dropIndex', () => {
  it('is where the item lands in its own list', () => {
    expect(dropIndex(items, 'a', 'd')).toBe(2)
    expect(dropIndex(items, 'c', 'a')).toBe(0)
    expect(dropIndex(items, 'a', DROP_END)).toBe(3)
  })
  it('is the gap itself for an item coming from another list', () => {
    expect(dropIndex(items, 'x', 'c')).toBe(2)
    expect(dropIndex(items, 'x', DROP_END)).toBe(4)
  })
})
