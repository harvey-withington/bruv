import { beforeEach, describe, expect, it } from 'vitest'
import { installChrome, installFetch, result, type Call } from '../testing/chrome'
import { job, settings } from '../testing/fixtures'
import { completeCapture, createCapture, createDeck, deckOf, deleteCard, findCards, getCapturePrefs, listCategories, listPendingCaptures, listRepos } from './bruv'

beforeEach(() => {
  installChrome()
})

/** Answers each JSON-RPC method with what `answers` holds for it. */
function server(answers: Record<string, unknown>): Call[] {
  return installFetch((call) => {
    const method = (call.body as { method?: string }).method ?? ''
    return method in answers ? result(answers[method]) : { body: { error: { code: -32601, message: 'no such method' } } }
  })
}

const params = (call: Call | undefined): unknown => (call?.body as { params?: unknown }).params

describe('the vaults and their categories', () => {
  it('offers the vaults that are switched on', async () => {
    server({ ListRepos: [{ id: 'r1', name: 'Home', path: 'C:\\vaults\\home' }, { id: 'r2', name: 'Old', path: 'C:\\old', disabled: true }] })
    expect(await listRepos(settings())).toEqual([{ id: 'r1', name: 'Home' }])
  })

  it('lists every category with the path to it', async () => {
    server({
      GetTree: {
        brands: [
          { id: 'b1', name: 'Good Egg', streams: [{ id: 's1', name: 'Apps', projects: [{ id: 'p1', name: 'BRUV', categories: [{ id: 'k1', name: 'To do' }, { id: 'k2', name: 'Done' }] }] }] },
          { id: 'b2', name: 'Empty', streams: [] },
        ],
      },
    })
    expect(await listCategories(settings())).toEqual([
      { categoryId: 'k1', breadcrumb: 'Good Egg › Apps › BRUV › To do' },
      { categoryId: 'k2', breadcrumb: 'Good Egg › Apps › BRUV › Done' },
    ])
  })

  it('reads the vault’s capture preferences, with triggers always there', async () => {
    server({ GetCapturePrefs: { videoMode: 'fit' } })
    expect(await getCapturePrefs(settings())).toEqual({ videoMode: 'fit', triggers: {} })
  })
})

describe('captures', () => {
  it('sends a clip with where it goes: its category, its title and its deck', async () => {
    const calls = installFetch(() => ({ body: { cardId: 'c1', slideAppended: true, pending: false } }))
    const deck = { cardID: 'deck', blockID: 'blk', name: 'Show' }
    const sent = job({ includeInDeck: true, title: 'Mine', media: [{ name: 'twitter-1.jpg', base64: 'AAAA', kind: 'image' }], linkMedia: [{ url: 'https://v', kind: 'video' }], avatarName: 'a.jpg', avatarBase64: 'BBBB' })
    expect(await createCapture(settings({ deckTarget: deck, categoryID: 'k1' }), sent)).toMatchObject({ cardId: 'c1', slideAppended: true })
    expect(calls[0]?.url).toMatch(/\/repos\/r1\/capture$/)
    expect(calls[0]?.body).toEqual({
      clip: sent.clip,
      media: sent.media,
      linkMedia: sent.linkMedia,
      avatarName: 'a.jpg',
      avatarBase64: 'BBBB',
      jobId: 'job-1',
      options: { includeInDeck: true, deckCardID: 'deck', deckBlockID: 'blk', categoryID: 'k1', title: 'Mine' },
    })
  })

  it('names the deck even for a card not going in it, so it can be filed with the deck', async () => {
    const calls = installFetch(() => ({ body: { cardId: 'c1', slideAppended: false, pending: false } }))
    await createCapture(settings({ deckTarget: { cardID: 'deck', blockID: 'blk', name: 'Show' }, categoryID: '__deck__' }), job())
    expect((calls[0]?.body as { options: unknown }).options).toEqual({ includeInDeck: false, deckCardID: 'deck', deckBlockID: 'blk', categoryID: '__deck__', title: '' })
  })

  it('adds no slide when there is no deck to add it to', async () => {
    const calls = installFetch(() => ({ body: { cardId: 'c1', slideAppended: false, pending: false } }))
    await createCapture(settings(), job({ includeInDeck: true }))
    expect((calls[0]?.body as { options: { includeInDeck: boolean } }).options.includeInDeck).toBe(false)
  })

  it('completes a pending clip by its card, with no options', async () => {
    const calls = installFetch(() => ({ body: { cardId: 'c5', slideAppended: false, pending: false } }))
    await completeCapture(settings(), 'c5', job())
    expect(calls[0]?.body).toMatchObject({ cardId: 'c5', clip: job().clip, media: [] })
    expect(calls[0]?.body).not.toHaveProperty('options')
    expect(calls[0]?.body).not.toHaveProperty('jobId')
  })

  it('lists the clips waiting to be completed, and deletes one', async () => {
    const calls = server({ ListPendingCaptures: [{ cardId: 'c1', title: 'A post', url: 'https://x.com/a/status/1', platform: 'twitter' }, { cardId: 'c2', title: '', url: '', platform: '' }], DeleteCard: null })
    expect(await listPendingCaptures(settings())).toEqual([{ id: 'c1', title: 'A post', url: 'https://x.com/a/status/1' }, { id: 'c2', title: '', url: '' }])
    await deleteCard(settings(), 'c2')
    expect(params(calls[1])).toEqual(['c2'])
  })
})

