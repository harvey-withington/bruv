import { beforeEach, describe, expect, it } from 'vitest'
import { Accordion, type AccordionOptions } from './accordion.svelte'

const all = ['a', 'b', 'c']
const make = (options: Partial<AccordionOptions> = {}) => new Accordion({ modeKey: 'mode', startsOpen: true, ...options })
const open = (folds: Accordion) => all.filter((id) => folds.isOpen(id)).join('')

beforeEach(() => localStorage.clear())

describe('Accordion', () => {
  it('opens one at a time in single mode, and lets the open one fold', () => {
    const folds = make({ startsOpen: false })
    folds.toggle('a', all)
    folds.toggle('b', all)
    expect(open(folds)).toBe('b')
    folds.toggle('b', all)
    expect(open(folds)).toBe('')
  })

  it('opens any number in multi mode', () => {
    const folds = make({ startsOpen: false, mode: 'multi' })
    folds.toggle('a', all)
    folds.toggle('b', all)
    expect(open(folds)).toBe('ab')
  })

  it('opens everything, from then on any number at once, and folds everything', () => {
    const folds = make({ startsOpen: false })
    folds.expandAll(all)
    expect(open(folds)).toBe('abc')
    expect(folds.single).toBe(false)
    expect(make().single).toBe(false)
    folds.collapseAll(all)
    expect(open(folds)).toBe('')
  })

  it('remembers the mode on the device, keeping the topmost open one on going to single', () => {
    const folds = make({ mode: 'multi' })
    folds.toggle('a', all)
    folds.toggleMode(all)
    expect(open(folds)).toBe('b')
    expect(make({ mode: 'multi' }).single).toBe(true)
  })

  it('settles a list it has not seen to one open in single mode only', () => {
    const multi = make({ mode: 'multi' })
    multi.settle(all)
    expect(open(multi)).toBe('abc')
    const single = make()
    single.settle(all)
    expect(open(single)).toBe('a')
  })

  it('remembers what is folded only when told where, and starts afresh from what it cannot read', () => {
    make({ mode: 'multi', foldedKey: 'folded' }).toggle('b', all)
    expect(open(make({ mode: 'multi', foldedKey: 'folded' }))).toBe('ac')
    expect(open(make({ mode: 'multi' }))).toBe('abc')
    localStorage.setItem('folded', '{nonsense')
    expect(open(make({ mode: 'multi', foldedKey: 'folded' }))).toBe('abc')
  })
})
