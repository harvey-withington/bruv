import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import PlaceLink from './PlaceLink.svelte'

const place = { brand_id: 'b1', brand_name: 'Good Egg', stream_id: 's1', stream_name: 'Apps', project_id: 'p1', project_name: 'BRUV', category_id: 'todo', category_name: 'To do' }

describe('PlaceLink', () => {
  it('goes to the project when it can', async () => {
    const onshow = vi.fn()
    render(PlaceLink, { place, onshow })
    await userEvent.click(screen.getByRole('button', { name: 'Good Egg / Apps / BRUV / To do' }))
    expect(onshow).toHaveBeenCalled()
  })

  it('is only words when the project is gone', () => {
    render(PlaceLink, { place })
    expect(screen.queryByRole('button')).toBeNull()
    expect(screen.getByText('Good Egg / Apps / BRUV / To do')).toBeInTheDocument()
  })
})
