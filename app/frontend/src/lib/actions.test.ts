import { afterEach, describe, expect, it, vi } from 'vitest'
import { clickOutside, focusOnMount, focusTrap, portal } from './actions'

afterEach(() => {
  document.body.innerHTML = ''
})

function mount(html: string): HTMLElement {
  const host = document.createElement('div')
  host.innerHTML = html
  document.body.appendChild(host)
  return host.firstElementChild as HTMLElement
}

function pressDown(target: Element): void {
  target.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true }))
}

describe('focusOnMount', () => {
  it('focuses the element and selects its text when asked', () => {
    const input = mount('<input value="hello" />') as HTMLInputElement
    focusOnMount(input, true)
    expect(document.activeElement).toBe(input)
    expect(input.selectionEnd).toBe(5)
  })
})

describe('portal', () => {
  it('moves the element to the body and removes it on destroy', () => {
    const node = mount('<div><span id="p"></span></div>').querySelector('#p') as HTMLElement
    const action = portal(node)
    expect(node.parentElement).toBe(document.body)
    action.destroy()
    expect(node.isConnected).toBe(false)
  })
})

describe('focusTrap', () => {
  it('takes focus, wraps Tab at both ends, and gives focus back', async () => {
    const opener = mount('<button>open</button>')
    opener.focus()
    const dialog = mount('<div tabindex="-1"><button id="a">a</button><button id="b">b</button></div>')
    const a = dialog.querySelector('#a') as HTMLElement
    const b = dialog.querySelector('#b') as HTMLElement
    const trap = focusTrap(dialog)
    await Promise.resolve()
    expect(document.activeElement).toBe(dialog)

    b.focus()
    dialog.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true }))
    expect(document.activeElement).toBe(a)
    dialog.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, bubbles: true }))
    expect(document.activeElement).toBe(b)

    trap.destroy()
    expect(document.activeElement).toBe(opener)
  })
})

describe('clickOutside', () => {
  it('fires for a press outside, but not inside or on an excluded element', () => {
    const menu = mount('<div><span id="in"></span></div>')
    const trigger = mount('<button>toggle</button>')
    const elsewhere = mount('<p>page</p>')
    const onOutside = vi.fn()
    const action = clickOutside(menu, { onOutside, exclude: [trigger] })

    pressDown(menu.querySelector('#in')!)
    pressDown(trigger)
    expect(onOutside).not.toHaveBeenCalled()
    pressDown(elsewhere)
    expect(onOutside).toHaveBeenCalledOnce()

    action.destroy()
    pressDown(elsewhere)
    expect(onOutside).toHaveBeenCalledOnce()
  })
})
