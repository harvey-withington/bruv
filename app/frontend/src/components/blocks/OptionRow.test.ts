import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import OptionRow from './OptionRow.svelte'

function setup() {
  const onrename = vi.fn()
  const onremove = vi.fn()
  render(OptionRow, { text: 'Small', onrename, onremove })
  return { onrename, onremove }
}

describe('OptionRow', () => {
  it('renames on a double click, as 1.0', async () => {
    const { onrename } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Small' }))
    expect(screen.queryByLabelText('Option name')).toBeNull()
    await userEvent.dblClick(screen.getByRole('button', { name: 'Small' }))
    await userEvent.keyboard('Tiny{Enter}')
    expect(onrename).toHaveBeenCalledExactlyOnceWith('Tiny')
  })

  it('renames from the pencil and removes from the bin', async () => {
    const { onrename, onremove } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Rename option' }))
    await userEvent.keyboard('Wee{Enter}')
    expect(onrename).toHaveBeenCalledExactlyOnceWith('Wee')
    await userEvent.click(screen.getByRole('button', { name: 'Remove option' }))
    expect(onremove).toHaveBeenCalled()
  })
})
