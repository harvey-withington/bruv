import { render, screen } from '@testing-library/svelte'
import { expect, it } from 'vitest'
import TypeBadge from './TypeBadge.svelte'

const type = { id: 'task', label: 'Task', color: 'rgb(0, 120, 0)', description: '', builtin: true }

it('shows a type by its label, in its colour', () => {
  render(TypeBadge, { id: 'task', type })
  expect(screen.getByText('Task')).toHaveClass('colored')
})

it('shows a type the vault no longer has by its id, and no type as None', () => {
  const { unmount } = render(TypeBadge, { id: 'recipe' })
  expect(screen.getByText('recipe')).toHaveStyle({ '--type': 'var(--text-muted)' })
  unmount()
  render(TypeBadge, { id: '' })
  expect(screen.getByText('None')).toBeInTheDocument()
})
