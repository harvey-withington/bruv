import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import SaveAsBar from './SaveAsBar.svelte'

function setup(busy = false) {
  const onsave = vi.fn()
  const oncancel = vi.fn()
  render(SaveAsBar, { original: 'notes.md', busy, onsave, oncancel })
  return { onsave, oncancel, field: screen.getByRole('textbox', { name: 'Save as' }) as HTMLInputElement }
}

describe('SaveAsBar', () => {
  it("offers 1.0's copy name, chosen up to the extension, and says what Save as does", () => {
    const { field } = setup()
    expect(field).toHaveValue('notes (copy).md')
    expect(field).toHaveFocus()
    expect([field.selectionStart, field.selectionEnd]).toEqual([0, 'notes (copy)'.length])
    expect(screen.getByText('Your edits go into the new attachment, and this one goes back to how it was when you opened it.')).toBeInTheDocument()
  })

  it('saves the typed name on Enter or Save copy', async () => {
    const { field, onsave } = setup()
    await userEvent.clear(field)
    await userEvent.type(field, 'draft{Enter}')
    expect(onsave).toHaveBeenLastCalledWith('draft')
    await userEvent.click(screen.getByRole('button', { name: 'Save copy' }))
    expect(onsave).toHaveBeenCalledTimes(2)
  })

  it('goes away on Escape or Cancel', async () => {
    const { oncancel } = setup()
    await fireEvent.keyDown(window, { key: 'Escape' })
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(oncancel).toHaveBeenCalledTimes(2)
  })

  it('says it is working while the copy is made', () => {
    setup(true)
    expect(screen.getByRole('button', { name: 'Working…' })).toBeDisabled()
    expect(screen.getByRole('textbox', { name: 'Save as' })).toBeDisabled()
  })
})
