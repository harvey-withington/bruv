import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { cardTypes } from './cardFixtures'
import CategoryTypeChecks from './CategoryTypeChecks.svelte'

function setup(accepted: string[]) {
  const onchange = vi.fn()
  render(CategoryTypeChecks, { cardTypes, accepted, onchange })
  return { onchange }
}

describe('CategoryTypeChecks', () => {
  it('says what the boxes mean', () => {
    setup([])
    expect(screen.getByText('Accepted Card Types')).toBeInTheDocument()
    expect(screen.getByText('Unchecked types cannot be pinned to this category. All checked = no restriction.')).toBeInTheDocument()
  })

  it('ticks every type while the category takes any, and unticking one takes the rest', async () => {
    const { onchange } = setup([])
    expect(screen.getByRole('checkbox', { name: 'Task' })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Reference' })).toBeChecked()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Task' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith(['reference'])
  })

  it('ticking the last one left goes back to any', async () => {
    const { onchange } = setup(['reference'])
    expect(screen.getByRole('checkbox', { name: 'Task' })).not.toBeChecked()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Task' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith([])
  })
})
