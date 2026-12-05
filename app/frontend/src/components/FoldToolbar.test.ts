import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import FoldToolbar from './FoldToolbar.svelte'

function setup(single: boolean) {
  const handlers = { onexpand: vi.fn(), oncollapse: vi.fn(), ontogglemode: vi.fn() }
  render(FoldToolbar, { label: 'Block controls', expandLabel: 'Expand all', collapseLabel: 'Collapse all', single, modeLabel: 'One at a time', modeHint: 'Open many', ...handlers })
  return handlers
}

describe('FoldToolbar', () => {
  it('is a named toolbar whose buttons do what they say', async () => {
    const { onexpand, oncollapse, ontogglemode } = setup(false)
    expect(screen.getByRole('toolbar', { name: 'Block controls' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Expand all' }))
    await userEvent.click(screen.getByRole('button', { name: 'Collapse all' }))
    await userEvent.click(screen.getByRole('button', { name: 'One at a time' }))
    expect([onexpand, oncollapse, ontogglemode].map((fn) => fn.mock.calls.length)).toEqual([1, 1, 1])
  })

  it('says whether only one is open at a time', () => {
    setup(true)
    const mode = screen.getByRole('button', { name: 'One at a time' })
    expect(mode).toHaveAttribute('aria-pressed', 'true')
    expect(mode).toHaveAttribute('title', 'Open many')
  })
})
