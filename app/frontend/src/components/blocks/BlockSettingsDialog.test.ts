import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Block } from '../../lib/api/contract.gen'
import BlockSettingsDialog from './BlockSettingsDialog.svelte'

const block = (type: string, meta?: Record<string, unknown>): Block => ({ id: 'b1', type, label: 'Weight', key: 'weight', value: null, meta })

function setup(of: Block) {
  const onsave = vi.fn()
  const onclose = vi.fn()
  render(BlockSettingsDialog, { block: of, onsave, onclose })
  return { onsave, onclose }
}

describe('BlockSettingsDialog', () => {
  it('opens a number with its limits and unit, and saves what was typed', async () => {
    const { onsave } = setup(block('number', { min: 0, suffix: 'kg' }))
    expect(screen.getByRole('dialog', { name: 'Weight settings' })).toBeInTheDocument()
    expect(screen.getByLabelText('Smallest')).toHaveValue('0')
    expect(screen.getByLabelText('Unit')).toHaveValue('kg')
    await userEvent.type(screen.getByLabelText('Largest'), '120')
    await userEvent.clear(screen.getByLabelText('Unit'))
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(onsave).toHaveBeenCalledExactlyOnceWith({ meta: { min: 0, max: 120, suffix: undefined } })
  })

  it('saves on Enter in a field', async () => {
    const { onsave } = setup(block('number'))
    await userEvent.type(screen.getByLabelText('Unit'), '%{Enter}')
    expect(onsave).toHaveBeenCalledExactlyOnceWith({ meta: { min: undefined, max: undefined, suffix: '%' } })
  })

  it('refuses limits the wrong way round', async () => {
    const { onsave } = setup(block('number', { min: 5 }))
    await userEvent.type(screen.getByLabelText('Largest'), '1{Enter}')
    expect(screen.getByRole('alert')).toHaveTextContent("The smallest can't be more than the largest.")
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
    expect(onsave).not.toHaveBeenCalled()
  })

  it('gives a rating its number of stars', async () => {
    const { onsave } = setup(block('rating'))
    const stars = screen.getByLabelText('Stars')
    expect(stars).toHaveValue('5')
    await userEvent.clear(stars)
    await userEvent.type(stars, '8')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(onsave).toHaveBeenCalledExactlyOnceWith({ meta: { max: 8 } })
  })

  it('throws the draft away on Cancel', async () => {
    const { onsave, onclose } = setup(block('number'))
    await userEvent.type(screen.getByLabelText('Unit'), 'kg')
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalledOnce()
    expect(onsave).not.toHaveBeenCalled()
  })
})
