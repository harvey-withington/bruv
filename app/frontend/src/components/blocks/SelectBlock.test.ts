import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import SelectBlock from './SelectBlock.svelte'

function setup(value: unknown, meta: Record<string, unknown> = { options: ['Small', 'Medium', 'Large'] }) {
  const onchange = vi.fn()
  render(SelectBlock, { block: block('select', value, { label: 'Size', meta }), onchange })
  return { onchange, open: () => userEvent.click(screen.getByRole('button', { expanded: false })) }
}

describe('SelectBlock', () => {
  it('shows a placeholder until something is picked, with nothing to clear', () => {
    setup('')
    expect(screen.getByRole('button', { name: 'Select…' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Clear selection' })).toBeNull()
  })

  it('picks one option and closes', async () => {
    const { onchange, open } = setup('Small')
    await open()
    expect(screen.getByRole('listbox', { name: 'Size' })).toBeInTheDocument()
    expect(screen.getByRole('option', { name: 'Small' })).toHaveAttribute('aria-selected', 'true')
    await userEvent.click(screen.getByRole('option', { name: 'Large' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: 'Large' })
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('clears what was picked', async () => {
    const { onchange } = setup('Small')
    await userEvent.click(screen.getByRole('button', { name: 'Clear selection' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: '' })
  })

  it('picks several when the block allows it, and stays open', async () => {
    const { onchange, open } = setup(['Small'], { options: ['Small', 'Medium'], multi: true })
    await open()
    await userEvent.click(screen.getByRole('option', { name: 'Medium' }))
    expect(onchange).toHaveBeenLastCalledWith({ value: ['Small', 'Medium'] })
    await userEvent.click(screen.getByRole('option', { name: 'Small' }))
    expect(onchange).toHaveBeenLastCalledWith({ value: [] })
    expect(screen.getByRole('listbox')).toBeInTheDocument()
  })

  it('shows several picks as chips that can be removed, and clears them all', async () => {
    const { onchange } = setup(['Small', 'Large'], { options: ['Small', 'Large'], multi: true })
    expect(screen.getAllByRole('listitem').map((chip) => chip.textContent?.trim())).toEqual(['Small', 'Large'])
    await userEvent.click(screen.getByRole('button', { name: 'Remove Small' }))
    expect(onchange).toHaveBeenLastCalledWith({ value: ['Large'] })
    await userEvent.click(screen.getByRole('button', { name: 'Clear selection' }))
    expect(onchange).toHaveBeenLastCalledWith({ value: [] })
  })

  it('says so when the block has no options', async () => {
    const { open } = setup('', {})
    await open()
    expect(screen.getByText('No options defined')).toBeInTheDocument()
  })

  it('closes on Escape, and lets the key go no further', async () => {
    const { open } = setup('')
    await open()
    expect(await fireEvent.keyDown(document.body, { key: 'Escape' })).toBe(false)
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('keeps showing a value that is no longer an option', () => {
    setup('Huge')
    expect(screen.getByRole('button', { name: 'Huge' })).toBeInTheDocument()
  })
})
