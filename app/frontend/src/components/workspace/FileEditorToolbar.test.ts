import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import FileEditorToolbar, { type DocumentLayout } from './FileEditorToolbar.svelte'

function setup(unreachable = '') {
  const handlers = { onlayout: vi.fn<(layout: DocumentLayout) => void>(), onopenexternal: vi.fn(), onreveal: vi.fn(), onclose: vi.fn() }
  render(FileEditorToolbar, { path: 'notes/today.md', layout: 'split', saving: false, unreachable, ...handlers })
  return handlers
}

describe('FileEditorToolbar', () => {
  it("is 1.0's toolbar: the path, the layouts, the ways out to this computer and close", async () => {
    const { onlayout, onopenexternal, onreveal, onclose } = setup()
    expect(screen.getByText('notes/today.md')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Split' })).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(screen.getByRole('button', { name: 'Preview' }))
    expect(onlayout).toHaveBeenCalledExactlyOnceWith('preview')
    await userEvent.click(screen.getByRole('button', { name: 'Open in default app' }))
    await userEvent.click(screen.getByRole('button', { name: 'Reveal in file manager' }))
    await userEvent.click(screen.getByRole('button', { name: 'Close' }))
    expect([onopenexternal.mock.calls.length, onreveal.mock.calls.length, onclose.mock.calls.length]).toEqual([1, 1, 1])
  })

  it("keeps a way out this computer can't take visible, off, saying why", () => {
    setup('Only in the desktop app: the files have to be on this computer.')
    const open = screen.getByRole('button', { name: 'Open in default app' })
    expect(open).toBeDisabled()
    expect(open).toHaveAttribute('title', 'Only in the desktop app: the files have to be on this computer.')
  })
})
