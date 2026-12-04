import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import TextBlock from './TextBlock.svelte'

describe('TextBlock', () => {
  it('shows its text as Markdown and saves an edit', async () => {
    const onchange = vi.fn()
    render(TextBlock, { block: block('text', 'Some *notes*'), onchange })
    await userEvent.click(screen.getByText('notes'))
    await userEvent.keyboard(' more{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: 'Some *notes* more' })
  })

  it('invites text when empty', () => {
    render(TextBlock, { block: block('text', ''), onchange: vi.fn() })
    expect(screen.getByRole('button', { name: 'Add some text…' })).toBeInTheDocument()
  })

  it('opens ready to type in when it was just added', () => {
    render(TextBlock, { block: block('text', '', { label: 'Notes' }), onchange: vi.fn(), fresh: true })
    expect(screen.getByLabelText('Notes')).toHaveFocus()
  })
})
