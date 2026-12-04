import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import ChipsField from './ChipsField.svelte'

function setup(values = ['Go', 'Svelte']) {
  const onchange = vi.fn()
  render(ChipsField, { values, label: 'Add an area of expertise', onchange })
  return { onchange, field: screen.getByRole('textbox', { name: 'Add an area of expertise' }) }
}

describe('ChipsField', () => {
  it('adds what is typed on Enter, or with the plus', async () => {
    const { onchange, field } = setup()
    await userEvent.type(field, ' Cooking {Enter}')
    expect(onchange).toHaveBeenLastCalledWith(['Go', 'Svelte', 'Cooking'])
    expect(field).toHaveValue('')
    await userEvent.type(field, 'Chess')
    await userEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(onchange).toHaveBeenLastCalledWith(['Go', 'Svelte', 'Chess'])
  })

  it('does not add a word twice, or nothing at all', async () => {
    const { onchange, field } = setup()
    await userEvent.type(field, 'svelte{Enter}')
    expect(onchange).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Add' })).toHaveProperty('disabled', true)
  })

  it('takes a chip off, and Escape empties the field', async () => {
    const { onchange, field } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Remove Go' }))
    expect(onchange).toHaveBeenLastCalledWith(['Svelte'])
    await userEvent.type(field, 'Che{Escape}')
    expect(field).toHaveValue('')
  })
})
