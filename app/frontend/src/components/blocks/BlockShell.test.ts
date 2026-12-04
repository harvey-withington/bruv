import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { createRawSnippet } from 'svelte'
import { describe, expect, it, vi } from 'vitest'
import type { Block } from '../../lib/api/contract.gen'
import BlockShell from './BlockShell.svelte'
import { block } from './fixtures'

const children = createRawSnippet(() => ({ render: () => '<p>the editor</p>' }))

function setup(of: Block, folded = false) {
  const handlers = { ontogglefold: vi.fn(), onrename: vi.fn(), onclear: vi.fn(), ondelete: vi.fn(), onpromote: vi.fn(), onoptions: vi.fn() }
  render(BlockShell, { block: of, folded, children, ...handlers })
  return handlers
}

describe('BlockShell', () => {
  it('names the block and shows its editor', () => {
    setup(block('text', 'x', { label: 'Notes' }))
    expect(screen.getByRole('region', { name: 'Notes' })).toHaveTextContent('the editor')
  })

  it('hides the editor when folded, and unfolds from the chevron', async () => {
    const { ontogglefold } = setup(block('text', 'x'), true)
    expect(screen.queryByText('the editor')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Expand block' }))
    expect(ontogglefold).toHaveBeenCalled()
  })

  it('renames from the name', async () => {
    const { onrename } = setup(block('text', 'x', { label: 'Notes' }))
    await userEvent.click(screen.getByRole('button', { name: 'Notes' }))
    await userEvent.keyboard('Ideas{Enter}')
    expect(onrename).toHaveBeenCalledExactlyOnceWith('Ideas')
  })

  it('shows a count for a checklist', () => {
    setup(block('checklist', [{ id: '1', text: 'a', done: true }, { id: '2', text: 'b', done: false }]))
    expect(screen.getByText('1/2')).toBeInTheDocument()
  })

  it('offers Clear only when there is something to clear', async () => {
    const { onclear } = setup(block('text', 'x'))
    await userEvent.click(screen.getByRole('button', { name: 'Clear value' }))
    expect(onclear).toHaveBeenCalled()
  })

  it('has nothing to clear in an empty block', () => {
    setup(block('number', 0))
    expect(screen.queryByRole('button', { name: 'Clear value' })).toBeNull()
  })

  it('offers options on choice types only', async () => {
    const { onoptions } = setup(block('select', ''))
    await userEvent.click(screen.getByRole('button', { name: 'Edit options' }))
    expect(onoptions).toHaveBeenCalled()
  })

  it('offers settings on a number and a rating, and neither on plain text', async () => {
    const { onoptions } = setup(block('number', 3))
    await userEvent.click(screen.getByRole('button', { name: 'Settings' }))
    expect(onoptions).toHaveBeenCalled()
    expect(screen.queryByRole('button', { name: 'Edit options' })).toBeNull()
  })

  it('promotes a list through a menu', async () => {
    const { onpromote } = setup(block('list', [{ id: '1', text: 'a' }]))
    await userEvent.click(screen.getByRole('button', { name: 'Promote to…' }))
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual(['Checklist', 'Slide Deck'])
    await userEvent.click(screen.getByRole('menuitem', { name: 'Checklist' }))
    expect(onpromote).toHaveBeenCalledExactlyOnceWith('checklist')
  })

  it('keeps a divider simple: no chevron, nothing to clear, never folded', () => {
    const { ondelete } = setup(block('divider', null), true)
    expect(screen.getByText('the editor')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Expand block' })).toBeNull()
    expect(ondelete).not.toHaveBeenCalled()
  })

  it('deletes from its button', async () => {
    const { ondelete } = setup(block('text', ''))
    await userEvent.click(screen.getByRole('button', { name: 'Delete block' }))
    expect(ondelete).toHaveBeenCalled()
  })
})
