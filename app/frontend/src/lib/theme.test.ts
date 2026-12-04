import { describe, expect, it } from 'vitest'
import { resolveTheme, theme, THEME_KEY } from './theme.svelte'

describe('resolveTheme', () => {
  it('follows the system unless the user chose', () => {
    expect(resolveTheme('system', true)).toBe('light')
    expect(resolveTheme('system', false)).toBe('dark')
    expect(resolveTheme('dark', true)).toBe('dark')
    expect(resolveTheme('light', false)).toBe('light')
  })
})

describe('theme', () => {
  it('applies a choice to the page and remembers it', () => {
    theme.set('light')
    expect(document.documentElement.dataset.theme).toBe('light')
    expect(localStorage.getItem(THEME_KEY)).toBe('light')
  })

  it('forgets the choice when set back to the system', () => {
    theme.set('dark')
    theme.set('system')
    expect(localStorage.getItem(THEME_KEY)).toBeNull()
    expect(document.documentElement.dataset.theme).toBe('dark')
  })
})
