import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import Stars from './Stars.svelte'

function setup(value = 2) {
  const onrate = vi.fn()
  render(Stars, { value, max: 5, onrate })
  return { onrate }
}

describe('Stars', () => {
  it('shows a star for each step and the rating in words and figures', () => {
    setup()
    expect(screen.getAllByRole('button')).toHaveLength(5)
    expect(screen.getByRole('group', { name: '2 of 5 stars' })).toHaveTextContent('2/5')
    expect(screen.getByRole('button', { name: 'Rate 2 of 5' })).toHaveAttribute('aria-pressed', 'true')
  })

  it('rates on a press', async () => {
    const { onrate } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Rate 4 of 5' }))
    expect(onrate).toHaveBeenCalledExactlyOnceWith(4)
  })

  it('clears when the current star is pressed again', async () => {
    const { onrate } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Rate 2 of 5' }))
    expect(onrate).toHaveBeenCalledExactlyOnceWith(0)
  })
})
