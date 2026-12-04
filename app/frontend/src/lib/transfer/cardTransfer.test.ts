import { beforeEach, describe, expect, it, vi } from 'vitest'
import { card, cardTypes, comment, NOW, openVault } from '../../components/cardFixtures'
import type { AttachmentDraft, Card, CardDraft, CardEdit, CommentDraft, FileAttachment, RepoApi } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { toasts } from '../toast.svelte'
import { withEdit } from '../vault.svelte'
import { parseCardDocument, type CardDocument } from './cardJson'
import { exportOpenCard, importCard, mergeIntoOpenCard, typeConflict } from './cardTransfer'

const attachment = (id: string, name: string, size = 2): FileAttachment => ({ id, name, mime: 'text/plain', size, added_at: NOW })
const labels = { mergedSuffix: '(Merged)', mergedHeading: 'Merged from imported card' }

function document(patch: Partial<CardDocument['card']> = {}, rest: Partial<CardDocument> = {}): CardDocument {
  return { format: 'bruv-card', version: 1, exported_at: NOW, card: { title: 'Theirs', description: '', type: 'task', tags: [], due_date: null, blocks: [], ...patch }, attachments: [], comments: [], ...rest }
}

beforeEach(() => (toasts.items = []))

describe('exportOpenCard', () => {
  it('embeds every attachment and the comments', async () => {
    const { vault } = await openVault(
      { card: card({ file_attachments: [attachment('att-1', 'list.txt')] }) },
      { getCardAttachmentURL: async (_card, id) => `/files/${id}`, listCardComments: async () => [comment('m1', 'Free range')] },
    )
    const read = vi.fn(async () => 'aGk=')
    const exported = await exportOpenCard(vault, read)
    expect(read).toHaveBeenCalledWith('/files/att-1')
    expect(exported?.attachments).toEqual([{ id: 'att-1', name: 'list.txt', mime: 'text/plain', size: 2, data: 'aGk=' }])
    expect(exported?.comments).toEqual([{ author: 'You', created_at: NOW, updated_at: NOW, text: 'Free range' }])
    expect(exported?.card.title).toBe('Buy eggs')
  })

  it('is null, with the reason shown, when an attachment has no address', async () => {
    const { vault } = await openVault({ card: card({ file_attachments: [attachment('att-1', 'list.txt')] }) }, { getCardAttachmentURL: async () => Promise.reject(new Error('gone')) })
    expect(await exportOpenCard(vault, async () => '')).toBeNull()
    expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't open that attachment: gone"])
  })

  it('rejects when the bytes cannot be read', async () => {
    const { vault } = await openVault({ card: card({ file_attachments: [attachment('att-1', 'list.txt')] }) }, { getCardAttachmentURL: async () => '/files/a' })
    await expect(exportOpenCard(vault, async () => Promise.reject(new Error('404')))).rejects.toThrow('404')
  })
})

/** A vault whose stubs keep the card as the calls change it. */
async function merging(start: Card, repo: Partial<RepoApi> = {}) {
  let current = start
  let nextId = 1
  const createCardAttachment = vi.fn(async (_id: string, draft: AttachmentDraft) => (current = { ...current, file_attachments: [...(current.file_attachments ?? []), attachment(`new-${nextId++}`, draft.name, atob(draft.data).length)] }))
  const updateCard = vi.fn(async (_id: string, edit: CardEdit) => (current = withEdit(current, edit)))
  const createCardComment = vi.fn(async (_id: string, draft: CommentDraft) => comment(`m-${nextId++}`, draft.text, { author: draft.author ?? 'You' }))
  const opened = await openVault({ card: start }, { createCardAttachment, updateCard, createCardComment, ...repo })
  return { ...opened, createCardAttachment, updateCard, createCardComment }
}

