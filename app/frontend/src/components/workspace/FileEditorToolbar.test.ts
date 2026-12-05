import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { DocumentLayout } from '../../lib/editor/documentPrefs'
import FileEditorToolbar from './FileEditorToolbar.svelte'

function workspaceFile(unreachable = '') {
  const handlers = { onlayout: vi.fn<(layout: DocumentLayout) => void>(), onopenexternal: vi.fn(), onreveal: vi.fn(), onclose: vi.fn(), ontoggleoutline: vi.fn() }
  render(FileEditorToolbar, { path: 'notes/today.md', layout: 'split', saving: false, outline: true, unreachable, ...handlers })
  return handlers
}

describe('FileEditorToolbar', () => {
  it("is 1.0's toolbar: the outline, the path, the layouts, the ways out to this computer and close", async () => {
    const { onlayout, onopenexternal, onreveal, onclose, ontoggleoutline } = workspaceFile()
    expect(screen.getByText('notes/today.md')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Outline' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Split' })).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(screen.getByRole('button', { name: 'Preview' }))
    expect(onlayout).toHaveBeenCalledExactlyOnceWith('preview')
    await userEvent.click(screen.getByRole('button', { name: 'Outline' }))
    await userEvent.click(screen.getByRole('button', { name: 'Open in default app' }))
    await userEvent.click(screen.getByRole('button', { name: 'Reveal in file manager' }))
    await userEvent.click(screen.getByRole('button', { name: 'Close' }))
    expect([ontoggleoutline, onopenexternal, onreveal, onclose].map((handler) => handler.mock.calls.length)).toEqual([1, 1, 1, 1])
  })

  it('has no Print or Save as where the document has neither', () => {
    workspaceFile()
    expect(screen.queryByRole('button', { name: 'Print' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Save as…' })).toBeNull()
  })

  it("keeps a way out this computer can't take visible, off, saying why", () => {
    workspaceFile('Only in the desktop app: the files have to be on this computer.')
    const open = screen.getByRole('button', { name: 'Open in default app' })
    expect(open).toBeDisabled()
    expect(open).toHaveAttribute('title', 'Only in the desktop app: the files have to be on this computer.')
  })

  it("offers Print and Save as where the document has them, and no ways out for a card's attachment", async () => {
    const onprint = vi.fn()
    const onsaveas = vi.fn()
    render(FileEditorToolbar, { path: 'script.fountain', layout: 'edit', saving: false, onlayout: vi.fn(), onclose: vi.fn(), onprint, onsaveas })
    await userEvent.click(screen.getByRole('button', { name: 'Print' }))
    await userEvent.click(screen.getByRole('button', { name: 'Save as…' }))
    expect([onprint.mock.calls.length, onsaveas.mock.calls.length]).toEqual([1, 1])
    expect(screen.queryByRole('button', { name: 'Outline' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Open in default app' })).toBeNull()
  })
})
