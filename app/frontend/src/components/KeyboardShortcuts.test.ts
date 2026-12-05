import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import KeyboardShortcuts from './KeyboardShortcuts.svelte'

function setup() {
  const onclose = vi.fn()
  render(KeyboardShortcuts, { onclose })
  return { onclose }
}

describe('KeyboardShortcuts', () => {
  it('lists the shortcuts by where they work', () => {
    setup()
    const dialog = screen.getByRole('dialog', { name: 'Keyboard Shortcuts' })
    for (const group of ['Global', 'Board', 'Card Detail', 'Chat']) expect(screen.getByRole('heading', { name: group })).toBeInTheDocument()
    expect(dialog).toHaveTextContent(/Show keyboard shortcuts\s*\?/)
    expect(dialog).toHaveTextContent(/Toggle project AI chat\s*P\s*Toggle workspace\s*W/)
    expect(dialog).toHaveTextContent(/Duplicate card while dragging\s*Ctrl\s*\+\s*Drag/)
    expect(dialog).toHaveTextContent(/New line in chat\s*Shift\s*\+\s*Enter/)
  })

  it('narrows the list to what is typed, and says when nothing matches', async () => {
    setup()
    const search = screen.getByRole('textbox', { name: 'Search shortcuts...' })
    await vi.waitFor(() => expect(search).toHaveFocus())
    await userEvent.type(search, 'chat')
    expect(screen.getByText('Send chat message')).toBeInTheDocument()
    expect(screen.queryByText('Close card detail')).not.toBeInTheDocument()
    await userEvent.clear(search)
    await userEvent.type(search, 'zzz')
    expect(screen.getByText('No matching shortcuts found')).toBeInTheDocument()
  })

  it('closes on Escape and on its close button', async () => {
    const { onclose } = setup()
    await userEvent.keyboard('{Escape}')
    await userEvent.click(screen.getAllByRole('button', { name: 'Close' }).at(-1)!)
    expect(onclose).toHaveBeenCalledTimes(2)
  })
})