describe('the deck picker', () => {
  it('searches for what was typed, and offers the latest cards when nothing was', async () => {
    const calls = server({
      SearchCards: [{ card_id: 'c1', title: 'Show notes', type: 'note', project_context: 'Good Egg › Apps' }],
      ListRecentCards: [{ id: 'c2', title: 'Deck', places: [{ brand_name: 'Good Egg', stream_name: 'Apps', project_name: 'BRUV', category_name: 'To do' }] }, { id: 'c3', title: 'Loose', places: [] }],
    })
    expect(await findCards(settings(), ' show ', 8)).toEqual([{ id: 'c1', title: 'Show notes', context: 'Good Egg › Apps' }])
    expect(params(calls[0])).toEqual(['show', 8])
    expect(await findCards(settings(), '  ', 8)).toEqual([{ id: 'c2', title: 'Deck', context: 'Good Egg › Apps › BRUV' }, { id: 'c3', title: 'Loose', context: '' }])
    expect(params(calls[1])).toEqual([8])
  })

  it('takes a card’s first slide deck as the target, or says it has none', async () => {
    server({ GetCard: { card: { id: 'c1', blocks: [{ id: 'b0', type: 'text', label: 'Notes', value: '' }, { id: 'b1', type: 'slide_deck', label: 'Slides', value: { slides: [] } }] }, category_ids: [] } })
    expect(await deckOf(settings(), 'c1', 'Show')).toEqual({ cardID: 'c1', blockID: 'b1', name: 'Show › Slides' })
    server({ GetCard: { card: { id: 'c2', blocks: [] }, category_ids: [] } })
    expect(await deckOf(settings(), 'c2', 'Plain')).toBeNull()
  })

  it('makes a card with an empty deck, beside the blocks its type gave it', async () => {
    const calls = server({ CreateCard: { id: 'c9', blocks: [{ id: 'b0', type: 'text', label: 'Notes', value: '' }] }, UpdateCard: { id: 'c9' } })
    const deck = await createDeck(settings(), 'Friday show', 'Slides')
    expect(deck).toMatchObject({ cardID: 'c9', name: 'Friday show' })
    expect(params(calls[0])).toEqual([{ title: 'Friday show' }])
    expect(params(calls[1])).toEqual(['c9', { blocks: [{ id: 'b0', type: 'text', label: 'Notes', value: '' }, { id: deck.blockID, type: 'slide_deck', label: 'Slides', value: { slides: [] } }] }])
  })
})
