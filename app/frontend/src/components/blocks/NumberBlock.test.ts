import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import NumberBlock from './NumberBlock.svelte'

function setup(value: unknown, meta?: Record<string, unknown>) {
  const onchange = vi.fn()
  const view = render(NumberBlock, { block: block('number', value, { label: 'Weight', meta }), onchange })
  return { onchange, view, field: screen.getByRole('spinbutton', { name: 'Weight' }) as HTMLInputElement }
}

describe('NumberBlock', () => {
  it('shows the number with its limits and its unit', () => {
    const { field } = setup(12, { min: 0, max: 100, suffix: 'kg' })
    expect(field).toHaveValue(12)
    expect(field).toHaveAttribute('min', '0')
    expect(field).toHaveAttribute('max', '100')
    expect(screen.getByText('kg')).toBeInTheDocument()
  })

  it('saves on Enter, not on each key', async () => {
    const { onchange, field } = setup(12)
    await userEvent.clear(field)
    await userEvent.type(field, '250')
    expect(onchange).not.toHaveBeenCalled()
    await userEvent.keyboard('{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: 250 })
  })

  it('saves on leaving the field, and an emptied one as 0', async () => {
    const { onchange, field } = setup(12)
    await userEvent.clear(field)
    await userEvent.tab()
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: 0 })
  })

  it('saves nothing when the number is the same', async () => {
    const { onchange, field } = setup(0)
    await userEvent.clear(field)
    await userEvent.tab()
    expect(onchange).not.toHaveBeenCalled()
    expect(field).toHaveValue(0)
  })

  it('shows a number changed from elsewhere', async () => {
    const { view, field } = setup(12)
    await view.rerender({ block: block('number', 40, { label: 'Weight' }) })
    expect(field).toHaveValue(40)
  })
})
