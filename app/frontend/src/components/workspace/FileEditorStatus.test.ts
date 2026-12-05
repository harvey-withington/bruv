import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { DocumentSession, type ConflictChoice, type DocumentSource } from '../../lib/workspace/document.svelte'
import FileEditorStatus from './FileEditorStatus.svelte'

async function setup(source: Partial<DocumentSource> = {}, choice: ConflictChoice = 'keep') {
  const session = new DocumentSession(
    {
      open: async () => ({ content: 'one two', stamp: { hash: 'h1', size: 7 } }),
      stamp: async () => ({ hash: 'h1', size: 7 }),
      save: async () => ({ diverged: false, stamp: { hash: 'h2', size: 9 } }),
      ...source,
    },
    { resolveConflict: async () => choice },
    60_000,
  )
  await session.load()
  const onsave = vi.fn()
  render(FileEditorStatus, { session, format: 'Markdown', cursor: { line: 3, col: 7 }, onsave })
  return { session, onsave }
}

describe('FileEditorStatus', () => {
  it("is 1.0's status line: the format, the words, where the cursor is, and that the file is saved", async () => {
    await setup()
    expect(screen.getByText('Markdown')).toBeInTheDocument()
    expect(screen.getByText('2 words')).toBeInTheDocument()
    expect(screen.getByText('Ln 3, Col 7')).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Saved')
  })

  it('says one word in the singular, and that an edit is not saved yet', async () => {
    const { session } = await setup()
    session.edit('one')
    expect(await screen.findByText('1 word')).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Unsaved changes')
    session.dispose()
  })

  it('says why a save failed, and saves again when asked', async () => {
    const { session, onsave } = await setup({ save: async () => Promise.reject(new Error('disk full')) })
    session.edit('one two three')
    await session.flush()
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't save: disk full")
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(onsave).toHaveBeenCalledTimes(1)
  })

  it('says saving is paused after a change on disk was left unsettled', async () => {
    const { session, onsave } = await setup({ save: async () => ({ diverged: true, stamp: { hash: 'other', size: 1 } }) })
    session.edit('mine')
    await session.flush()
    expect(await screen.findByText('Autosave paused — the file changed on disk')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(onsave).toHaveBeenCalledTimes(1)
  })
})
