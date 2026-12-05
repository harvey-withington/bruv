import { describe, expect, it } from 'vitest'
import { bare, typingIn } from './keys'

describe('single-key shortcuts', () => {
  it('stand down in a field, but not on a button or the page', () => {
    document.body.innerHTML = '<input id="a" /><label><select id="b"></select></label><button id="d"></button>'
    expect(['a', 'b', 'd'].map((id) => typingIn(document.getElementById(id)))).toEqual([true, true, false])
    expect([typingIn(document.body), typingIn(null)]).toEqual([false, false])
  })

  it('take a key pressed on its own', () => {
    expect(bare(new KeyboardEvent('keydown', { key: 'p' }))).toBe(true)
    expect(bare(new KeyboardEvent('keydown', { key: 'p', ctrlKey: true }))).toBe(false)
  })
})
