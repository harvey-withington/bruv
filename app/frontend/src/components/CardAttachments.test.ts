import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { AttachmentDraft, Card, FileAttachment, RepoApi } from '../lib/api/contract.gen'
import { confirmState } from '../lib/confirm.svelte'
import { toasts } from '../lib/toast.svelte'
import CardAttachments from './CardAttachments.svelte'
import { card, openVault } from './cardFixtures'

const file = (id: string, name: string, mime: string, size = 1536): FileAttachment => ({ id, name, mime, size, added_at: '2027-01-01T00:00:00Z' })
const photo = file('att-1', 'photo.png', 'image/png')
const notes = file('att-2', 'notes.md', 'text/markdown', 12)

async function setup(attachments: FileAttachment[], repo: Partial<RepoApi> = {}) {
  const opened = await openVault({ card: card({ file_attachments: attachments }) }, repo)
  render(CardAttachments, { vault: opened.vault, detail: opened.vault.card! })
  return opened
}

beforeEach(() => {
  confirmState.answer(false)
  toasts.items = []
  vi.restoreAllMocks()
})

describe('CardAttachments', () => {
  it('lists each file with its size, and offers to attach when there are none', async () => {
    await setup([photo, notes])
    expect(screen.getByText('photo.png')).toBeInTheDocument()
    expect(screen.getByText('1.5 KB')).toBeInTheDocument()
    expect(screen.getByText('12 B')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Drop files here or click to attach' })).toBeInTheDocument()
  })

  it('attaches the files picked, one call each, and shows them', async () => {
    const createCardAttachment = vi.fn(async (_id: string, draft: AttachmentDraft): Promise<Card> => card({ file_attachments: [file('att-9', draft.name, 'text/plain', 5)] }))
    const { vault } = await setup([], { createCardAttachment })
    await userEvent.upload(screen.getByLabelText('Files to attach'), [new File(['hello'], 'a.txt', { type: 'text/plain' }), new File(['world'], 'b.txt', { type: 'text/plain' })])
    await waitFor(() => expect(createCardAttachment).toHaveBeenCalledTimes(2))
    expect(createCardAttachment).toHaveBeenCalledWith('c1', { name: 'a.txt', data: 'aGVsbG8=' })
    await waitFor(() => expect(vault.card?.card.file_attachments?.map((item) => item.name)).toEqual(['b.txt']))
  })

  it('attaches files dropped on it', async () => {
    const createCardAttachment = vi.fn(async (): Promise<Card> => card({ file_attachments: [photo] }))
    await setup([], { createCardAttachment })
    const dropped = new File(['x'], 'drop.txt', { type: 'text/plain' })
    await fireEvent.drop(screen.getByRole('region', { name: 'Attachments' }), { dataTransfer: { files: [dropped], types: ['Files'] } })
    await waitFor(() => expect(createCardAttachment).toHaveBeenCalledWith('c1', { name: 'drop.txt', data: 'eA==' }))
  })

  it('says which file could not be attached, and carries on with the rest', async () => {
    const createCardAttachment = vi.fn<RepoApi['createCardAttachment']>().mockRejectedValueOnce(new Error('too large')).mockResolvedValue(card({ file_attachments: [photo] }))
    await setup([], { createCardAttachment })
    await userEvent.upload(screen.getByLabelText('Files to attach'), [new File(['1'], 'big.bin'), new File(['2'], 'ok.bin')])
    await waitFor(() => expect(createCardAttachment).toHaveBeenCalledTimes(2))
    expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't attach big.bin: too large"])
  })

  it('asks before removing a file', async () => {
    const deleteCardAttachment = vi.fn(async (): Promise<Card> => card({ file_attachments: [notes] }))
    const { vault } = await setup([photo, notes], { deleteCardAttachment })
    await userEvent.click(screen.getByRole('button', { name: 'Remove photo.png' }))
    expect(confirmState.pending?.title).toBe('Remove the attachment "photo.png"?')
    expect(deleteCardAttachment).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(deleteCardAttachment).toHaveBeenCalledWith('c1', 'att-1'))
    await waitFor(() => expect(vault.card?.card.file_attachments).toEqual([notes]))
  })

  it('downloads through an address asked for at that moment', async () => {
    const opened = vi.spyOn(window, 'open').mockReturnValue(null)
    const getCardAttachmentURL = vi.fn(async () => '/repos/r1/attachments/c1/att-1?sig=x')
    await setup([photo], { getCardAttachmentURL })
    await userEvent.click(screen.getByRole('button', { name: 'Download photo.png' }))
    await waitFor(() => expect(opened).toHaveBeenCalledWith('/repos/r1/attachments/c1/att-1?sig=x', '_blank', 'noopener'))
  })

  it('opens a file to look at', async () => {
    await setup([photo], { getCardAttachmentURL: async () => '/signed' })
    await userEvent.click(screen.getByRole('button', { name: 'photo.png' }))
    expect(await screen.findByRole('dialog', { name: 'photo.png' })).toBeInTheDocument()
    expect(await screen.findByRole('img', { name: 'photo.png' })).toHaveAttribute('src', '/signed')
  })

  it('opens a text file in the document editor, from the pencil or its name', async () => {
    const getCardAttachmentText = vi.fn<RepoApi['getCardAttachmentText']>(async () => ({ content: '# Notes', stamp: { hash: 'h1', size: 7 } }))
    await setup([notes], { getCardAttachmentText })
    expect(screen.queryByRole('button', { name: 'Preview notes.md' })).toBeNull()
    const edit = screen.getByRole('button', { name: 'Open notes.md in editor' })
    expect(edit).toHaveAttribute('title', 'Open in editor')
    await userEvent.click(edit)
    expect(await screen.findByRole('dialog', { name: 'notes.md' })).toBeInTheDocument()
    await waitFor(() => expect(getCardAttachmentText).toHaveBeenCalledWith('c1', 'att-2'))
  })

  it('saves an edited text attachment back to it, and Save as adds a copy to the card', async () => {
    const updateCardAttachmentText = vi.fn<RepoApi['updateCardAttachmentText']>(async () => ({ diverged: false, stamp: { hash: 'h2', size: 9 } }))
    const createCardAttachment = vi.fn(async (_id: string, draft: AttachmentDraft): Promise<Card> => card({ file_attachments: [notes, file('att-3', draft.name, 'text/markdown', 2)] }))
    const { vault } = await setup([notes], { updateCardAttachmentText, createCardAttachment })
    const source = vault.attachmentDocument('att-2')!
    await source.save('# Notes kept', 'h1')
    expect(updateCardAttachmentText).toHaveBeenCalledWith('c1', 'att-2', { content: '# Notes kept', expected_hash: 'h1' })
    const saved = await source.saveAs!('notes (copy).md', 'hi')
    expect(createCardAttachment).toHaveBeenCalledWith('c1', { name: 'notes (copy).md', data: 'aGk=' })
    expect(saved.path).toBe('notes (copy).md')
    expect(vault.card?.card.file_attachments?.map((item) => item.name)).toEqual(['notes.md', 'notes (copy).md'])
  })

  it('previews a file that is not text, with its actions named for it', async () => {
    await setup([photo])
    expect(screen.getByRole('button', { name: 'Preview photo.png' })).toHaveAttribute('title', 'Preview')
    expect(screen.queryByRole('button', { name: 'Open photo.png in editor' })).toBeNull()
  })
})
