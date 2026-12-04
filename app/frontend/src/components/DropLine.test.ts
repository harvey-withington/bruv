import { render, screen } from '@testing-library/svelte'
import { afterEach, describe, expect, it } from 'vitest'
import { flushSync } from 'svelte'
import { drag } from '../lib/dnd.svelte'
import { DROP_END } from '../lib/reorder'
import DropLine from './DropLine.svelte'

afterEach(() => {
  drag.target = null
  drag.copy = false
})

describe('DropLine', () => {
  it('shows only while a drag would land exactly here', () => {
    render(DropLine, { zone: 'todo', before: 'b' })
    expect(screen.queryByTestId('drop-line')).toBeNull()

    drag.target = { zone: 'todo', before: 'b' }
    flushSync()
    expect(screen.getByTestId('drop-line')).toBeInTheDocument()

    drag.target = { zone: 'todo', before: DROP_END }
    flushSync()
    expect(screen.queryByTestId('drop-line')).toBeNull()

    drag.target = { zone: 'done', before: 'b' }
    flushSync()
    expect(screen.queryByTestId('drop-line')).toBeNull()
  })

  it('marks a copy', () => {
    drag.target = { zone: 'todo', before: 'b' }
    drag.copy = true
    render(DropLine, { zone: 'todo', before: 'b', axis: 'x' })
    expect(screen.getByTestId('drop-line')).toHaveClass('copy', 'x')
  })
})
