import { render, screen, waitFor } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import type { DocumentSource } from '../lib/workspace/document.svelte'
import AttachmentDocumentViewer from './AttachmentDocumentViewer.svelte'

function setup(source: Partial<DocumentSource> = {}) {
  const open = vi.fn<DocumentSource['open']>(async () => ({ content: '# Notes', stamp: { hash: 'h1', size: 7 } }))
  const full: DocumentSource = {
    open,
    stamp: async () => ({ hash: 'h1', size: 7 }),
    save: async () => ({ diverged: false, stamp: { hash: 'h2', size: 9 } }),
    ...source,
  }
  render(AttachmentDocumentViewer, { name: 'notes.md', source: full, onclose: vi.fn() })
  return { open }
}

describe('AttachmentDocumentViewer', () => {
  it('opens the attachment in the document editor, by its name, with no ways out to a folder', async () => {
    const { open } = setup()
    expect(screen.getByRole('dialog', { name: 'notes.md' })).toBeInTheDocument()
    await waitFor(() => expect(open).toHaveBeenCalled())
    expect(screen.queryByRole('button', { name: 'Reveal in file manager' })).toBeNull()
  })

  it('says why an attachment could not be opened', async () => {
    setup({ open: async () => Promise.reject(new Error('not text')) })
    expect(await screen.findByRole('alert')).toHaveTextContent('not text')
  })
})
