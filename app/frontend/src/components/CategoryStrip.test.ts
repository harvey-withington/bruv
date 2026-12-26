import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { CategoryView } from '../lib/api/contract.gen'
import { drag } from '../lib/dnd.svelte'
import { DROP_END } from '../lib/reorder'
import CategoryStrip from './CategoryStrip.svelte'

const NOW = '2027-01-01T00:00:00Z'
const category: CategoryView = { id: 'todo', project_id: 'p1', name: 'To do', slug: 'to-do', position: 0, created_at: NOW, updated_at: NOW, cards: [] }

afterEach(() => (drag.target = null))

describe('CategoryStrip', () => {
  it('says its name and how many cards it holds, and opens on a press', async () => {
    const ontogglefold = vi.fn()
    render(CategoryStrip, { category, accepts: () => true, ondropcard: vi.fn(), ontogglefold })
    expect(screen.getByRole('region', { name: 'To do' })).toHaveTextContent('0')
    await userEvent.click(screen.getByRole('button', { name: 'Show the cards' }))
    expect(ontogglefold).toHaveBeenCalledOnce()
  })

  it('marks itself while a card held over it would land in it', async () => {
    render(CategoryStrip, { category, accepts: () => true, ondropcard: vi.fn(), ontogglefold: vi.fn() })
    drag.target = { zone: 'cards:todo', before: DROP_END }
    await vi.waitFor(() => expect(screen.getByRole('button')).toHaveClass('target'))
  })
})
