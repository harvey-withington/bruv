import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { drag, draggable, dropZone, insertionBefore, TOUCH_HOLD_MS, type DragItem } from './dnd.svelte'
import { DROP_END } from './reorder'

describe('insertionBefore', () => {
  const boxes = [
    { id: 'a', start: 0, size: 40 },
    { id: 'b', start: 50, size: 40 },
  ]
  it('is the first item whose middle the pointer has not passed', () => {
    expect(insertionBefore(boxes, 10)).toBe('a')
    expect(insertionBefore(boxes, 21)).toBe('b')
    expect(insertionBefore(boxes, 69)).toBe('b')
  })
  it('is the end past the last middle, and in an empty zone', () => {
    expect(insertionBefore(boxes, 71)).toBe(DROP_END)
    expect(insertionBefore([], 5)).toBe(DROP_END)
  })
})

// jsdom lays nothing out, so the test supplies the geometry: three cards
// stacked 40px apart in one zone.
function rect(top: number): DOMRect {
  return { left: 0, top, width: 200, height: 30, right: 200, bottom: top + 30, x: 0, y: top, toJSON: () => ({}) }
}

function pointer(type: string, target: EventTarget, init: PointerEventInit): void {
  target.dispatchEvent(new PointerEvent(type, { bubbles: true, cancelable: true, pointerId: 1, pointerType: 'mouse', button: 0, ...init }))
}

