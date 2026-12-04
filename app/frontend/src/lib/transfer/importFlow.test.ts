import { beforeEach, describe, expect, it, vi } from 'vitest'
import { card, openVault } from '../../components/cardFixtures'
import type { CardDraft, CategoryView, RepoApi } from '../api/contract.gen'
import * as download from '../download'
import { toasts } from '../toast.svelte'
import { CardImporter } from './importFlow.svelte'

const NOW = '2027-01-01T00:00:00Z'
const category = (accepted?: string[]): CategoryView => ({ id: 'todo', project_id: 'p1', name: 'To do', slug: 'to-do', position: 0, created_at: NOW, updated_at: NOW, accepted_types: accepted, cards: [] })
const cardFile = (patch: Record<string, unknown> = {}, rest: Record<string, unknown> = {}) => JSON.stringify({ format: 'bruv-card', version: 1, card: { title: 'Theirs', type: 'task', ...patch }, ...rest })

async function setup(text: string | null, repo: Partial<RepoApi> = {}) {
  vi.spyOn(download, 'pickTextFile').mockResolvedValue(text)
  const createCard = vi.fn(async (_draft: CardDraft) => card({ id: 'new' }))
  const updateCard = vi.fn(async () => card({ id: 'new' }))
  const { vault } = await openVault({}, { createCard, updateCard, ...repo })
  return { vault, importer: new CardImporter(), createCard, updateCard }
}

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
  vi.restoreAllMocks()
})

