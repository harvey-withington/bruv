// A slide while it is being edited: a working copy the editor changes
// field by field and the preview draws, saved whole or thrown away.
import type { Block, Card, FileAttachment } from '../api/contract.gen'
import { canBind } from './bindings'
import { contentType, isMediaField, type SlideField, type SlideFieldType } from './contentTypes'
import { attachmentRef, parseAttachmentRef, storedSlide, type DeckSlide } from './deck'
import { AUTO_TEMPLATE, templatesFor } from './templates'

/** An attachment a media field can show. */
export interface AttachmentChoice {
  ref: string
  name: string
  /** It is the linked card's, not the deck's own card's. */
  linked: boolean
}

export class SlideDraft {
  contentTypeId = $state('')
  templateId = $state<string | undefined>(undefined)
  cardId = $state<string | undefined>(undefined)
  values = $state<Record<string, string>>({})
  bindings = $state<Record<string, string>>({})
  title = $state('')
  durationSec = $state(0)
  notes = $state('')
  scroll = $state(false)
  readonly #start: DeckSlide

  constructor(slide: DeckSlide) {
    this.#start = slide
    this.contentTypeId = slide.contentTypeId
    this.templateId = slide.templateId
    this.cardId = slide.cardId
    this.values = { ...slide.values }
    this.bindings = { ...slide.bindings }
    this.title = slide.title ?? ''
    this.durationSec = slide.durationSec ?? 0
    this.notes = slide.notes ?? ''
    this.scroll = slide.overflow === 'scroll'
  }

  get fields(): readonly SlideField[] {
    return contentType(this.contentTypeId)?.fields ?? []
  }

  /** The draft as a slide, for the preview: everything typed, as it is. */
  get slide(): DeckSlide {
    return {
      id: this.#start.id,
      contentTypeId: this.contentTypeId,
      templateId: this.templateId,
      cardId: this.cardId,
      values: this.values,
      bindings: this.bindings,
      title: this.title,
      durationSec: this.durationSec,
      notes: this.notes,
      thumbnail: this.#start.thumbnail,
      overflow: this.scroll ? 'scroll' : undefined,
    }
  }

  /** The draft as it is stored: trimmed, with only its content type's fields. */
  get stored(): DeckSlide {
    return storedSlide($state.snapshot(this.slide) as DeckSlide)
  }

  /** Another kind of slide. A template named for the old kind that can't show the new one is dropped; Auto stays. */
  setContentType(id: string): void {
    this.contentTypeId = id
    if (this.templateId && this.templateId !== AUTO_TEMPLATE && !templatesFor(id).some((each) => each.id === this.templateId)) this.templateId = undefined
  }

  setValue(key: string, value: string): void {
    this.values = { ...this.values, [key]: value }
  }

  link(cardId: string): void {
    if (cardId === this.cardId) return
    this.cardId = cardId
    this.bindings = {}
  }

  unlink(): void {
    this.cardId = undefined
    this.bindings = {}
  }

  bind(key: string, blockId: string): void {
    this.bindings = { ...this.bindings, [key]: blockId }
  }

  unbind(key: string): void {
    this.bindings = Object.fromEntries(Object.entries(this.bindings).filter(([bound]) => bound !== key))
  }
}

/** The blocks of the linked card a field can be bound to. */
export const bindableBlocks = (card: Card | undefined, type: SlideFieldType): Block[] => card?.blocks.filter((block) => canBind(block, type)) ?? []

const suits = (attachment: FileAttachment, type: SlideFieldType): boolean => attachment.mime.startsWith(type === 'video' ? 'video/' : 'image/')

/** The attachments a media field can show: the deck's own card's first, then the linked card's. */
export function attachmentChoices(type: SlideFieldType, ...cards: (Card | undefined)[]): AttachmentChoice[] {
  if (!isMediaField(type)) return []
  return cards.flatMap((card, at) => (card?.file_attachments ?? []).filter((attachment) => suits(attachment, type)).map((attachment) => ({ ref: attachmentRef(card!.id, attachment.id), name: attachment.name, linked: at > 0 })))
}

/** A media value's name for a person: the attachment's file name, or the address as it is. */
export function mediaName(value: string, ...cards: (Card | undefined)[]): string {
  const ref = parseAttachmentRef(value)
  if (!ref) return value
  return cards.find((card) => card?.id === ref.cardId)?.file_attachments?.find((attachment) => attachment.id === ref.attachmentId)?.name ?? value
}
