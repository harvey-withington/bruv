import { beforeEach, describe, expect, it } from 'vitest'
import { SettingsFolds } from './settingsFolds.svelte'

const page = document.createElement('div')

/** Puts sections on the page in this order, and on show in the folds. */
function show(folds: SettingsFolds, ids: readonly string[]): Map<string, () => void> {
  const elements = ids.map((id) => [id, page.appendChild(document.createElement('section'))] as const)
  return new Map(elements.map(([id, element]) => [id, folds.add(id, element)]))
}
const open = (folds: SettingsFolds, ids: readonly string[]) => ids.filter((id) => folds.isOpen(id)).join('')

beforeEach(() => {
  localStorage.clear()
  page.replaceChildren()
})

describe('SettingsFolds', () => {
  it('starts each tab on its first section, until something in it is opened or folded', () => {
    const folds = new SettingsFolds()
    const tab = show(folds, ['a', 'b', 'c'])
    expect(open(folds, ['a', 'b', 'c'])).toBe('a')
    folds.toggle('a')
    expect(open(folds, ['a', 'b', 'c'])).toBe('')
    for (const remove of tab.values()) remove()
    show(folds, ['x', 'y'])
    expect(open(folds, ['x', 'y'])).toBe('x')
    folds.toggle('y')
    expect(open(folds, ['a', 'b', 'c', 'x', 'y'])).toBe('y')
  })

  it('keeps the first section open beside another when many may be', () => {
    const folds = new SettingsFolds()
    show(folds, ['a', 'b'])
    folds.toggleMode()
    folds.toggle('b')
    expect(open(folds, ['a', 'b'])).toBe('ab')
  })

  it('goes by the order on the page, whatever order the sections came on show', () => {
    const folds = new SettingsFolds()
    const [first, second] = [page.appendChild(document.createElement('section')), page.appendChild(document.createElement('section'))]
    folds.add('second', second)
    folds.add('first', first)
    expect(open(folds, ['first', 'second'])).toBe('first')
  })

  it('has everything open, and no controls, while the settings are searched', () => {
    let searching = false
    const folds = new SettingsFolds(() => searching)
    show(folds, ['a'])
    expect(folds.several).toBe(false)
    show(folds, ['b'])
    expect(folds.several).toBe(true)
    searching = true
    expect(folds.several).toBe(false)
    expect(folds.isOpen('b')).toBe(true)
  })
})
