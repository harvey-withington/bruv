import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import MarkdownField from './MarkdownField.svelte'

function setup(value = 'Some **prose**') {
  const onsave = vi.fn()
  render(MarkdownField, { value, label: 'Notes', placeholder: 'Add notes…', onsave })
  return { onsave }
}

describe('MarkdownField', () => {
  it('shows the text as Markdown, or a placeholder when there is none', () => {
    setup()
    expect(screen.getByText('prose').tagName).toBe('STRONG')
  })

  it('offers no way to see more when uncapped: it all shows', () => {
    render(MarkdownField, { value: 'Long\n\n'.repeat(60), label: 'Description', placeholder: '', onsave: vi.fn(), capped: false })
    expect(screen.getByTitle('Click to edit: Description')).not.toHaveClass('capped')
    expect(screen.queryByRole('button', { name: 'Show full content' })).toBeNull()
  })

  it('shows a placeholder when there is no text', () => {
    setup('')
    expect(screen.getByRole('button', { name: 'Add notes…' })).toBeInTheDocument()
  })

  it('edits on a click and saves on Enter, keeping the text as typed', async () => {
    const { onsave } = setup('Old')
    await userEvent.click(screen.getByText('Old'))
    await userEvent.keyboard(' and new {Enter}')
    expect(onsave).toHaveBeenCalledExactlyOnceWith('Old and new ')
    expect(screen.queryByLabelText('Notes')).toBeNull()
  })

  it('edits from the keyboard and cancels on Escape', async () => {
    const { onsave } = setup('Old')
    screen.getByRole('button').focus()
    await userEvent.keyboard('{Enter}typed{Escape}')
    expect(onsave).not.toHaveBeenCalled()
    expect(screen.getByText('Old')).toBeInTheDocument()
  })

  it('ticks a task without opening the editor', async () => {
    const { onsave } = setup('- [ ] call')
    await userEvent.click(screen.getByRole('checkbox'))
    expect(onsave).toHaveBeenCalledExactlyOnceWith('- [x] call')
    expect(screen.queryByLabelText('Notes')).toBeNull()
  })

  it('offers to show long text in full', async () => {
    const height = vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(900)
    setup('long')
    await userEvent.click(await screen.findByRole('button', { name: 'Show full content' }))
    expect(screen.getByRole('button', { name: 'Collapse' })).toBeInTheDocument()
    height.mockRestore()
  })
})