describe('mergeIntoOpenCard', () => {
  it('adds what the card lacks in one edit, and shows it on the card', async () => {
    const { vault, updateCard } = await merging(card({ description: 'Mine', tags: ['a'] }))
    const outcome = await mergeIntoOpenCard(vault, document({ description: 'Theirs', tags: ['b'], due_date: '2027-02-01', blocks: [{ id: 'x1', type: 'text', label: 'Notes', value: 'More' }] }), labels)
    expect(updateCard).toHaveBeenCalledTimes(1)
    expect(updateCard.mock.calls[0]![1]).toMatchObject({ tags: ['a', 'b'], description: 'Mine\n\n---\n\n**Merged from imported card**\n\nTheirs', due_date: '2027-02-01T00:00:00Z' })
    expect(vault.card?.card.blocks.map((block) => [block.label, block.value])).toEqual([['Notes', 'More']])
    expect(vault.card?.card.title).toBe('Buy eggs')
    expect(outcome).toMatchObject({ attachmentsAdded: 0, commentsAdded: 0, partial: false, summary: { blocksAdded: 1, tagsAdded: 1, descriptionChanged: true, dueDateSet: true } })
  })

  it('attaches the files the card lacks and points the merged blocks at the card\'s own copies', async () => {
    const { vault, createCardAttachment } = await merging(card({ file_attachments: [attachment('att-have', 'Have.txt', 2)] }))
    const outcome = await mergeIntoOpenCard(
      vault,
      document(
        { blocks: [{ id: 'x1', type: 'media', label: 'Media', value: [{ id: 'm1', url: 'attachment:old/a' }, { id: 'm2', url: 'attachment:old/b' }] }] },
        { attachments: [{ id: 'a', name: 'have.txt', mime: 'text/plain', size: 2, data: 'aGk=' }, { id: 'b', name: 'new.txt', mime: 'text/plain', size: 3, data: 'aGV5' }] },
      ),
      labels,
    )
    expect(createCardAttachment).toHaveBeenCalledTimes(1)
    expect(createCardAttachment).toHaveBeenCalledWith('c1', { name: 'new.txt', data: 'aGV5' })
    expect(vault.card?.card.blocks[0]?.value).toEqual([{ id: 'm1', url: 'attachment:c1/att-have' }, { id: 'm2', url: 'attachment:c1/new-1' }])
    expect(outcome).toMatchObject({ attachmentsAdded: 1, partial: false })
  })

  it('adds the comments the card lacks, with their authors', async () => {
    const { vault, createCardComment } = await merging(card(), { listCardComments: async () => [comment('m1', 'Free range', { author: 'Harv' })] })
    const comments = [{ author: 'Harv', created_at: NOW, text: ' Free range ' }, { author: 'Ada', created_at: NOW, text: 'Two dozen' }]
    const outcome = await mergeIntoOpenCard(vault, document({}, { comments }), labels)
    expect(createCardComment.mock.calls).toEqual([['c1', { author: 'Ada', text: 'Two dozen' }]])
    expect(vault.comments.map((item) => item.author)).toEqual(['Harv', 'Ada'])
    expect(outcome).toMatchObject({ commentsAdded: 1, partial: false })
  })

  it('carries on past an attachment or comment that fails, and says it was partial', async () => {
    const { vault, updateCard } = await merging(card(), { createCardAttachment: async () => Promise.reject(new Error('too big')), createCardComment: async () => Promise.reject(new Error('no')) })
    const outcome = await mergeIntoOpenCard(vault, document({ tags: ['b'] }, { attachments: [{ name: 'big.bin', mime: '', size: 9, data: 'aGk=' }, { name: 'bad.bin', mime: '', size: 1, data: '!!' }], comments: [{ author: 'Ada', created_at: NOW, text: 'Hi' }] }), labels)
    expect(updateCard).toHaveBeenCalledWith('c1', { tags: ['b'] })
    expect(outcome).toMatchObject({ attachmentsAdded: 0, commentsAdded: 0, partial: true })
    expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't attach big.bin: too big", "Couldn't post that comment: no"])
  })

  it('saves nothing when the card already has everything', async () => {
    const { vault, updateCard } = await merging(card({ tags: ['a'] }))
    const outcome = await mergeIntoOpenCard(vault, document({ tags: ['A'] }), labels)
    expect(updateCard).not.toHaveBeenCalled()
    expect(outcome?.summary.tagsAdded).toBe(0)
  })

  it('is null when the edit could not be saved, or no card is open', async () => {
    const { vault } = await merging(card(), { updateCard: async () => Promise.reject(new Error('disk full')) })
    expect(await mergeIntoOpenCard(vault, document({ tags: ['b'] }), labels)).toBeNull()
    expect(toasts.items[0]?.message).toBe("Couldn't merge that card: disk full")
    await vault.openCard(null)
    expect(await mergeIntoOpenCard(vault, document({ tags: ['b'] }), labels)).toBeNull()
  })
})

