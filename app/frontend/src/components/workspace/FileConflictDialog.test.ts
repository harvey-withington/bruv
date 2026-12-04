import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import FileConflictDialog from './FileConflictDialog.svelte'

function setup() {
  const onanswer = vi.fn()
  render(FileConflictDialog, { name: 'today.md', onanswer })
  return onanswer
}

describe('FileConflictDialog', () => {
  it('asks which version wins, and says what each answer does', () => {
    setup()
    expect(screen.getByRole('alertdialog', { name: 'today.md changed on disk' })).toBeInTheDocument()
    expect(screen.getAllByRole('listitem')).toHaveLength(3)
  })

  it.each([
    ['Reload', 'reload'],
    ['Overwrite', 'overwrite'],
    ['Keep editing', 'keep'],
  ])('answers %s', async (button, choice) => {
    const onanswer = setup()
    await userEvent.click(screen.getByRole('button', { name: button }))
    expect(onanswer).toHaveBeenCalledExactlyOnceWith(choice)
  })

  it('keeps both versions when it is closed any other way', async () => {
    const onanswer = setup()
    await fireEvent.keyDown(document.body, { key: 'Escape' })
    expect(onanswer).toHaveBeenCalledExactlyOnceWith('keep')
  })
})
