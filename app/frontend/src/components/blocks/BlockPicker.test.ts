import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import BlockPicker from './BlockPicker.svelte'

describe('BlockPicker', () => {
  it('offers every block type, and adds the one picked', async () => {
    const onpick = vi.fn()
    render(BlockPicker, { onpick })
    await userEvent.click(screen.getByRole('button', { name: 'Add a block' }))
    expect(screen.getAllByRole('menuitem')).toHaveLength(17)
    expect(screen.queryByRole('menuitem', { name: 'Image' })).toBeNull() // a picture goes in Media
    await userEvent.click(screen.getByRole('menuitem', { name: 'Toggle' }))
    expect(onpick).toHaveBeenCalledExactlyOnceWith('checkbox')
    expect(screen.queryByRole('menu')).toBeNull()
  })

  it('closes on Escape without adding', async () => {
    const onpick = vi.fn()
    render(BlockPicker, { onpick })
    await userEvent.click(screen.getByRole('button', { name: 'Add a block' }))
    await userEvent.keyboard('{Escape}')
    expect(screen.queryByRole('menu')).toBeNull()
    expect(onpick).not.toHaveBeenCalled()
  })
})
