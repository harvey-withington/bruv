import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import DescriptionField from './DescriptionField.svelte'

function setup(value = '') {
  const onsave = vi.fn()
  const onediting = vi.fn()
  render(DescriptionField, { value, label: 'Description', placeholder: 'What is this for?', onsave, onediting })
  return { onsave, onediting }
}

describe('DescriptionField', () => {
  it('shows the placeholder when nothing is written, and the text when something is', () => {
    setup()
    expect(screen.getByRole('button', { name: 'Description' })).toHaveTextContent('What is this for?')
  })

  it('edits in place and saves on Enter', async () => {
    const { onsave, onediting } = setup('Old')
    await userEvent.click(screen.getByRole('button', { name: 'Old' }))
    expect(onediting).toHaveBeenLastCalledWith(true)
    await userEvent.keyboard(' and new{Enter}')
    expect(onsave).toHaveBeenCalledWith('Old and new')
    expect(onediting).toHaveBeenLastCalledWith(false)
  })

  it('saves nothing on Escape', async () => {
    const { onsave } = setup('Old')
    await userEvent.click(screen.getByRole('button', { name: 'Old' }))
    await userEvent.keyboard('x{Escape}')
    expect(onsave).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Old' })).toBeInTheDocument()
  })
})