describe('dragging', () => {
  let list: HTMLElement
  let cards: HTMLElement[]
  let ondrop: ReturnType<typeof vi.fn<(item: DragItem, before: string, copy: boolean) => void>>
  let cleanups: (() => void)[]

  beforeEach(() => {
    list = document.createElement('ul')
    document.body.appendChild(list)
    ondrop = vi.fn()
    cleanups = [dropZone(list, { id: 'todo', accepts: (item) => item.kind === 'card', ondrop }).destroy]
    cards = ['a', 'b', 'c'].map((id, index) => {
      const card = document.createElement('li')
      card.getBoundingClientRect = () => rect(index * 40)
      list.appendChild(card)
      cleanups.push(draggable(card, { kind: 'card', id, zone: 'todo' }).destroy)
      return card
    })
    document.elementFromPoint = () => list
  })

  afterEach(() => {
    for (const cleanup of cleanups) cleanup()
    document.body.innerHTML = ''
    vi.useRealTimers()
  })

  it('does not start until the mouse has moved a little', () => {
    pointer('pointerdown', cards[0]!, { clientX: 10, clientY: 10 })
    pointer('pointermove', window, { clientX: 12, clientY: 11 })
    expect(drag.item).toBeNull()
    pointer('pointerup', window, { clientX: 12, clientY: 11 })
    expect(ondrop).not.toHaveBeenCalled()
  })

  it('tracks where the item would land and drops it there', () => {
    pointer('pointerdown', cards[0]!, { clientX: 10, clientY: 10 })
    pointer('pointermove', window, { clientX: 10, clientY: 60 })
    expect(drag.item).toEqual({ kind: 'card', id: 'a', zone: 'todo' })
    expect(drag.target).toEqual({ zone: 'todo', before: 'c' })
    expect(cards[0]!.dataset.dragging).toBe('true')
    expect(document.querySelector('.drag-ghost')).not.toBeNull()

    pointer('pointermove', window, { clientX: 10, clientY: 200 })
    expect(drag.target).toEqual({ zone: 'todo', before: DROP_END })
    pointer('pointerup', window, { clientX: 10, clientY: 200 })

    expect(ondrop).toHaveBeenCalledWith({ kind: 'card', id: 'a', zone: 'todo' }, DROP_END, false)
    expect(drag.item).toBeNull()
    expect(document.querySelector('.drag-ghost')).toBeNull()
    expect(cards[0]!.dataset.dragging).toBeUndefined()
  })

  it('drops any text the press had begun to select once the drag starts', () => {
    const removeAllRanges = vi.fn()
    vi.spyOn(window, 'getSelection').mockReturnValue({ removeAllRanges } as unknown as Selection)
    pointer('pointerdown', cards[0]!, { clientX: 10, clientY: 10 })
    pointer('pointermove', window, { clientX: 12, clientY: 11 })
    expect(removeAllRanges).not.toHaveBeenCalled()
    pointer('pointermove', window, { clientX: 10, clientY: 60 })
    expect(removeAllRanges).toHaveBeenCalled()
    pointer('pointerup', window, { clientX: 10, clientY: 60 })
    vi.restoreAllMocks()
  })

  it('copies when Ctrl is held at the drop', () => {
    pointer('pointerdown', cards[1]!, { clientX: 10, clientY: 50 })
    pointer('pointermove', window, { clientX: 10, clientY: 5, ctrlKey: true })
    pointer('pointerup', window, { clientX: 10, clientY: 5, ctrlKey: true })
    expect(ondrop).toHaveBeenCalledWith({ kind: 'card', id: 'b', zone: 'todo' }, 'a', true)
  })

  it('cancels on Escape without dropping', () => {
    pointer('pointerdown', cards[0]!, { clientX: 10, clientY: 10 })
    pointer('pointermove', window, { clientX: 10, clientY: 60 })
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    expect(drag.item).toBeNull()
    pointer('pointerup', window, { clientX: 10, clientY: 60 })
    expect(ondrop).not.toHaveBeenCalled()
  })

  it('ignores a zone that does not accept the item', () => {
    cleanups.push(dropZone(list, { id: 'todo', accepts: () => false, ondrop }).destroy)
    pointer('pointerdown', cards[0]!, { clientX: 10, clientY: 10 })
    pointer('pointermove', window, { clientX: 10, clientY: 60 })
    expect(drag.target).toBeNull()
    pointer('pointerup', window, { clientX: 10, clientY: 60 })
    expect(ondrop).not.toHaveBeenCalled()
  })

  it('starts a touch drag only after a hold, and treats a swipe as a scroll', () => {
    vi.useFakeTimers()
    pointer('pointerdown', cards[0]!, { clientX: 10, clientY: 10, pointerType: 'touch' })
    pointer('pointermove', window, { clientX: 10, clientY: 40, pointerType: 'touch' })
    vi.advanceTimersByTime(TOUCH_HOLD_MS)
    expect(drag.item).toBeNull()
    pointer('pointerup', window, { clientX: 10, clientY: 40, pointerType: 'touch' })

    pointer('pointerdown', cards[0]!, { clientX: 10, clientY: 10, pointerType: 'touch' })
    vi.advanceTimersByTime(TOUCH_HOLD_MS)
    expect(drag.item?.id).toBe('a')
    pointer('pointermove', window, { clientX: 10, clientY: 60, pointerType: 'touch' })
    pointer('pointerup', window, { clientX: 10, clientY: 60, pointerType: 'touch' })
    expect(ondrop).toHaveBeenCalledWith({ kind: 'card', id: 'a', zone: 'todo' }, 'c', false)
  })

  it('drags a row with a handle by its handle only', () => {
    const grip = document.createElement('span')
    grip.className = 'grip'
    cards[0]!.appendChild(grip)
    cleanups[1]!() // the first card stops being draggable by its whole self
    cleanups.push(draggable(cards[0]!, { kind: 'card', id: 'a', zone: 'todo', handle: '.grip', ghost: '.grip' }).destroy)

    pointer('pointerdown', cards[0]!, { clientX: 10, clientY: 10 })
    pointer('pointermove', window, { clientX: 10, clientY: 60 })
    pointer('pointerup', window, { clientX: 10, clientY: 60 })
    expect(ondrop).not.toHaveBeenCalled()

    // A touch on the handle drags at once: there is nothing else it could mean.
    pointer('pointerdown', grip, { clientX: 10, clientY: 10, pointerType: 'touch' })
    pointer('pointermove', window, { clientX: 10, clientY: 60, pointerType: 'touch' })
    expect(document.querySelector('.drag-ghost')?.className).toContain('grip')
    pointer('pointerup', window, { clientX: 10, clientY: 60, pointerType: 'touch' })
    expect(ondrop).toHaveBeenCalledWith({ kind: 'card', id: 'a', zone: 'todo' }, 'c', false)
  })

  it('does not drag from a text field', () => {
    const input = document.createElement('input')
    cards[0]!.appendChild(input)
    pointer('pointerdown', input, { clientX: 10, clientY: 10 })
    pointer('pointermove', window, { clientX: 10, clientY: 60 })
    expect(drag.item).toBeNull()
  })
})
