import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { viewport } from '../lib/viewport.svelte'
import InlineEdit from './InlineEdit.svelte'

function setup(props: Partial<{ value: string; multiline: boolean }> = {}) {
  const oncommit = vi.fn()
  const oncancel = vi.fn()
  render(InlineEdit, { value: 'Old', label: 'Name', oncommit, oncancel, ...props })
  return { oncommit, oncancel, field: screen.getByLabelText('Name') as HTMLInputElement | HTMLTextAreaElement }
}

afterEach(() => (viewport.layout = 'wide'))

describe('InlineEdit', () => {
  it('starts focused with the text selected', () => {
    const { field } = setup()
    expect(field).toHaveFocus()
    expect(field.selectionEnd).toBe(3)
  })

  it('commits the trimmed text on Enter', async () => {
    const { oncommit, oncancel } = setup()
    await userEvent.keyboard('  New name {Enter}')
    expect(oncommit).toHaveBeenCalledExactlyOnceWith('New name')
    expect(oncancel).not.toHaveBeenCalled()
  })

  it('cancels on Escape, whatever was typed, and lets the key go no further', async () => {
    const outer = vi.fn()
    window.addEventListener('keydown', outer)
    const { oncommit, oncancel } = setup()
    await userEvent.keyboard('typed{Escape}')
    expect(oncancel).toHaveBeenCalledTimes(1)
    expect(oncommit).not.toHaveBeenCalled()
    expect(outer.mock.calls.some(([event]) => (event as KeyboardEvent).key === 'Escape')).toBe(false)
    window.removeEventListener('keydown', outer)
  })

  it('commits when focus leaves', async () => {
    const { oncommit, field } = setup()
    await userEvent.keyboard('Changed')
    await fireEvent.blur(field)
    expect(oncommit).toHaveBeenCalledExactlyOnceWith('Changed')
  })

  it('counts an unchanged value as no edit at all', async () => {
    const { oncommit, oncancel } = setup()
    await userEvent.keyboard('{Enter}')
    expect(oncommit).not.toHaveBeenCalled()
    expect(oncancel).toHaveBeenCalledTimes(1)
  })

  it('takes Shift+Enter as a newline in a multiline edit, and Enter as commit', async () => {
    const { oncommit } = setup({ multiline: true, value: '' })
    await userEvent.keyboard('one{Shift>}{Enter}{/Shift}two{Enter}')
    expect(oncommit).toHaveBeenCalledExactlyOnceWith('one\ntwo')
  })

  it('on a phone, Enter in a multiline edit is a newline and Done commits', async () => {
    viewport.layout = 'phone'
    const { oncommit } = setup({ multiline: true, value: '' })
    await userEvent.keyboard('one{Enter}two')
    expect(oncommit).not.toHaveBeenCalled()
    await fireEvent.pointerDown(screen.getByRole('button', { name: 'Done' }))
    expect(oncommit).toHaveBeenCalledExactlyOnceWith('one\ntwo')
  })
})
