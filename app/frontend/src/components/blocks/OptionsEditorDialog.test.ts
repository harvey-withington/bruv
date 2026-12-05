import { fireEvent, render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import OptionsEditorDialog from './OptionsEditorDialog.svelte'

function setup(type = 'select', meta: Record<string, unknown> = { options: ['Small', 'Medium', 'Large'] }) {
  const onsave = vi.fn()
  const onclose = vi.fn()
  render(OptionsEditorDialog, { block: block(type, 'Small', { label: 'Size', meta }), onsave, onclose })
  const save = () => userEvent.click(screen.getByRole('button', { name: 'Save' }))
  return { onsave, onclose, save }
}

const shown = () => screen.queryAllByRole('listitem').map((row) => within(row).getAllByRole('button')[0]!.textContent)

describe('OptionsEditorDialog', () => {
  it('is named for the block, and lists its options with a count', () => {
    setup()
    expect(screen.getByRole('dialog', { name: 'Size' })).toBeInTheDocument()
    expect(shown()).toEqual(['Small', 'Medium', 'Large'])
    expect(screen.getByText('3 options')).toBeInTheDocument()
  })

  it('adds an option, ignoring one already there, and saves nothing until Save', async () => {
    const { onsave, save } = setup()
    await userEvent.type(screen.getByLabelText('New option'), 'Huge{Enter}Small{Enter}')
    expect(shown()).toEqual(['Small', 'Medium', 'Large', 'Huge'])
    expect(onsave).not.toHaveBeenCalled()
    await save()
    expect(onsave).toHaveBeenCalledExactlyOnceWith({ meta: { options: ['Small', 'Medium', 'Large', 'Huge'], multi: false } })
  })

  it('renames an option in place, keeping the old name when the new one is taken', async () => {
    const { save, onsave } = setup()
    await userEvent.dblClick(screen.getByRole('button', { name: 'Small' }))
    await userEvent.keyboard('Tiny{Enter}')
    await userEvent.click(screen.getAllByRole('button', { name: 'Rename option' })[1]!)
    await userEvent.keyboard('Large{Enter}')
    expect(shown()).toEqual(['Tiny', 'Medium', 'Large'])
    await save()
    expect(onsave.mock.lastCall![0].meta.options).toEqual(['Tiny', 'Medium', 'Large'])
  })

  it('cancels a rename on Escape without closing', async () => {
    const { onclose } = setup()
    await userEvent.dblClick(screen.getByRole('button', { name: 'Small' }))
    await userEvent.keyboard('Tiny{Escape}')
    expect(shown()).toEqual(['Small', 'Medium', 'Large'])
    expect(onclose).not.toHaveBeenCalled()
  })

  it('removes an option without asking, down to an empty list', async () => {
    setup('select', { options: ['Small'] })
    expect(screen.getByText('1 option')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Remove option' }))
    expect(screen.getByText('No options yet. Add one below.')).toBeInTheDocument()
    expect(screen.getByText('0 options')).toBeInTheDocument()
  })

  it('lets a select allow several picks', async () => {
    const { onsave, save } = setup()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Allow multiple selections' }))
    await save()
    expect(onsave.mock.lastCall![0].meta.multi).toBe(true)
  })

  it('lets a radio or checkbox group run across instead', async () => {
    const { onsave, save } = setup('radio')
    expect(screen.queryByRole('checkbox')).toBeNull()
    expect(screen.getByRole('button', { name: 'Vertical' })).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(screen.getByRole('button', { name: 'Horizontal' }))
    await save()
    expect(onsave).toHaveBeenCalledExactlyOnceWith({ meta: { options: ['Small', 'Medium', 'Large'], orientation: 'horizontal' } })
  })

  it('throws the draft away on Cancel or Escape', async () => {
    const { onsave, onclose } = setup()
    await userEvent.click(screen.getAllByRole('button', { name: 'Remove option' })[0]!)
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(await fireEvent.keyDown(document.body, { key: 'Escape' })).toBe(false)
    expect(onclose).toHaveBeenCalledTimes(2)
    expect(onsave).not.toHaveBeenCalled()
  })

  it('takes what is being typed and saves on Ctrl+Enter', async () => {
    const { onsave } = setup()
    await userEvent.type(screen.getByLabelText('New option'), 'Huge{Control>}{Enter}{/Control}')
    expect(onsave).toHaveBeenCalledExactlyOnceWith({ meta: { options: ['Small', 'Medium', 'Large', 'Huge'], multi: false } })
  })

  it('drags a row by itself, with no grip', () => {
    setup()
    const rows = screen.getAllByRole('listitem')
    expect(rows.every((row) => row.getAttribute('data-drag-kind') === 'option' && row.querySelector('.grip') === null)).toBe(true)
  })
})
