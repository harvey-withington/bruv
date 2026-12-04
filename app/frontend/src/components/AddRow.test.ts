import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import AddRow from './AddRow.svelte'

function setup(singleLine = false) {
  const onadd = vi.fn()
  render(AddRow, { label: 'New item', placeholder: 'Add an item…', onadd, singleLine })
  return { onadd, field: screen.getByLabelText('New item') as HTMLTextAreaElement }
}

describe('AddRow', () => {
  it('adds on Enter and stays ready for the next', async () => {
    const { onadd, field } = setup()
    await userEvent.type(field, ' milk {Enter}eggs{Enter}')
    expect(onadd.mock.calls).toEqual([['milk'], ['eggs']])
    expect(field).toHaveFocus()
    expect(field).toHaveValue('')
  })

  it('takes a new line on Shift+Enter', async () => {
    const { onadd, field } = setup()
    await userEvent.type(field, 'one{Shift>}{Enter}{/Shift}two{Enter}')
    expect(onadd).toHaveBeenCalledExactlyOnceWith('one\ntwo')
  })

  it('ignores an empty field, and keeps the button off until there is text', async () => {
    const { onadd, field } = setup()
    expect(screen.getByRole('button', { name: 'Add' })).toBeDisabled()
    await userEvent.type(field, '   {Enter}')
    expect(onadd).not.toHaveBeenCalled()
  })

  it('adds from its button', async () => {
    const { onadd, field } = setup(true)
    await userEvent.type(field, 'https://a.example')
    await userEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(onadd).toHaveBeenCalledExactlyOnceWith('https://a.example')
  })

  it('empties on Escape while focused, and leaves Escape alone otherwise', async () => {
    const { field } = setup()
    await userEvent.type(field, 'draft')
    expect(await fireEvent.keyDown(field, { key: 'Escape' })).toBe(false) // consumed
    expect(field).toHaveValue('')
    expect(field).not.toHaveFocus()
    expect(await fireEvent.keyDown(document.body, { key: 'Escape' })).toBe(true)
  })

  it('keeps what was typed when focus leaves', async () => {
    const { onadd, field } = setup()
    await userEvent.type(field, 'draft')
    await userEvent.tab()
    expect(field).toHaveValue('draft')
    expect(onadd).not.toHaveBeenCalled()
  })
})
