import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import TagChip from './TagChip.svelte'

it('shows a tag in its colour', () => {
  render(TagChip, { look: { name: 'Bug', color: 'rgb(200, 0, 0)' } })
  expect(screen.getByText('Bug').parentElement).toHaveClass('colored')
  expect(screen.queryByRole('button')).toBeNull()
})

it('is plain without a colour, and can carry a remove button', async () => {
  const onremove = vi.fn()
  render(TagChip, { look: { name: 'later' }, onremove })
  expect(screen.getByText('later').parentElement).not.toHaveClass('colored')
  await userEvent.click(screen.getByRole('button', { name: 'Remove tag later' }))
  expect(onremove).toHaveBeenCalledTimes(1)
})
