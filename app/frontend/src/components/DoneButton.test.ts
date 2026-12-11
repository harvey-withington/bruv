import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import DoneButton from './DoneButton.svelte'

describe('DoneButton', () => {
  it('is done on its click, not on the press', async () => {
    const ondone = vi.fn()
    const onpress = vi.fn()
    render(DoneButton, { ondone, onpress })
    const done = screen.getByRole('button', { name: 'Done' })
    await fireEvent.pointerDown(done)
    expect(onpress).toHaveBeenCalledExactlyOnceWith(true)
    expect(ondone).not.toHaveBeenCalled()
    await fireEvent.click(done)
    expect(ondone).toHaveBeenCalledOnce()
  })

  it('leaves focus where it was when pressed', async () => {
    render(DoneButton, { ondone: vi.fn() })
    expect(await fireEvent.mouseDown(screen.getByRole('button', { name: 'Done' }))).toBe(false)
  })

  it('says when a press is given up', async () => {
    const onpress = vi.fn()
    render(DoneButton, { ondone: vi.fn(), onpress })
    await fireEvent.pointerCancel(screen.getByRole('button', { name: 'Done' }))
    expect(onpress).toHaveBeenCalledExactlyOnceWith(false)
  })
})
