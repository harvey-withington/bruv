import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import AcceptedTypes from './AcceptedTypes.svelte'
import { cardTypes } from './cardFixtures'

function setup(accepted: string[] = []) {
  const onchange = vi.fn()
  render(AcceptedTypes, { cardTypes, accepted, onchange })
  return { onchange, button: screen.getByRole('button', { name: 'Accepted card types' }) }
}

describe('AcceptedTypes', () => {
  it('says whether the category takes any type or only some', () => {
    expect(setup().button.title).toBe('Takes cards of any type')
  })

  it('counts the types a limited category takes', () => {
    expect(setup(['task']).button.title).toBe('Takes only some card types: 1')
  })

  it('ticks a type on, keeping the types in their listed order', async () => {
    const { onchange, button } = setup(['reference'])
    await userEvent.click(button)
    await userEvent.click(screen.getByRole('checkbox', { name: 'Task' }))
    expect(onchange).toHaveBeenCalledWith(['task', 'reference'])
  })

  it('ticks a type off, and goes back to any type', async () => {
    const { onchange, button } = setup(['task'])
    await userEvent.click(button)
    await userEvent.click(screen.getByRole('checkbox', { name: 'Task' }))
    expect(onchange).toHaveBeenCalledWith([])
    await userEvent.click(screen.getByRole('button', { name: 'Take any type' }))
    expect(onchange).toHaveBeenLastCalledWith([])
  })

  it('has nothing to clear when any type is taken', async () => {
    const { button } = setup()
    await userEvent.click(button)
    expect(screen.getByRole('button', { name: 'Take any type' })).toHaveProperty('disabled', true)
  })
})
