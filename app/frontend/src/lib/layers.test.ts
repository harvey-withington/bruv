import { afterEach, describe, expect, it, vi } from 'vitest'
import { hasLayer, pushLayer, type LayerHandle } from './layers'

const open: LayerHandle[] = []
const push = (...args: Parameters<typeof pushLayer>) => {
  const handle = pushLayer(...args)
  open.push(handle)
  return handle
}
afterEach(() => {
  while (open.length) open.pop()!.remove()
})

function press(key: string, init: KeyboardEventInit = {}): KeyboardEvent {
  const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...init })
  document.body.dispatchEvent(event)
  return event
}

describe('layers', () => {
  it('sends Escape to the top layer only, and consumes it', () => {
    const below = vi.fn()
    const above = vi.fn()
    push({ onEscape: below })
    push({ onEscape: above })
    const event = press('Escape')
    expect(above).toHaveBeenCalledOnce()
    expect(below).not.toHaveBeenCalled()
    expect(event.defaultPrevented).toBe(true)
  })

  it("leaves Escape and Ctrl+Enter pressed in UNCLI's chat to the chat", () => {
    const onEscape = vi.fn()
    const onEnter = vi.fn()
    push({ onEscape, onEnter })
    document.body.innerHTML = '<uncli-chat><textarea></textarea></uncli-chat>'
    const box = document.querySelector('textarea')!
    for (const init of [{ key: 'Escape' }, { key: 'Enter', ctrlKey: true }]) {
      const event = new KeyboardEvent('keydown', { bubbles: true, cancelable: true, composed: true, ...init })
      box.dispatchEvent(event)
      expect(event.defaultPrevented).toBe(false)
    }
    expect(onEscape).not.toHaveBeenCalled()
    expect(onEnter).not.toHaveBeenCalled()
    document.body.innerHTML = ''
  })

  it('falls through to the layer below when the top one declines', () => {
    const below = vi.fn()
    push({ onEscape: below })
    push({ onEscape: () => false })
    press('Escape')
    expect(below).toHaveBeenCalledOnce()
  })

  it('skips a disabled layer', () => {
    const below = vi.fn()
    const above = vi.fn()
    push({ onEscape: below })
    push({ onEscape: above, enabled: false })
    press('Escape')
    expect(above).not.toHaveBeenCalled()
    expect(below).toHaveBeenCalledOnce()
  })

  it('leaves plain Enter alone when the top layer has no onEnter', () => {
    push({ onEscape: () => {} })
    expect(press('Enter').defaultPrevented).toBe(false)
  })

  it('swallows Ctrl+Enter so it never reaches a layer below', () => {
    const below = vi.fn()
    push({ onEscape: () => {}, onEnter: below })
    push({ onEscape: () => {} })
    const event = press('Enter', { ctrlKey: true })
    expect(below).not.toHaveBeenCalled()
    expect(event.defaultPrevented).toBe(true)
  })

  it('gives Enter to the top layer that wants it', () => {
    const onEnter = vi.fn()
    push({ onEscape: () => {}, onEnter })
    expect(press('Enter').defaultPrevented).toBe(true)
    expect(onEnter).toHaveBeenCalledOnce()
  })

  it('stops handling keys once every layer is removed', () => {
    const onEscape = vi.fn()
    const handle = push({ onEscape })
    expect(hasLayer()).toBe(true)
    handle.remove()
    expect(hasLayer()).toBe(false)
    expect(press('Escape').defaultPrevented).toBe(false)
    expect(onEscape).not.toHaveBeenCalled()
  })

  it('removes a layer from the middle of the stack', () => {
    const bottom = vi.fn()
    const middle = vi.fn()
    push({ onEscape: bottom })
    const handle = push({ onEscape: middle })
    push({ onEscape: () => false })
    handle.remove()
    press('Escape')
    expect(middle).not.toHaveBeenCalled()
    expect(bottom).toHaveBeenCalledOnce()
  })
})
