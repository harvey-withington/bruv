// What the slide tests share: slides, a deck's block, a card for slides
// to show, and a vault whose backend answers for presenting.
import { vi } from 'vitest'
import type { Block, Card, DeckLiveState, RepoApi, TemplatePrefs } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { VaultStore } from '../vault.svelte'
import type { DeckSlide } from './deck'

const NOW = '2027-01-01T00:00:00Z'

export const slide = (id: string, patch: Partial<DeckSlide> = {}): DeckSlide => ({ id, contentTypeId: 'title', values: { title: `Slide ${id}` }, ...patch })

export const deckBlock = (slides: DeckSlide[], patch: Partial<Block> = {}): Block => ({ id: 'deck', type: 'slide_deck', label: 'Slides', value: { slides }, ...patch })

export const cardOf = (id: string, title: string, patch: Partial<Card> = {}): Card => ({ id, type: 'note', title, created_at: NOW, updated_at: NOW, context_level: 'project', due_date: null, tags: [], blocks: [], ...patch })

/** The card the deck is on, with a picture and a video attached. */
export const HOST = cardOf('c1', 'Monday show', {
  file_attachments: [
    { id: 'a1', name: 'logo.png', mime: 'image/png', size: 10, added_at: NOW },
    { id: 'a2', name: 'intro.mp4', mime: 'video/mp4', size: 10, added_at: NOW },
  ],
})

/** A captured post, as a card slides can show. */
export const POST_CARD = cardOf('c2', 'Egg on launch day', {
  blocks: [
    { id: 'b-text', type: 'text', label: 'Text', value: 'We are live.' },
    { id: 'b-author', type: 'text', label: 'Author', value: 'Good Egg' },
    { id: 'b-url', type: 'url', label: 'Source', value: { url: 'https://x.com/egg/status/1' } },
    { id: 'b-media', type: 'media', label: 'Media', value: [{ id: 'm1', url: 'https://img.test/a.jpg' }, { id: 'm2', url: 'https://img.test/b.jpg' }] },
  ],
})

/** A slide that shows POST_CARD, as a capture makes it. */
export const postSlide = (id = 'p1', patch: Partial<DeckSlide> = {}): DeckSlide => ({ id, contentTypeId: 'post', templateId: 'auto', cardId: 'c2', values: { platform: 'twitter' }, bindings: { text: 'b-text', author: 'b-author', url: 'b-url', media: 'b-media' }, ...patch })

/** A vault holding the cards given (HOST and POST_CARD unless told otherwise), with a stage that remembers what it is told. */
export function slideVault(repo: Partial<RepoApi> = {}, start: { cards?: Card[]; live?: DeckLiveState; presenting?: string[]; prefs?: TemplatePrefs } = {}) {
  const cards = new Map((start.cards ?? [HOST, POST_CARD]).map((card) => [card.id, card]))
  const held = { live: start.live ?? { currentIndex: 0 }, presenting: start.presenting ?? [], prefs: start.prefs ?? {} }
  const getCard = vi.fn<RepoApi['getCard']>(async (id) => {
    const card = cards.get(id)
    if (!card) throw new Error('no such card')
    return { card, category_ids: [] }
  })
  const getDeckLiveState = vi.fn<RepoApi['getDeckLiveState']>(async () => held.live)
  const updateDeckLiveState = vi.fn<RepoApi['updateDeckLiveState']>(async (_card, _block, state) => void (held.live = state))
  const listPresentingCards = vi.fn<RepoApi['listPresentingCards']>(async () => held.presenting)
  const updatePresenting = vi.fn<RepoApi['updatePresenting']>(async (cardId, active) => void (held.presenting = active ? [cardId] : []))
  const getPresentURL = vi.fn<RepoApi['getPresentURL']>(async (cardId) => `/present/${cardId}?sig=abc`)
  const getSlideTemplatePrefs = vi.fn<RepoApi['getSlideTemplatePrefs']>(async () => held.prefs)
  const updateSlideTemplatePrefs = vi.fn<RepoApi['updateSlideTemplatePrefs']>(async (next) => (held.prefs = next))
  const getCardAttachmentURL = vi.fn<RepoApi['getCardAttachmentURL']>(async (cardId, attachmentId) => `/files/${cardId}/${attachmentId}?sig=abc`)
  const backend = mockBackend({ repo: { getCard, getDeckLiveState, updateDeckLiveState, listPresentingCards, updatePresenting, getPresentURL, getSlideTemplatePrefs, updateSlideTemplatePrefs, getCardAttachmentURL, ...repo } })
  const vault = new VaultStore('r1', backend.repo('r1'))
  return { vault, backend, held, getCard, getDeckLiveState, updateDeckLiveState, listPresentingCards, updatePresenting, getPresentURL, getSlideTemplatePrefs, updateSlideTemplatePrefs, getCardAttachmentURL }
}
