import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import RatingBlock from './RatingBlock.svelte'

function setup(value: unknown, meta?: Record<string, unknown>) {
  const onchange = vi.fn()
  render(RatingBlock, { block: block('rating', value, { meta }), onchange })
  return { onchange }
}

describe('RatingBlock', () => {
  it('has five stars unless the block says otherwise', () => {
    setup(3)
    expect(screen.getByRole('group', { name: '3 of 5 stars' })).toHaveTextContent('3/5')
  })

  it('has as many stars as the block asks for, up to ten', () => {
    setup(2, { max: 30 })
    expect(screen.getAllByRole('button')).toHaveLength(10)
  })

  it('rates on a press, and clears on a press of the rating it has', async () => {
    const { onchange } = setup(3, { max: 4 })
    await userEvent.click(screen.getByRole('button', { name: 'Rate 4 of 4' }))
    expect(onchange).toHaveBeenLastCalledWith({ value: 4 })
    await userEvent.click(screen.getByRole('button', { name: 'Rate 3 of 4' }))
    expect(onchange).toHaveBeenLastCalledWith({ value: 0 })
  })
})
