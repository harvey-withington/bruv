import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import { createRawSnippet } from 'svelte'
import { describe, expect, it, vi } from 'vitest'
import { block } from './blocks/fixtures'
import OptionsEditorDialog from './blocks/OptionsEditorDialog.svelte'
import Dialog from './Dialog.svelte'

const children = createRawSnippet(() => ({ render: () => '<p>Are you sure about this card</p>' }))

describe('Dialog', () => {
  it('is a labelled modal that holds focus', async () => {
    render(Dialog, { title: 'Move card', onclose: () => {}, children })
    const dialog = screen.getByRole('dialog', { name: 'Move card' })
    expect(dialog).toHaveAttribute('aria-modal', 'true')
    expect(dialog).toHaveTextContent('Are you sure about this card')
    await waitFor(() => expect(document.activeElement).toBe(dialog))
  })

  it('keeps its name when a heading stands in for the visible title', () => {
    const heading = createRawSnippet(() => ({ render: () => '<span>TASK</span>' }))
    render(Dialog, { title: 'Buy eggs', onclose: () => {}, children, heading })
    const dialog = screen.getByRole('dialog', { name: 'Buy eggs' })
    expect(dialog).toHaveTextContent('TASK')
    expect(screen.queryByRole('heading', { name: 'Buy eggs' })).toBeNull()
  })

  it('leaves the whole layout to the content when bare, keeping its name', () => {
    render(Dialog, { title: 'Buy eggs', onclose: () => {}, children, bare: true, size: 'card' })
    expect(screen.getByRole('dialog', { name: 'Buy eggs' })).toHaveTextContent('Are you sure about this card')
    expect(screen.queryByTitle('Close')).toBeNull()
  })

  it('moves when dragged by its title bar', async () => {
    render(Dialog, { title: 'Move card', onclose: () => {}, children })
    const dialog = screen.getByRole('dialog', { name: 'Move card' })
    const title = screen.getByText('Move card')
    const press = (type: string, target: EventTarget, x: number) => target.dispatchEvent(new PointerEvent(type, { bubbles: true, cancelable: true, pointerId: 1, pointerType: 'mouse', button: 0, clientX: x, clientY: 20 }))
    press('pointerdown', title, 10)
    press('pointermove', window, 60)
    press('pointerup', window, 60)
    expect(dialog.style.position).toBe('fixed')
    expect(dialog.style.left).toBe('50px')
  })

  it('closes on Escape, the close button and the backdrop', async () => {
    const onclose = vi.fn()
    render(Dialog, { title: 'Move card', onclose, children })
    await fireEvent.keyDown(document.body, { key: 'Escape' })
    const [backdrop, close] = screen.getAllByRole('button', { name: 'Close' })
    await fireEvent.click(close!)
    await fireEvent.click(backdrop!)
    expect(onclose).toHaveBeenCalledTimes(3)
  })

  it('leaves Escape to a field inside it that is being typed in', async () => {
    const onclose = vi.fn()
    render(OptionsEditorDialog, { block: block('select', '', { meta: { options: ['Small'] } }), onsave: vi.fn(), onclose })
    const field = screen.getByLabelText('New option')
    field.focus()
    await fireEvent.input(field, { target: { value: 'Large' } })
    await fireEvent.keyDown(field, { key: 'Escape' })
    expect(field).toHaveValue('')
    expect(onclose).not.toHaveBeenCalled()
    await fireEvent.keyDown(document.body, { key: 'Escape' })
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it('gives focus back to what opened it when it goes', async () => {
    const opener = document.createElement('button')
    document.body.appendChild(opener)
    opener.focus()
    const { unmount } = render(Dialog, { title: 'Move card', onclose: () => {}, children })
    await waitFor(() => expect(document.activeElement).not.toBe(opener))
    unmount()
    expect(document.activeElement).toBe(opener)
    opener.remove()
  })
})
