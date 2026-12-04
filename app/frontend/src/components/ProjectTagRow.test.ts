import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import ProjectTagRow from './ProjectTagRow.svelte'

function setup(count = 3) {
  const onedit = vi.fn()
  const ondelete = vi.fn()
  render(ProjectTagRow, { tag: { id: 't1', name: 'Urgent', color: '#eb5a46' }, count, onedit, ondelete })
  return { onedit, ondelete }
}

describe('ProjectTagRow', () => {
  it('shows the tag and how many cards carry it', () => {
    setup()
    expect(screen.getByText('Urgent')).toBeInTheDocument()
    expect(screen.getByText('Cards: 3')).toBeInTheDocument()
  })

  it('says a tag no card carries is unused', () => {
    setup(0)
    expect(screen.getByText('Unused')).toBeInTheDocument()
  })

  it('renames on Enter, and leaves the name alone on Escape or when emptied', async () => {
    const { onedit } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Rename tag Urgent' }))
    await userEvent.keyboard('Now{Escape}')
    await userEvent.click(screen.getByRole('button', { name: 'Rename tag Urgent' }))
    await userEvent.keyboard('{Backspace}{Enter}')
    expect(onedit).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Rename tag Urgent' }))
    await userEvent.keyboard('Now{Enter}')
    expect(onedit).toHaveBeenCalledExactlyOnceWith({ name: 'Now' })
  })

  it('keeps the colour when the one it has is picked again', async () => {
    const { onedit } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Change colour of Urgent' }))
    await userEvent.click(screen.getByRole('radio', { name: '#eb5a46' }))
    expect(onedit).not.toHaveBeenCalled()
    expect(screen.queryByRole('radiogroup')).toBeNull()
  })

  it('opens the icon picker, and hands the delete to its owner', async () => {
    const { ondelete } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Change icon of Urgent' }))
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    await userEvent.click(screen.getByRole('button', { name: 'Delete tag Urgent' }))
    expect(ondelete).toHaveBeenCalledOnce()
  })
})
