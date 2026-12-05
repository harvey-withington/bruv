import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import Splitter from './Splitter.svelte'

function setup() {
  const handlers = { onresize: vi.fn(), ondrag: vi.fn(), onkeep: vi.fn() }
  render(Splitter, { label: 'Resize it', value: 400, min: 300, max: 600, ...handlers })
  return { ...handlers, edge: screen.getByRole('slider', { name: 'Resize it' }) }
}

function pointer(type: string, target: Element, clientX: number): void {
  const event = new MouseEvent(type, { bubbles: true, cancelable: true, clientX })
  Object.assign(event, { pointerId: 1 })
  target.dispatchEvent(event)
}

describe('Splitter', () => {
  it('is a slider with its limits, sized by the keys', async () => {
    const { edge, onresize, onkeep } = setup()
    expect(edge).toHaveAttribute('min', '300')
    expect(edge).toHaveAttribute('max', '600')
    await fireEvent.input(edge, { target: { value: '416' } })
    expect(onresize).toHaveBeenCalledWith(416)
    await fireEvent.change(edge)
    expect(onkeep).toHaveBeenCalledOnce()
  })

  it('follows the pointer while dragged, with nothing selected, and keeps the size at the end', async () => {
    const { edge, ondrag, onkeep } = setup()
    edge.setPointerCapture = () => {}
    const removeAllRanges = vi.fn()
    vi.spyOn(window, 'getSelection').mockReturnValue({ removeAllRanges } as unknown as Selection)
    pointer('pointermove', edge, 10)
    expect(ondrag).not.toHaveBeenCalled()

    pointer('pointerdown', edge, 10)
    pointer('pointermove', edge, 50)
    expect(ondrag).toHaveBeenCalledWith(50)
    await vi.waitFor(() => expect(document.body.dataset.resizing).toBe('true'))
    expect(removeAllRanges).toHaveBeenCalled()

    pointer('pointerup', edge, 50)
    expect(onkeep).toHaveBeenCalledOnce()
    await vi.waitFor(() => expect(document.body.dataset.resizing).toBeUndefined())
    vi.restoreAllMocks()
  })
})
