import { describe, expect, it } from 'vitest'
import type { Block } from '../api/contract.gen'
import { Folding } from './folding.svelte'

const block = (id: string, patch: Partial<Block> = {}): Block => ({ id, type: 'text', label: id, value: '', ...patch })
const blocks = [block('a'), block('line', { type: 'divider' }), block('b'), block('c')]
const open = (folding: Folding) => blocks.filter((item) => !folding.isFolded(item.id)).map((item) => item.id).join(' ')

describe('Folding', () => {
  it('opens a card with only its first block open, by default', () => {
    expect(open(new Folding(blocks))).toBe('a line')
  })

  it('keeps open the first block not asked to be folded, as 1.0', () => {
    const asked = [block('a', { meta: { collapsed: true } }), block('line', { type: 'divider' }), block('b'), block('c')]
    const folding = new Folding(asked)
    expect(asked.filter((item) => !folding.isFolded(item.id)).map((item) => item.id).join(' ')).toBe('line b')
  })

  it('opens one block at a time in single mode', () => {
    const folding = new Folding(blocks)
    folding.toggle('b', blocks)
    expect(open(folding)).toBe('line b')
    folding.toggle('b', blocks)
    expect(open(folding)).toBe('line')
  })

  it('opens any number in multi mode, starting with those not asked to be folded', () => {
    localStorage.setItem('bruv:blockAccordionMode', 'multi')
    const folding = new Folding([...blocks, block('d', { meta: { collapsed: true } })])
    expect(open(folding)).toBe('a line b c')
    folding.toggle('a', blocks)
    expect(open(folding)).toBe('line b c')
    folding.toggle('a', blocks)
    expect(open(folding)).toBe('a line b c')
  })

  it('expands and collapses everything, never folding a divider', () => {
    const folding = new Folding(blocks)
    folding.expandAll()
    expect(open(folding)).toBe('a line b c')
    folding.collapseAll(blocks)
    expect(open(folding)).toBe('line')
  })

  it('remembers the mode, and keeps the topmost open block on going to single', () => {
    const folding = new Folding(blocks)
    folding.setMode('multi', blocks)
    folding.expandAll()
    expect(new Folding(blocks).mode).toBe('multi')
    folding.setMode('single', blocks)
    expect(open(folding)).toBe('a line')
    expect(localStorage.getItem('bruv:blockAccordionMode')).toBe('single')
  })

  it('opens a block that was just added', () => {
    const folding = new Folding(blocks)
    folding.open('c', blocks)
    expect(open(folding)).toBe('line c')
  })
})
