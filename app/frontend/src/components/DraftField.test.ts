import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import DraftField from './DraftField.svelte'

function setup(value = 'Sunset', props: { multiline?: boolean; type?: 'text' | 'url' | 'number' } = {}) {
  const oncommit = vi.fn()
  const view = render(DraftField, { value, label: 'Caption', oncommit, ...props })
  return { oncommit, view, field: screen.getByLabelText('Caption') as HTMLInputElement }
}

describe('DraftField', () => {
  it('commits the trimmed text on Enter, and only once when the field is then left', async () => {
    const { oncommit, field } = setup()
    await userEvent.clear(field)
    await userEvent.type(field, ' Dawn {Enter}')
    await userEvent.tab()
    expect(oncommit).toHaveBeenCalledExactlyOnceWith('Dawn')
  })

  it('commits on leaving the field, and not at all when nothing changed', async () => {
    const { oncommit, field } = setup()
    await userEvent.click(field)
    await userEvent.tab()
    expect(oncommit).not.toHaveBeenCalled()
    await userEvent.type(field, 's')
    await userEvent.tab()
    expect(oncommit).toHaveBeenCalledExactlyOnceWith('Sunsets')
  })

  it('puts the text back on Escape, and lets the key go no further', async () => {
    const { oncommit, field } = setup()
    await userEvent.type(field, ' over the bay')
    expect(await fireEvent.keyDown(field, { key: 'Escape' })).toBe(false)
    expect(field).toHaveValue('Sunset')
    expect(field).not.toHaveFocus()
    expect(oncommit).not.toHaveBeenCalled()
  })

  it('leaves Escape alone while it is not being typed in', async () => {
    const { field } = setup()
    expect(await fireEvent.keyDown(field, { key: 'Escape' })).toBe(true)
  })

  it('commits on Ctrl+Enter and passes the key on', async () => {
    const { oncommit, field } = setup()
    await userEvent.type(field, 's')
    const passedOn = vi.fn()
    window.addEventListener('keydown', passedOn)
    await userEvent.keyboard('{Control>}{Enter}{/Control}')
    window.removeEventListener('keydown', passedOn)
    expect(oncommit).toHaveBeenCalledExactlyOnceWith('Sunsets')
    expect(passedOn.mock.calls.some(([event]) => (event as KeyboardEvent).key === 'Enter')).toBe(true)
  })

  it('takes a new line on Shift+Enter in a multiline field', async () => {
    const { oncommit, field } = setup('', { multiline: true })
    await userEvent.type(field, 'one{Shift>}{Enter}{/Shift}two{Enter}')
    expect(oncommit).toHaveBeenCalledExactlyOnceWith('one\ntwo')
  })

  it('shows a value changed from outside, unless it is being typed in', async () => {
    const { view, field } = setup()
    await view.rerender({ value: 'Dusk' })
    expect(field).toHaveValue('Dusk')
    await userEvent.type(field, ' falls')
    await view.rerender({ value: 'Noon' })
    expect(field).toHaveValue('Dusk falls')
  })
})