describe('typeConflict', () => {
  it('lets through a card with no type, and a type the vault has and the category takes', () => {
    expect(typeConflict('', ['task'], cardTypes)).toBeNull()
    expect(typeConflict('task', [], cardTypes)).toBeNull()
    expect(typeConflict('task', ['task'], cardTypes)).toBeNull()
  })

  it('says a type is unknown, or not taken, and what the card could be instead', () => {
    expect(typeConflict('recipe', [], cardTypes)).toEqual({ reason: 'unknown', choices: cardTypes })
    expect(typeConflict('recipe', ['task', 'gone'], cardTypes)).toEqual({ reason: 'unknown', choices: [cardTypes[0]] })
    expect(typeConflict('reference', ['task'], cardTypes)).toEqual({ reason: 'not_accepted', choices: [cardTypes[0]] })
  })
})

/** An API that makes card `new` and records what is done to it. */
function importing(repo: Partial<RepoApi> = {}) {
  let files: FileAttachment[] = []
  const created = (): Card => card({ id: 'new', title: 'made', blocks: [{ id: 'tpl', type: 'text', label: 'From the type', value: '' }], file_attachments: files })
  const calls = {
    createCard: vi.fn(async (_draft: CardDraft) => created()),
    createCardAttachment: vi.fn(async (_id: string, draft: AttachmentDraft) => {
      files = [...files, attachment(`copy-${files.length + 1}`, draft.name)]
      return created()
    }),
    updateCard: vi.fn(async (_id: string, _edit: CardEdit) => created()),
    applyCardType: vi.fn(async (_id: string, _type: string) => created()),
    createCardComment: vi.fn(async (_id: string, draft: CommentDraft) => comment('m', draft.text)),
    deleteCard: vi.fn(async (_id: string) => undefined),
  }
  return { api: mockBackend({ repo: { ...calls, ...repo } }).repo('r1').api, ...calls }
}

const options = { categoryId: 'todo', type: 'task', fallbackTitle: 'Imported card' }

