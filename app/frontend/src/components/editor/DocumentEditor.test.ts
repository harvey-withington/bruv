import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { WorkspaceSaveResult } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { DOCUMENT_PREFS_KEY } from '../../lib/editor/documentPrefs'
import { editorView, typeText } from '../../lib/editor/editor.fixtures'
import { session } from '../../lib/session.svelte'
import { toasts } from '../../lib/toast.svelte'
import type { DocumentSource, SavedAs } from '../../lib/workspace/document.svelte'
import DocumentEditor from './DocumentEditor.svelte'

const SCRIPT = 'Title: Brick\n\n# Act One\n\nINT. HOUSE - DAY\n= Brick wakes.\n\nBRICK\nMorning.\n'

function source(content: string, saveAs?: DocumentSource['saveAs']): DocumentSource {
  return {
    open: vi.fn(async () => ({ content, stamp: { hash: 'h1', size: content.length } })),
    stamp: vi.fn(async () => ({ hash: 'h1', size: content.length })),
    save: vi.fn(async (): Promise<WorkspaceSaveResult> => ({ diverged: false, stamp: { hash: 'h2', size: 1 } })),
    saveAs,
  }
}

function setup(path: string, content: string, extra: { saveAs?: DocumentSource['saveAs']; onsavedas?: (saved: SavedAs) => void } = {}) {
  const doc = source(content, extra.saveAs)
  const onclose = vi.fn()
  render(DocumentEditor, { source: doc, path, onclose, onsavedas: extra.onsavedas })
  return { doc, onclose }
}

beforeEach(() => {
  session.close()
  toasts.items = []
  localStorage.clear()
})
afterEach(() => confirmState.answer(false))

describe('DocumentEditor', () => {
  it('opens a Markdown file in CodeMirror, with its outline, preview and status line', async () => {
    setup('notes/plan.md', '# Plan\n\n## Week one\n\nWalk the dog.')
    expect(screen.getByRole('dialog', { name: 'plan.md' })).toBeInTheDocument()
    expect((await editorView('plan.md')).state.doc.toString()).toBe('# Plan\n\n## Week one\n\nWalk the dog.')
    expect(await screen.findByRole('button', { name: 'Week one' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Preview' })).toContainElement(screen.getByRole('heading', { name: 'Week one' }))
    expect(screen.getByText('Markdown')).toBeInTheDocument()
    expect(await screen.findByText('6 words')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Print' })).toBeNull()
  })

  it('opens a Fountain script as pages, counts the words a reader sees, and prints it', async () => {
    const print = vi.spyOn(window, 'print').mockImplementation(() => {
      expect(document.body).toHaveClass('printing-document')
    })
    setup('pilot.fountain', SCRIPT)
    await editorView('pilot.fountain')
    expect(screen.getByText('Fountain')).toBeInTheDocument()
    expect(await screen.findByRole('button', { name: /INT\. HOUSE - DAY/ })).toHaveTextContent('Brick wakes.')
    expect(await screen.findByText('5 words')).toBeInTheDocument()
    expect(screen.getByText('BRICK', { selector: '.fn-character' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Print' }))
    await waitFor(() => expect(print).toHaveBeenCalledTimes(1))
    window.dispatchEvent(new Event('afterprint'))
    expect(document.body).not.toHaveClass('printing-document')
    print.mockRestore()
  })

  it('remembers the layout for each format, and the outline', async () => {
    setup('notes/plan.md', '# Plan')
    await editorView('plan.md')
    await userEvent.click(screen.getByRole('button', { name: 'Edit' }))
    expect(screen.queryByRole('region', { name: 'Preview' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Outline' }))
    expect(screen.queryByRole('navigation', { name: 'Outline' })).toBeNull()
    expect(JSON.parse(localStorage.getItem(DOCUMENT_PREFS_KEY) ?? '')).toEqual({ layouts: { markdown: 'edit' }, outline: false })
  })

  it('has no outline for plain text, and keeps the editor (hidden) in Preview', async () => {
    localStorage.setItem(DOCUMENT_PREFS_KEY, JSON.stringify({ layouts: { plaintext: 'preview' }, outline: true }))
    setup('todo.txt', 'milk')
    await waitFor(() => expect(screen.getByRole('region', { name: 'Preview' })).toHaveTextContent('milk'))
    expect(screen.queryByRole('button', { name: 'Outline' })).toBeNull()
    expect(screen.getByRole('group', { name: 'Text of todo.txt', hidden: true }).parentElement).not.toBeVisible()
  })

  it('saves on Ctrl+S, and saves what was typed before it closes', async () => {
    const { doc, onclose } = setup('notes/plan.md', '# Plan')
    typeText(await editorView('plan.md'), '# Plans')
    await fireEvent.keyDown(window, { key: 's', ctrlKey: true })
    await waitFor(() => expect(doc.save).toHaveBeenCalledExactlyOnceWith('# Plans', 'h1'))
    typeText(await editorView('plan.md'), '# Plans!')
    await userEvent.click(screen.getByTitle('Close'))
    await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1))
    expect(doc.save).toHaveBeenLastCalledWith('# Plans!', 'h2')
  })

  it('saves a copy where the source can, and the original goes back as it was opened', async () => {
    const copy = source('# Plan')
    const saveAs = vi.fn(async (): Promise<SavedAs> => ({ source: copy, path: 'draft.md' }))
    const onsavedas = vi.fn()
    const { doc } = setup('plan.md', '# Plan', { saveAs, onsavedas })
    typeText(await editorView('plan.md'), '# Draft')
    await fireEvent.keyDown(window, { key: 's', ctrlKey: true })
    await userEvent.click(screen.getByRole('button', { name: 'Save as…' }))
    const field = screen.getByRole('textbox', { name: 'Save as' })
    expect(field).toHaveValue('plan (copy).md')
    await userEvent.clear(field)
    await userEvent.type(field, 'draft{Enter}')
    await waitFor(() => expect(onsavedas).toHaveBeenCalledExactlyOnceWith({ source: copy, path: 'draft.md' }))
    expect(saveAs).toHaveBeenCalledExactlyOnceWith('draft.md', '# Draft')
    expect(doc.save).toHaveBeenLastCalledWith('# Plan', 'h2')
  })

  it('says why a copy could not be made, and keeps the bar open', async () => {
    setup('plan.md', '# Plan', { saveAs: async () => Promise.reject(new Error('vault is read-only')), onsavedas: vi.fn() })
    await editorView('plan.md')
    await userEvent.click(screen.getByRole('button', { name: 'Save as…' }))
    await userEvent.click(screen.getByRole('button', { name: 'Save copy' }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't save the copy: vault is read-only"]))
    expect(screen.getByRole('textbox', { name: 'Save as' })).toBeInTheDocument()
  })

  it('throws away what could not be saved only when the user says so', async () => {
    const { doc, onclose } = setup('plan.md', '# Plan')
    vi.mocked(doc.save).mockRejectedValue(new Error('disk full'))
    typeText(await editorView('plan.md'), '# Plans')
    await userEvent.click(screen.getByTitle('Close'))
    await waitFor(() => expect(confirmState.pending?.message).toBe("Your changes to plan.md couldn't be saved. Close anyway and lose them?"))
    confirmState.answer(false)
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent("Couldn't save: disk full"))
    expect(onclose).not.toHaveBeenCalled()
  })
})
