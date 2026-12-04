import { afterEach, describe, expect, it, vi } from 'vitest'
import { anchoredPosition, anchorTo, autoGrow, clickOutside, focusOnMount, focusTrap, gridKeys, portal } from './actions'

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

describe('focusTrap autofocus', () => {
  it('starts in the field marked for it', async () => {
    const dialog = mount('<div tabindex="-1"><button>A</button><input data-autofocus /></div>')
    const action = focusTrap(dialog)
    await Promise.resolve()
    expect(document.activeElement).toBe(dialog.querySelector('input'))
    action.destroy()
  })
})

describe('autoGrow', () => {
  it('fits the textarea to its text, up to a limit', () => {
    const area = mount('<textarea></textarea>') as HTMLTextAreaElement
    let height = 60
    Object.defineProperty(area, 'scrollHeight', { get: () => height })
    const action = autoGrow(area)
    expect(area.style.height).toBe('60px')
    height = 900
    area.dispatchEvent(new Event('input'))
    expect(area.style.height).toBe('200px')
    expect(area.style.overflowY).toBe('auto')
    action.destroy()
  })
})

describe('anchoring', () => {
  const at = (top: number, left = 100): DOMRect => ({ top, left, bottom: top + 30, right: left + 80, width: 80, height: 30, x: left, y: top, toJSON: () => ({}) })

  it('sits under its anchor when there is room', () => {
    expect(anchoredPosition(at(100), 200, 150, 1000, 800)).toEqual({ left: 100, top: 134 })
  })

  it('goes above when it would run off the bottom', () => {
    expect(anchoredPosition(at(700), 200, 150, 1000, 800)).toEqual({ left: 100, top: 546 })
  })

  it('stays below when it fits neither way, and stays on screen sideways', () => {
    expect(anchoredPosition(at(100, 950), 200, 900, 1000, 800)).toEqual({ left: 792, top: 134 })
  })

  it('places the element and can take its anchor width', () => {
    const anchor = mount('<button></button>')
    anchor.getBoundingClientRect = () => at(100)
    const box = mount('<div></div>')
    const action = anchorTo(box, { anchor, matchWidth: true })
    expect([box.style.left, box.style.top, box.style.width]).toEqual(['100px', '134px', '80px'])
    action.destroy()
  })
})

describe('gridKeys', () => {
  const press = (target: Element, key: string) => target.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }))

  it('moves focus between the cells with the arrows, and leaves upward from the first row', () => {
    const grid = mount('<div><input /><button data-cell>a</button><button data-cell>b</button><button data-cell>c</button></div>')
    const cells = [...grid.querySelectorAll('button')]
    const [a, b, c] = [cells[0]!, cells[1]!, cells[2]!]
    const onabove = vi.fn()
    const action = gridKeys(grid, { onabove })

    a.focus()
    press(a, 'ArrowRight')
    expect(document.activeElement).toBe(b)
    // jsdom lays nothing out, so every cell is in one row: down is the last cell, up is out.
    press(b, 'ArrowDown')
    expect(document.activeElement).toBe(c)
    press(c, 'ArrowLeft')
    expect(document.activeElement).toBe(b)
    expect(press(b, 'ArrowUp')).toBe(false)
    expect(onabove).toHaveBeenCalledOnce()

    action.destroy()
    press(b, 'ArrowRight')
    expect(document.activeElement).toBe(b)
  })

  it('leaves alone a key that is no arrow, or that is not on a cell', () => {
    const grid = mount('<div><input /><button data-cell>a</button><button data-cell>b</button></div>')
    const input = grid.querySelector('input')!
    const a = grid.querySelector('button')!
    gridKeys(grid)
    input.focus()
    expect(press(input, 'ArrowRight')).toBe(true)
    expect(document.activeElement).toBe(input)
    a.focus()
    expect(press(a, 'Enter')).toBe(true)
    expect(document.activeElement).toBe(a)
  })
})
