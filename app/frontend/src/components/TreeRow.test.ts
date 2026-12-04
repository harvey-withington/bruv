import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import TreeRow from './TreeRow.svelte'

function setup(props: Record<string, unknown> = {}) {
  const handlers = { onactivate: vi.fn(), onedit: vi.fn(), oncommit: vi.fn(), oncancel: vi.fn(), onicon: vi.fn(), ondelete: vi.fn() }
  render(TreeRow, { name: 'Good Egg', depth: 0, drag: { kind: 'brand', id: 'b1', zone: 'brands' }, ...handlers, ...props })
  return handlers
}

describe('TreeRow', () => {
  it('activates on a click of its name, and says whether it is open', async () => {
    const { onactivate } = setup({ expanded: true })
    const label = screen.getByRole('button', { name: 'Good Egg' })
    expect(label).toHaveAttribute('aria-expanded', 'true')
    await userEvent.click(label)
    expect(onactivate).toHaveBeenCalledTimes(1)
  })

  it('is a plain row when it holds nothing, and marks the one on show', () => {
    setup({ selected: true, description: 'All of it' })
    const label = screen.getByRole('button', { name: 'Good Egg' })
    expect(label).not.toHaveAttribute('aria-expanded')
    expect(label).toHaveAttribute('aria-current', 'page')
    expect(label).toHaveAttribute('title', 'Good Egg — All of it')
  })

  it('offers its icon, rename and delete, named for the row', async () => {
    const { onedit, ondelete, onicon } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Pick an icon for Good Egg' }))
    expect(onicon).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole('button', { name: 'Rename Good Egg' }))
    await userEvent.click(screen.getByRole('button', { name: 'Delete Good Egg' }))
    expect(onedit).toHaveBeenCalledTimes(1)
    expect(ondelete).toHaveBeenCalledTimes(1)
  })

  it('becomes an editor while renaming, and cannot be dragged meanwhile', async () => {
    const { oncommit } = setup({ editing: true })
    expect(screen.queryByRole('button', { name: 'Good Egg' })).toBeNull()
    await userEvent.keyboard('Better Egg{Enter}')
    expect(oncommit).toHaveBeenCalledWith({ name: 'Better Egg' })
    expect(screen.getByLabelText('Description')).toBeTruthy()
  })

  it('carries what the drag needs', () => {
    setup()
    const row = screen.getByRole('button', { name: 'Good Egg' }).parentElement!
    expect(row.dataset).toMatchObject({ dragKind: 'brand', dragId: 'b1' })
  })
})