describe('CardImporter', () => {
  it('makes the card of the file picked, in the category, and says so', async () => {
    const { vault, importer, createCard } = await setup(cardFile())
    expect(await importer.run(vault, category())).toBe('new')
    expect(createCard).toHaveBeenCalledWith({ title: 'Theirs', type: 'task', category_id: 'todo' })
    expect(messages()).toEqual(['Card imported.'])
    expect(importer.busyCategoryId).toBeNull()
  })

  it('is busy in that category while the card is made', async () => {
    let finish = (): void => undefined
    const { vault, importer } = await setup(cardFile(), { createCard: () => new Promise((resolve) => (finish = () => resolve(card({ id: 'new' })))) })
    const running = importer.run(vault, category())
    await vi.waitFor(() => expect(importer.busyCategoryId).toBe('todo'))
    expect(await importer.run(vault, category())).toBeNull()
    finish()
    expect(await running).toBe('new')
    expect(importer.busyCategoryId).toBeNull()
  })

  it('makes nothing when no file is picked', async () => {
    const { vault, importer, createCard } = await setup(null)
    expect(await importer.run(vault, category())).toBeNull()
    expect(createCard).not.toHaveBeenCalled()
    expect(messages()).toEqual([])
  })

  it.each([
    ['{nope', "That file isn't valid JSON."],
    ['{"format":"other"}', "That file isn't a BRUV card file."],
    ['{"format":"bruv-card","version":2}', 'That card file was made by a newer version of BRUV.'],
    ['{"format":"bruv-card","version":1}', 'That file is missing its card.'],
    ['{"format":"bruv-card","version":1,"card":{}}', 'That card file is missing a title.'],
    ['{"format":"bruv-card","version":1,"card":{"title":"T","blocks":[{"id":"b","type":"hologram"}]}}', 'That card file has invalid or unknown blocks.'],
  ])('refuses %s, saying why', async (text, message) => {
    const { vault, importer, createCard } = await setup(text)
    expect(await importer.run(vault, category())).toBeNull()
    expect(messages()).toEqual([message])
    expect(createCard).not.toHaveBeenCalled()
  })

  it('asks what a card of an unknown type should be, before anything is made', async () => {
    const { vault, importer, createCard, updateCard } = await setup(cardFile({ type: 'recipe' }), { applyCardType: async () => card({ id: 'new' }) })
    const running = importer.run(vault, category())
    await vi.waitFor(() => expect(importer.question).not.toBeNull())
    expect(importer.question).toMatchObject({ typeName: 'recipe', categoryName: 'To do', reason: 'unknown' })
    expect(importer.question?.choices.map((type) => type.id)).toEqual(['task', 'reference'])
    expect(createCard).not.toHaveBeenCalled()
    importer.question?.onanswer({ type: 'reference', addTypeFields: true })
    expect(await running).toBe('new')
    expect(importer.question).toBeNull()
    expect(createCard).toHaveBeenCalledWith({ title: 'Theirs', type: 'reference', category_id: 'todo' })
    expect(updateCard).toHaveBeenCalledWith('new', { blocks: [] })
  })

  it('asks when the category does not take the type, calling it by its label', async () => {
    const { vault, importer, createCard } = await setup(cardFile({ type: 'reference' }))
    const running = importer.run(vault, category(['task']))
    await vi.waitFor(() => expect(importer.question).toMatchObject({ typeName: 'Reference', reason: 'not_accepted' }))
    expect(importer.question?.choices.map((type) => type.id)).toEqual(['task'])
    importer.question?.onanswer({ type: '', addTypeFields: false })
    await running
    expect(createCard).toHaveBeenCalledWith({ title: 'Theirs', type: undefined, category_id: 'todo' })
  })

  it('makes nothing when the question is called off', async () => {
    const { vault, importer, createCard } = await setup(cardFile({ type: 'recipe' }))
    const running = importer.run(vault, category())
    await vi.waitFor(() => expect(importer.question).not.toBeNull())
    importer.question?.onanswer(null)
    expect(await running).toBeNull()
    expect(createCard).not.toHaveBeenCalled()
    expect(messages()).toEqual([])
  })

  it('says so when some of the card could not be restored', async () => {
    const { vault, importer } = await setup(cardFile({}, { comments: [{ author: 'Ada', created_at: NOW, text: 'Hi' }] }), { createCardComment: async () => Promise.reject(new Error('no')) })
    expect(await importer.run(vault, category())).toBe('new')
    expect(messages()).toEqual(["Card imported, but some attachments or comments couldn't be restored."])
  })

  it('says why when the card could not be made', async () => {
    const { vault, importer } = await setup(cardFile({ title: '' }), { createCard: async () => Promise.reject(new Error('disk full')) })
    expect(await importer.run(vault, category())).toBeNull()
    expect(messages()).toEqual(["Couldn't import that card: disk full"])
    expect(importer.busyCategoryId).toBeNull()
  })

  describe('a Trello export', () => {
    const trelloCard = '{"id":"a","idBoard":"b","idList":"c","name":"From Trello"}'
    const made = (linked: string[]) => vi.fn(async () => ({ card: card({ id: 'trello' }), comments: 2, linked_attachments: linked }))

    it('is made a card of by the server, as the file stands', async () => {
      const createCardFromTrello = made([])
      const { vault, importer, createCard } = await setup(trelloCard, { createCardFromTrello })
      expect(await importer.run(vault, category(['task']))).toBe('trello')
      expect(createCardFromTrello).toHaveBeenCalledExactlyOnceWith('todo', { json: trelloCard })
      expect(createCard).not.toHaveBeenCalled()
      expect(messages()).toEqual(['Card imported.'])
      expect(importer.busyCategoryId).toBeNull()
    })

    it('says how many attachments were kept as links', async () => {
      const { vault, importer } = await setup(trelloCard, { createCardFromTrello: made(['a.png', 'b.pdf']) })
      expect(await importer.run(vault, category())).toBe('trello')
      expect(messages()).toEqual(["Card imported. Attachments that couldn't be downloaded and were kept as links: 2. To download them next time, give your Trello API key and token in Import from Trello, beside a stream's Add project."])
    })

    it("gives the server's reason when it is a board", async () => {
      const board = '{"id":"a","name":"Board","lists":[],"cards":[]}'
      const createCardFromTrello = vi.fn(async () => Promise.reject(new Error("that's a Trello board, not a single card: import it with Import from Trello on a stream")))
      const { vault, importer } = await setup(board, { createCardFromTrello })
      expect(await importer.run(vault, category())).toBeNull()
      expect(createCardFromTrello).toHaveBeenCalledExactlyOnceWith('todo', { json: board })
      expect(messages()).toEqual(["Couldn't import that card: that's a Trello board, not a single card: import it with Import from Trello on a stream"])
      expect(importer.busyCategoryId).toBeNull()
    })
  })
})
