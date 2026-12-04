// A card as a file (`*.bruv-card.json`): everything needed to make the
// card again in another vault, with its attachments embedded as base64 and
// its comments. The format is the one BRUV has always written, key for
// key, so a file from any version opens in any other.
//
// Importing mints new ids, so the same file imported twice is two cards.
// Members are written for reference and never restored: they are a
// vault's own people. A breaking change bumps the version; a new optional
// field does not, and a reader ignores the ones it does not know.
import type { Block, Card, Comment } from '../api/contract.gen'
import { isBlockType } from '../blocks/kinds'

export const CARD_FORMAT = 'bruv-card'
export const CARD_VERSION = 1

export interface EmbeddedAttachment {
  /** The id it had on the card it came from, so blocks that name it can follow the copy. Older files have none. */
  id?: string
  name: string
  mime: string
  size: number
  /** Base64, without a data: prefix. */
  data: string
}

export interface ExportedComment {
  author: string
  created_at: string
  updated_at?: string
  text: string
}

export interface ExportedCard {
  title: string
  description: string
  type: string
  tags: string[]
  due_date: string | null
  blocks: Block[]
  members?: string[]
}

export interface CardDocument {
  format: typeof CARD_FORMAT
  version: number
  exported_at: string
  card: ExportedCard
  attachments: EmbeddedAttachment[]
  comments: ExportedComment[]
}

/** The document for a card. Key order is part of the format: do not reorder. */
export function buildCardDocument(card: Card, attachments: readonly EmbeddedAttachment[], comments: readonly Comment[], exportedAt: string): CardDocument {
  return {
    format: CARD_FORMAT,
    version: CARD_VERSION,
    exported_at: exportedAt,
    card: {
      title: card.title,
      description: card.description ?? '',
      type: card.type,
      tags: [...card.tags],
      due_date: card.due_date,
      blocks: card.blocks,
      members: card.members ? [...card.members] : undefined,
    },
    attachments: attachments.map(({ id, name, mime, size, data }) => ({ id, name, mime, size, data })),
    comments: comments.map(({ author, created_at, updated_at, text }) => ({ author, created_at, updated_at, text })),
  }
}

/** The text of a card file, as it is saved. */
export function cardDocumentText(document: CardDocument): string {
  return JSON.stringify(document, null, 2)
}

/** Why a file cannot be read as a card. `trello` is one of Trello's own exports (a card or a board), which is a different thing. */
export type CardFileError = 'not_json' | 'trello' | 'wrong_format' | 'unsupported_version' | 'missing_card' | 'invalid_title' | 'invalid_blocks'

export type CardFileResult = { ok: true; document: CardDocument } | { ok: false; error: CardFileError }

type Json = Record<string, unknown>

function isRecord(value: unknown): value is Json {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function strings(value: unknown): string[] {
  return Array.isArray(value) ? value.filter((item): item is string => typeof item === 'string') : []
}

/**
 * One of Trello's own exports: a single card (the card's ids at the top
 * level, and no list of cards) or a whole board (its lists and cards).
 * Which of the two it is, and whether it can be used, is the server's to say.
 */
function isTrelloExport(file: Json): boolean {
  if (typeof file.id !== 'string' || 'format' in file) return false
  if (Array.isArray(file.cards)) return Array.isArray(file.lists)
  return typeof file.idBoard === 'string' && typeof file.idList === 'string' && !('cards' in file)
}

// A block must be one this version can show and keep whole: dropping a
// broken one quietly would import a card that looks complete and is not.
function readBlock(value: unknown): Block | null {
  if (!isRecord(value)) return null
  const { id, type, key, meta } = value
  if (typeof id !== 'string' || typeof type !== 'string' || !isBlockType(type)) return null
  if (key !== undefined && typeof key !== 'string') return null
  if (meta !== undefined && meta !== null && !isRecord(meta)) return null
  const block: Block = { id, type, label: typeof value.label === 'string' ? value.label : '', value: value.value }
  if (key) block.key = key
  if (isRecord(meta)) block.meta = meta
  if (value.required === true) block.required = true
  return block
}

function readBlocks(value: unknown): Block[] | null {
  if (value === undefined || value === null) return []
  if (!Array.isArray(value)) return null
  const blocks = value.map(readBlock)
  return blocks.every((block): block is Block => block !== null) ? blocks : null
}

function readAttachment(value: unknown): EmbeddedAttachment | null {
  if (!isRecord(value) || typeof value.name !== 'string' || typeof value.mime !== 'string' || typeof value.size !== 'number' || typeof value.data !== 'string') return null
  const attachment: EmbeddedAttachment = { name: value.name, mime: value.mime, size: value.size, data: value.data }
  if (typeof value.id === 'string' && value.id) attachment.id = value.id
  return attachment
}

function readComment(value: unknown): ExportedComment | null {
  if (!isRecord(value) || typeof value.author !== 'string' || typeof value.created_at !== 'string' || typeof value.text !== 'string') return null
  const comment: ExportedComment = { author: value.author, created_at: value.created_at, text: value.text }
  if (typeof value.updated_at === 'string') comment.updated_at = value.updated_at
  return comment
}

function readAll<T>(value: unknown, read: (item: unknown) => T | null): T[] {
  return Array.isArray(value) ? value.flatMap((item) => read(item) ?? []) : []
}

/**
 * Reads the text of a card file. What is optional and missing is filled
 * in; an attachment or comment that makes no sense is left out; the card
 * itself and its blocks must be right, or the file is refused.
 */
export function parseCardDocument(text: string): CardFileResult {
  let file: unknown
  try {
    file = JSON.parse(text)
  } catch {
    return { ok: false, error: 'not_json' }
  }
  if (!isRecord(file)) return { ok: false, error: 'not_json' }
  if (isTrelloExport(file)) return { ok: false, error: 'trello' }
  if (file.format !== CARD_FORMAT) return { ok: false, error: 'wrong_format' }
  const version = file.version
  if (typeof version !== 'number' || !Number.isInteger(version) || version < 1 || version > CARD_VERSION) return { ok: false, error: 'unsupported_version' }
  const card = file.card
  if (!isRecord(card)) return { ok: false, error: 'missing_card' }
  if (typeof card.title !== 'string') return { ok: false, error: 'invalid_title' }
  const blocks = readBlocks(card.blocks)
  if (!blocks) return { ok: false, error: 'invalid_blocks' }

  return {
    ok: true,
    document: {
      format: CARD_FORMAT,
      version,
      exported_at: typeof file.exported_at === 'string' ? file.exported_at : '',
      card: {
        title: card.title,
        description: typeof card.description === 'string' ? card.description : '',
        type: typeof card.type === 'string' ? card.type : '',
        tags: strings(card.tags),
        due_date: typeof card.due_date === 'string' ? card.due_date : null,
        blocks,
        members: Array.isArray(card.members) ? strings(card.members) : undefined,
      },
      attachments: readAll(file.attachments, readAttachment),
      comments: readAll(file.comments, readComment),
    },
  }
}

const RFC3339 = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$/

/**
 * A due date from a file as the vault takes one (a full timestamp), or
 * null when it is not a date. A bare day, which older files hold, is that
 * day's first moment, UTC: the same as a day picked on a card.
 */
export function dueDateEdit(value: string | null): string | null {
  if (!value) return null
  if (/^\d{4}-\d{2}-\d{2}$/.test(value)) return `${value}T00:00:00Z`
  return RFC3339.test(value) && !Number.isNaN(Date.parse(value)) ? value : null
}
