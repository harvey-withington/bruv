import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import ToggleBlock from './ToggleBlock.svelte'

function setup(value: unknown) {
  const onchange = vi.fn()
  render(ToggleBlock, { block: block('checkbox', value, { label: 'Paid' }), onchange })
  return { onchange, toggle: screen.getByRole('switch', { name: 'Paid' }) }
}

describe('ToggleBlock', () => {
  it('says No while off, and turns on', async () => {
    const { onchange, toggle } = setup(false)
    expect(toggle).not.toBeChecked()
    expect(toggle).toHaveTextContent('No')
    await userEvent.click(toggle)
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: true })
  })

  it('says Yes while on, and turns off', async () => {
    const { onchange, toggle } = setup(true)
    expect(toggle).toBeChecked()
    expect(toggle).toHaveTextContent('Yes')
    await userEvent.click(toggle)
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: false })
  })

  it('reads anything but true as off', () => {
    expect(setup('yes').toggle).not.toBeChecked()
  })
})