describe('importCard', () => {
  it('makes the card in the category and writes its content in one edit', async () => {
    const { api, createCard, updateCard, applyCardType } = importing()
    const blocks = [{ id: 'b1', type: 'text', label: 'Notes', value: 'Hi' }]
    const outcome = await importCard(api, document({ title: ' Theirs ', description: 'About', tags: ['a'], due_date: '2027-02-01', blocks }), options)
    expect(createCard).toHaveBeenCalledWith({ title: 'Theirs', type: 'task', category_id: 'todo' })
    expect(updateCard).toHaveBeenCalledWith('new', { blocks, description: 'About', tags: ['a'], due_date: '2027-02-01T00:00:00Z' })
    expect(applyCardType).not.toHaveBeenCalled()
    expect(outcome).toEqual({ cardId: 'new', failedAttachments: [], failedComments: 0 })
  })

  it('names a card with no title, leaves it untyped when told to, and writes even no blocks', async () => {
    const { api, createCard, updateCard } = importing()
    await importCard(api, document({ title: '  ' }), { ...options, type: '' })
    expect(createCard).toHaveBeenCalledWith({ title: 'Imported card', type: undefined, category_id: 'todo' })
    expect(updateCard).toHaveBeenCalledWith('new', { blocks: [] })
  })

  it('adds the type\'s fields after the blocks, when asked', async () => {
    const { api, updateCard, applyCardType } = importing()
    await importCard(api, document(), { ...options, type: 'reference', addTypeFields: true })
    expect(applyCardType).toHaveBeenCalledWith('new', 'reference')
    expect(updateCard.mock.invocationCallOrder[0]!).toBeLessThan(applyCardType.mock.invocationCallOrder[0]!)
  })

  it('uploads the attachments first and points the blocks at the copies', async () => {
    const { api, createCardAttachment, updateCard } = importing()
    const blocks = [{ id: 'b1', type: 'media', label: 'Media', value: [{ id: 'm1', url: 'attachment:old/a2' }, { id: 'm2', url: 'attachment:old/lost' }] }]
    const attachments = [{ id: 'a1', name: 'one.txt', mime: 'text/plain', size: 2, data: 'aGk=' }, { id: 'a2', name: 'two.txt', mime: 'text/plain', size: 2, data: 'aGk=' }]
    await importCard(api, document({ blocks }, { attachments }), options)
    expect(createCardAttachment.mock.calls.map((call) => call[1])).toEqual([{ name: 'one.txt', data: 'aGk=' }, { name: 'two.txt', data: 'aGk=' }])
    expect(updateCard.mock.calls[0]![1].blocks?.[0]?.value).toEqual([{ id: 'm1', url: 'attachment:new/copy-2' }, { id: 'm2', url: 'attachment:old/lost' }])
  })

  it('restores the comments with their authors, and counts what could not be restored', async () => {
    const createCardAttachment = vi.fn(async () => Promise.reject(new Error('too big')))
    const createCardComment = vi.fn().mockResolvedValueOnce(comment('m', 'x')).mockRejectedValueOnce(new Error('no'))
    const { api } = importing({ createCardAttachment, createCardComment })
    const outcome = await importCard(api, document({}, { attachments: [{ name: 'big.bin', mime: '', size: 9, data: 'aGk=' }], comments: [{ author: 'Harv', created_at: NOW, text: 'One' }, { author: 'Ada', created_at: NOW, text: 'Two' }] }), options)
    expect(createCardComment.mock.calls[0]).toEqual(['new', { author: 'Harv', text: 'One' }])
    expect(outcome).toEqual({ cardId: 'new', failedAttachments: ['big.bin'], failedComments: 1 })
  })

  it('deletes the card again when its content cannot be written', async () => {
    const { api, deleteCard, createCardComment } = importing({ updateCard: async () => Promise.reject(new Error('disk full')) })
    await expect(importCard(api, document({}, { comments: [{ author: 'A', created_at: NOW, text: 'x' }] }), options)).rejects.toThrow('disk full')
    expect(deleteCard).toHaveBeenCalledWith('new')
    expect(createCardComment).not.toHaveBeenCalled()
  })

  it('makes nothing when the card cannot be created', async () => {
    const { api, deleteCard, updateCard } = importing({ createCard: async () => Promise.reject(new Error("Done doesn't take note cards")) })
    await expect(importCard(api, document(), options)).rejects.toThrow("doesn't take")
    expect(updateCard).not.toHaveBeenCalled()
    expect(deleteCard).not.toHaveBeenCalled()
  })

  it('imports a file v1 wrote', async () => {
    const { api, updateCard } = importing()
    const parsed = parseCardDocument('{"format":"bruv-card","version":1,"exported_at":"2026-09-01T00:00:00.000Z","card":{"title":"Old","description":"","type":"task","tags":[],"due_date":null,"blocks":[{"id":"blk-1","type":"list","label":"Steps","key":"","value":[{"id":"li-1","text":"One"}]}]},"attachments":[],"comments":[]}')
    if (!parsed.ok) throw new Error(parsed.error)
    await importCard(api, parsed.document, options)
    expect(updateCard).toHaveBeenCalledWith('new', { blocks: [{ id: 'blk-1', type: 'list', label: 'Steps', value: [{ id: 'li-1', text: 'One' }] }] })
  })
})
