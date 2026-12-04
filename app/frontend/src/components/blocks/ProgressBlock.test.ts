import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import ProgressBlock from './ProgressBlock.svelte'

function setup(value: unknown) {
  const onchange = vi.fn()
  const view = render(ProgressBlock, { block: block('progress', value, { label: 'Done' }), onchange })
  return { onchange, view, slider: screen.getByRole('slider', { name: 'Done' }) as HTMLInputElement }
}

describe('ProgressBlock', () => {
  it('shows how far along it is', () => {
    const { slider } = setup(40)
    expect(slider).toHaveValue('40')
    expect(screen.getByText('40%')).toBeInTheDocument()
  })

  it('keeps what it reads between 0 and 100', () => {
    const { view } = setup(250)
    expect(screen.getByText('100%')).toBeInTheDocument()
    view.unmount()
    setup('nonsense')
    expect(screen.getByText('0%')).toBeInTheDocument()
  })

  it('follows the slider as it moves, and saves when it is let go', async () => {
    const { onchange, slider } = setup(40)
    await fireEvent.input(slider, { target: { value: '65' } })
    expect(screen.getByText('65%')).toBeInTheDocument()
    expect(onchange).not.toHaveBeenCalled()
    await fireEvent.change(slider, { target: { value: '70' } })
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: 70 })
  })

  it('saves nothing when it is let go where it was', async () => {
    const { onchange, slider } = setup(40)
    await fireEvent.change(slider, { target: { value: '40' } })
    expect(onchange).not.toHaveBeenCalled()
  })
})
