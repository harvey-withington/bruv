// A slide deck as a block holds it, and the changes made to one. The
// shape is the stored value's own (camelCase), shared with BRUV 1.0
// vaults and the clipper extension. Where a presentation is (the slide
// that is up) is not in it: that is live state (see the console module), never
// written to the card.
import type { Slide } from '../api/contract.gen'
import { newId } from '../blocks/values'
import { reorder, type DropTarget } from '../reorder'
import { DEFAULT_CONTENT_TYPE, contentType } from './contentTypes'

/** A slide in a deck: it always has an id. */
export interface DeckSlide extends Slide {
  id: string
}

export interface DeckTheme {
  backgroundColor?: string
  textColor?: string
  accentColor?: string
  fontFamily?: string
  transparent?: boolean
}

export interface Deck {
  slides: DeckSlide[]
  theme?: DeckTheme
}

type Row = Record<string, unknown>
const isRow = (value: unknown): value is Row => typeof value === 'object' && value !== null && !Array.isArray(value)
const str = (value: unknown): string | undefined => (typeof value === 'string' && value !== '' ? value : undefined)

function strings(value: unknown): Record<string, string> {
  if (!isRow(value)) return {}
  return Object.fromEntries(Object.entries(value).filter((entry): entry is [string, string] => typeof entry[1] === 'string'))
}

function asSlide(row: Row, index: number): DeckSlide {
  const bindings = strings(row.bindings)
  return {
    id: str(row.id) ?? `sld-${index}`,
    contentTypeId: str(row.contentTypeId) ?? DEFAULT_CONTENT_TYPE,
    templateId: str(row.templateId),
    cardId: str(row.cardId),
    values: strings(row.values),
    bindings: Object.keys(bindings).length > 0 ? bindings : undefined,
    title: str(row.title),
    durationSec: typeof row.durationSec === 'number' && row.durationSec > 0 ? row.durationSec : undefined,
    notes: str(row.notes),
    thumbnail: str(row.thumbnail),
    overflow: row.overflow === 'scroll' ? 'scroll' : undefined,
  }
}

/** Reads a block's value as a deck, whatever was stored. */
export function asDeck(value: unknown): Deck {
  if (!isRow(value)) return { slides: [] }
  const slides = Array.isArray(value.slides) ? value.slides.filter(isRow).map(asSlide) : []
  return isRow(value.theme) ? { slides, theme: value.theme as DeckTheme } : { slides }
}

/** A slide as it is stored: nothing empty is written. */
export function storedSlide(slide: DeckSlide): DeckSlide {
  const fields = contentType(slide.contentTypeId)?.fields.map((field) => field.key)
  const keep = (map: Record<string, string> | undefined) => Object.fromEntries(Object.entries(map ?? {}).filter(([key, value]) => value.trim() !== '' && (!fields || fields.includes(key))))
  const stored: DeckSlide = { id: slide.id, contentTypeId: slide.contentTypeId, values: Object.fromEntries(Object.entries(keep(slide.values)).map(([key, value]) => [key, value.trim()])) }
  const bindings = slide.cardId ? keep(slide.bindings) : {}
  if (slide.templateId) stored.templateId = slide.templateId
  if (slide.cardId) stored.cardId = slide.cardId
  if (Object.keys(bindings).length > 0) stored.bindings = bindings
  if (slide.title?.trim()) stored.title = slide.title.trim()
  if (slide.durationSec && slide.durationSec > 0) stored.durationSec = Math.floor(slide.durationSec)
  if (slide.notes?.trim()) stored.notes = slide.notes.trim()
  if (slide.thumbnail) stored.thumbnail = slide.thumbnail
  if (slide.overflow === 'scroll') stored.overflow = 'scroll'
  return stored
}

export const newSlide = (): DeckSlide => ({ id: newId('sld'), contentTypeId: DEFAULT_CONTENT_TYPE, values: {} })

const withSlides = (deck: Deck, slides: readonly DeckSlide[]): Deck => ({ ...deck, slides: [...slides] })

export const addSlide = (deck: Deck, slide: DeckSlide): Deck => withSlides(deck, [...deck.slides, slide])

/** Puts a copy of a slide right after it. */
export function duplicateSlide(deck: Deck, id: string): Deck {
  const at = deck.slides.findIndex((slide) => slide.id === id)
  if (at < 0) return deck
  return withSlides(deck, [...deck.slides.slice(0, at + 1), { ...deck.slides[at]!, id: newId('sld') }, ...deck.slides.slice(at + 1)])
}

export const removeSlide = (deck: Deck, id: string): Deck => withSlides(deck, deck.slides.filter((slide) => slide.id !== id))

export const replaceSlide = (deck: Deck, next: DeckSlide): Deck => withSlides(deck, deck.slides.map((slide) => (slide.id === next.id ? next : slide)))

export const moveSlide = (deck: Deck, id: string, before: DropTarget): Deck => withSlides(deck, reorder(deck.slides, id, before))

/**
 * What a slide is called in a list, or null when it has nothing to go
 * by (the caller then names its content type): the title typed for it,
 * then the current title of the card it shows, then the first thing
 * written on it. `platform` is where a post came from, never a name.
 */
export function slideLabel(slide: Slide, cardTitle?: string): string | null {
  if (slide.title?.trim()) return slide.title.trim()
  if (slide.cardId && cardTitle?.trim()) return cardTitle.trim()
  for (const field of contentType(slide.contentTypeId)?.fields ?? []) {
    const value = field.key === 'platform' ? '' : slide.values[field.key]?.trim()
    if (value) return value.split('\n')[0]!
  }
  return null
}

// A media field holds a list: every picture of a gallery, one address
// or attachment to a line (a video field holds one). It is edited as the
// list and joined again, or a one-line input would run the lines together.

/** A media value as its items; blank lines are dropped. */
export const splitMedia = (value: string): string[] => value.split(/\r?\n/).map((item) => item.trim()).filter(Boolean)

export const joinMedia = (items: readonly string[]): string => splitMedia(items.join('\n')).join('\n')

const ATTACHMENT = 'attachment:'

/** The value that names a card's attachment as a slide's media. */
export const attachmentRef = (cardId: string, attachmentId: string): string => `${ATTACHMENT}${cardId}/${attachmentId}`

/** The card and attachment a media value names, or null when it is an address. */
export function parseAttachmentRef(value: string): { cardId: string; attachmentId: string } | null {
  if (!value.startsWith(ATTACHMENT)) return null
  const [cardId, attachmentId] = value.slice(ATTACHMENT.length).split('/')
  return cardId && attachmentId ? { cardId, attachmentId } : null
}

/** The player address of an embedded video ("embed://youtube/<id>"), or undefined for anything else. */
export function embedUrl(value: string): string | undefined {
  const found = /^embed:\/\/([a-z0-9-]+)\/([A-Za-z0-9_-]+)$/.exec(value)
  // The standard domain, not the no-cookie one: with no session YouTube asks the viewer to prove they are not a bot.
  return found?.[1] === 'youtube' ? `https://www.youtube.com/embed/${found[2]}?rel=0&enablejsapi=1` : undefined
}
