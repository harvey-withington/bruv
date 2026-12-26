import { beforeEach, describe, expect, it } from 'vitest'
import { SettingsFolds } from './settingsFolds.svelte'

beforeEach(() => localStorage.clear())

describe('SettingsFolds', () => {
  it('starts every section folded but one that asks to start open, once', () => {
    const folds = new SettingsFolds()
    folds.add('a')
    const remove = folds.add('b', true)
    expect([folds.isOpen('a'), folds.isOpen('b')]).toEqual([false, true])
    folds.toggle('b')
    remove()
    folds.add('b', true)
    expect(folds.isOpen('b')).toBe(false)
  })

  it('has everything open, and no controls, while the settings are searched', () => {
    let searching = false
    const folds = new SettingsFolds(() => searching)
    folds.add('a')
    expect(folds.several).toBe(false)
    folds.add('b')
    expect(folds.several).toBe(true)
    searching = true
    expect(folds.several).toBe(false)
    expect(folds.isOpen('a')).toBe(true)
  })
})
