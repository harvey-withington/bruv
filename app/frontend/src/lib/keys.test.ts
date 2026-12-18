import { describe, expect, it } from 'vitest'
import { bare, typingIn } from './keys'

/** Whether a window listener, as BRUV's shortcuts are, sees a keypress
 *  on el as typing: asked while the key is dispatched, as they ask. */
function typedOn(el: Element): boolean {
  let typing: boolean | null = null
  const listen = (event: Event) => (typing = typingIn(event))
  window.addEventListener('keydown', listen)
  el.dispatchEvent(new KeyboardEvent('keydown', { key: 'p', bubbles: true, composed: true }))
  window.removeEventListener('keydown', listen)
  return typing!
}

describe('single-key shortcuts', () => {
  it('stand down in a field, but not on a button or the page', () => {
    document.body.innerHTML = '<input id="a" /><label><select id="b"></select></label><button id="d"></button>'
    expect(['a', 'b', 'd'].map((id) => typedOn(document.getElementById(id)!))).toEqual([true, true, false])
    expect(typedOn(document.body)).toBe(false)
  })

  it("stand down in a field inside a shadow root, such as UNCLI's message box", () => {
    document.body.innerHTML = '<div id="host"></div>'
    const root = document.getElementById('host')!.attachShadow({ mode: 'open' })
    root.innerHTML = '<textarea></textarea><button></button>'
    expect(typedOn(root.querySelector('textarea')!)).toBe(true)
    expect(typedOn(root.querySelector('button')!)).toBe(false)
  })

  it("leave every key in UNCLI's chat to it", () => {
    document.body.innerHTML = '<uncli-chat><button id="in"></button></uncli-chat>'
    expect(typedOn(document.getElementById('in')!)).toBe(true)
  })

  it('take a key pressed on its own', () => {
    expect(bare(new KeyboardEvent('keydown', { key: 'p' }))).toBe(true)
    expect(bare(new KeyboardEvent('keydown', { key: 'p', ctrlKey: true }))).toBe(false)
  })
})
