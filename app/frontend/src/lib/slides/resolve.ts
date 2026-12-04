// What a slide shows: each field's value (the bound block's when the
// field is bound and the card is at hand, its own otherwise) and, through
// the slide's template, the role each value plays.
import type { Card, TemplatePrefs } from '../api/contract.gen'
import { blockValueFor } from './bindings'
import { fieldType, type SlideFieldType } from './contentTypes'
import type { DeckSlide } from './deck'
import { resolveTemplate, type SlideRole, type SlideTemplate } from './templates'

/** A field's value. A binding whose block is gone falls back to the slide's own value. */
export function fieldValue(slide: DeckSlide, key: string, card: Card | undefined): string {
  const blockId = slide.bindings?.[key]
  const block = blockId && card && card.id === slide.cardId ? card.blocks.find((each) => each.id === blockId) : undefined
  return block ? blockValueFor(block, fieldType(slide.contentTypeId, key)) : (slide.values[key] ?? '')
}

/** The template a slide is shown with. Auto goes by the slide's address, bound or its own. */
export function slideTemplate(slide: DeckSlide, card: Card | undefined, prefs?: TemplatePrefs): SlideTemplate {
  return resolveTemplate(slide.templateId, slide.contentTypeId, fieldValue(slide, 'url', card).trim() || undefined, prefs)
}

export interface SlideItem {
  role: SlideRole
  type: SlideFieldType
  value: string
}

/** What the template shows of the slide, in order; fields with nothing in them are left out. */
export function slideItems(slide: DeckSlide, shown: SlideTemplate, card: Card | undefined): SlideItem[] {
  return (shown.fieldMap[slide.contentTypeId] ?? []).map(({ field, role }) => ({ role, type: fieldType(slide.contentTypeId, field), value: fieldValue(slide, field, card) })).filter((item) => item.value !== '')
}

/** A post's items by where a post card puts them. */
export interface PostParts {
  avatar?: SlideItem
  name?: SlideItem
  handle?: SlideItem
  body: SlideItem[]
  media: SlideItem[]
  footer: SlideItem[]
}

/** The header takes the avatar, the name and the first detail; later details (the date) go under the media. */
export function postParts(items: readonly SlideItem[]): PostParts {
  const details = items.filter((item) => item.role === 'meta')
  return {
    avatar: items.find((item) => item.role === 'avatar'),
    name: items.find((item) => item.role === 'subheading'),
    handle: details[0],
    body: items.filter((item) => item.role === 'heading' || item.role === 'quote' || item.role === 'body'),
    media: items.filter((item) => item.role === 'media'),
    footer: [...details.slice(1), ...items.filter((item) => item.role === 'attribution' || item.role === 'caption')],
  }
}

/** How many pictures the slide's gallery comes to, counted where the pictures really are. */
export function pictureCount(slide: DeckSlide | undefined, card: Card | undefined): number {
  if (!slide) return 0
  return fieldValue(slide, slide.contentTypeId === 'image' ? 'image' : 'media', card).split('\n').filter(Boolean).length
}

// Platform marks, as 24-unit paths: Simple Icons' for X, Reddit and YouTube, and a drawn "T." for Truth Social.
const GLYPHS: Readonly<Record<string, string>> = {
  twitter: 'M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z',
  truthsocial: 'M3 4h13v4h-4.5v12H7V8H3V4zm14.5 12H21v4h-3.5v-4z',
  reddit:
    'M12 0C5.373 0 0 5.373 0 12c0 3.314 1.343 6.314 3.515 8.485l-2.286 2.286C.775 23.225 1.097 24 1.738 24H12c6.627 0 12-5.373 12-12S18.627 0 12 0Zm4.388 3.199c1.104 0 1.999.895 1.999 1.999 0 1.105-.895 2-1.999 2-.946 0-1.739-.657-1.947-1.539v.002c-1.147.162-2.032 1.15-2.032 2.341v.007c1.776.067 3.4.567 4.686 1.363.473-.363 1.064-.58 1.707-.58 1.547 0 2.802 1.254 2.802 2.802 0 1.117-.655 2.081-1.601 2.531-.088 3.256-3.637 5.876-7.997 5.876-4.361 0-7.905-2.617-7.998-5.87-.954-.447-1.614-1.415-1.614-2.538 0-1.548 1.255-2.802 2.803-2.802.645 0 1.239.218 1.712.585 1.275-.79 2.881-1.291 4.64-1.365v-.01c0-1.663 1.263-3.034 2.88-3.207.188-.911.993-1.595 1.959-1.595Zm-8.085 8.376c-.784 0-1.459.78-1.506 1.797-.047 1.016.64 1.429 1.426 1.429.786 0 1.371-.369 1.418-1.385.047-1.017-.553-1.841-1.338-1.841Zm7.406 0c-.786 0-1.385.824-1.338 1.841.047 1.017.634 1.385 1.418 1.385.785 0 1.473-.413 1.426-1.429-.046-1.017-.721-1.797-1.506-1.797Zm-3.703 4.013c-.974 0-1.907.048-2.77.135-.147.015-.241.168-.183.305.483 1.154 1.622 1.964 2.953 1.964 1.33 0 2.47-.81 2.953-1.964.057-.137-.037-.29-.184-.305-.863-.087-1.795-.135-2.769-.135Z',
  youtube: 'M23.498 6.186a3.016 3.016 0 0 0-2.122-2.136C19.505 3.545 12 3.545 12 3.545s-7.505 0-9.377.505A3.017 3.017 0 0 0 .502 6.186C0 8.07 0 12 0 12s0 3.93.502 5.814a3.016 3.016 0 0 0 2.122 2.136c1.871.505 9.376.505 9.376.505s7.505 0 9.377-.505a3.015 3.015 0 0 0 2.122-2.136C24 15.93 24 12 24 12s0-3.93-.502-5.814zM9.545 15.568V8.432L15.818 12l-6.273 3.568z',
}

/** The mark of the platform a post came from; null for one this version has no mark for. */
export const platformGlyph = (platform: string | undefined): string | null => GLYPHS[platform ?? ''] ?? null
