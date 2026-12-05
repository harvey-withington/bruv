import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { fountainOutline } from '../../lib/editor/formats/fountain'
import { markdownOutline } from '../../lib/editor/formats/markdown'
import DocumentOutline from './DocumentOutline.svelte'

describe('DocumentOutline', () => {
  it("lists the document's headings, marks the one the cursor is under, and goes to one when clicked", async () => {
    const onselect = vi.fn()
    render(DocumentOutline, { nodes: markdownOutline('# Plan\n\ntext\n\n## Week one\n\n## Week two'), cursorLine: 6, onselect })
    const outline = screen.getByRole('navigation', { name: 'Outline' })
    expect(outline).toHaveTextContent('Plan Week one Week two')
    expect(screen.getByRole('button', { name: 'Week one' })).toHaveAttribute('aria-current', 'location')
    await userEvent.click(screen.getByRole('button', { name: 'Week two' }))
    expect(onselect).toHaveBeenCalledExactlyOnceWith(7)
  })

  it("shows a scene's synopsis under it", () => {
    render(DocumentOutline, { nodes: fountainOutline('INT. HOUSE - DAY\n= Brick wakes.\n\nAction.'), cursorLine: 1, onselect: vi.fn() })
    expect(screen.getByRole('button', { name: /INT\. HOUSE - DAY/ })).toHaveTextContent('Brick wakes.')
  })

  it('says when there are no headings yet', () => {
    render(DocumentOutline, { nodes: [], cursorLine: 1, onselect: vi.fn() })
    expect(screen.getByText('No headings yet')).toBeInTheDocument()
  })
})
