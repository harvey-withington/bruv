import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import ColorSwatches from './ColorSwatches.svelte'

describe('ColorSwatches', () => {
  it('marks the colour chosen and hands over another when picked', async () => {
    const onpick = vi.fn()
    render(ColorSwatches, { colors: ['red', 'green'], value: 'red', label: 'Colour', onpick })
    expect(screen.getByRole('radiogroup', { name: 'Colour' })).toBeTruthy()
    expect(screen.getByRole('radio', { name: 'red' }).getAttribute('aria-checked')).toBe('true')
    await userEvent.click(screen.getByRole('radio', { name: 'green' }))
    expect(onpick).toHaveBeenCalledWith('green')
  })

  it('draws round swatches for a card type and square ones for a tag, as 1.0 did', () => {
    const { container } = render(ColorSwatches, { colors: ['red'], value: 'red', label: 'Type', onpick: vi.fn() })
    render(ColorSwatches, { colors: ['red'], value: '', label: 'Tag', onpick: vi.fn(), shape: 'square' })
    expect(container.querySelector('.color-palette')?.classList.contains('round')).toBe(true)
    expect(screen.getByRole('radiogroup', { name: 'Tag' }).classList.contains('square')).toBe(true)
  })
})
