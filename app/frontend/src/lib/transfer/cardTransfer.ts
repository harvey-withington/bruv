// Cards in and out of a vault as files: writing the open card's file,
// merging a file into the open card, and making a new card of a file in a
// category. The formats and the rules are in cardJson.ts and cardMerge.ts;
// this is where they meet the vault.
import { fetchBase64 } from '../api/bytes'
import type { CardEdit, CardTypeInfo, FileAttachment, RepoApi } from '../api/contract.gen'
import { fileFromBase64 } from '../files'
import type { VaultStore } from '../vault.svelte'
import { rehomeAttachmentRefs } from './attachmentRefs'
import { buildCardDocument, dueDateEdit, type CardDocument, type CardFileError, type EmbeddedAttachment } from './cardJson'
import { planCardMerge, type MergeLabels, type MergeSummary } from './cardMerge'

/** Why a file is no card file at all. A Trello export is not one of these: what becomes of it depends on where it was picked. */
export type PlainFileError = Exclude<CardFileError, 'trello'>

const FILE_ERRORS: Readonly<Record<PlainFileError, string>> = {
  not_json: 'transfer.error.not_json',
  wrong_format: 'transfer.error.wrong_format',
  unsupported_version: 'transfer.error.unsupported_version',
  missing_card: 'transfer.error.missing_card',
  invalid_title: 'transfer.error.invalid_title',
  invalid_blocks: 'transfer.error.invalid_blocks',
}

/** The string that says why a file could not be read as a card. */
export function fileErrorKey(error: PlainFileError): string {
  return FILE_ERRORS[error]
}

// ---- out ----------------------------------------------------------------------------

/**
 * The open card as a document, with the bytes of every attachment in it.
 * Null when there is no card or an attachment's address could not be had
 * (the vault has said so); rejects when its bytes could not be read.
 */
export async function exportOpenCard(vault: VaultStore, read: (url: string) => Promise<string> = fetchBase64): Promise<CardDocument | null> {
  await vault.cardSettled()
  const card = vault.card?.card
  if (!card) return null
  const attachments: EmbeddedAttachment[] = []
  for (const { id, name, mime, size } of card.file_attachments ?? []) {
    const url = await vault.attachmentUrl(id)
    if (url === undefined) return null
    attachments.push({ id, name, mime, size, data: await read(url) })
  }
  return buildCardDocument(card, attachments, vault.comments, new Date().toISOString())
}

// ---- merging into the open card -----------------------------------------------------

export interface MergeOutcome {
  summary: MergeSummary
  attachmentsAdded: number
  commentsAdded: number
  /** Some attachment or comment could not be added; the vault has said which. */
  partial: boolean
}

/** An attachment is the same file if it has the same name and size. */
const fileKey = (file: { name: string; size: number }): string => `${file.name.toLowerCase()}|${file.size}`
const commentKey = (comment: { author: string; text: string }): string => `${comment.author}|${comment.text.trim()}`

/**
 * Merges a card file into the open card through the store, so the card on
 * show changes as it goes. Attachments go first, so that the blocks merged
 * in name the card's own copies; then one edit for the blocks, tags,
 * description and due date; then the comments. Null when the edit could
 * not be saved (the vault has said so) or the card was closed meanwhile.
 */
export async function mergeIntoOpenCard(vault: VaultStore, document: CardDocument, labels: MergeLabels): Promise<MergeOutcome | null> {
  await vault.cardSettled()
  const cardId = vault.card?.card.id
  const attached = (): FileAttachment[] => (vault.card?.card.id === cardId ? (vault.card?.card.file_attachments ?? []) : [])
  const open = (): boolean => cardId !== undefined && vault.cardId === cardId
  if (!open()) return null

  const mine = new Map(attached().map((file) => [fileKey(file), file.id]))
  const copies = new Map<string, string>()
  let attachmentsAdded = 0
  let partial = false
  for (const attachment of document.attachments) {
    let copy = mine.get(fileKey(attachment))
    if (!copy) {
      if (!open()) return null
      const before = new Set(attached().map((file) => file.id))
      try {
        await vault.attachFiles([fileFromBase64(attachment.data, attachment.name, attachment.mime)])
      } catch {
        // not base64: counted below with the ones the vault would not take
      }
      copy = attached().find((file) => !before.has(file.id))?.id
      if (!copy) {
        partial = true
        continue
      }
      attachmentsAdded++
      mine.set(fileKey(attachment), copy)
    }
    if (attachment.id) copies.set(attachment.id, copy)
  }

  const target = vault.card?.card
  if (!open() || !target) return null
  const { summary, ...edit } = planCardMerge(target, { ...document.card, blocks: rehomeAttachmentRefs(document.card.blocks, copies, target.id) }, labels)
  if (Object.keys(edit).length > 0 && !(await vault.editCard(edit, 'transfer.merge_error'))) return null

  const have = new Set(vault.comments.map(commentKey))
  let commentsAdded = 0
  for (const comment of document.comments) {
    if (have.has(commentKey(comment))) continue
    if (!open()) return null
    have.add(commentKey(comment))
    if (await vault.addComment(comment.text, comment.author)) commentsAdded++
    else partial = true
  }
  return { summary, attachmentsAdded, commentsAdded, partial }
}

// ---- a new card from a file -----------------------------------------------------------

/** Why a file's card type cannot be used as it is: the vault has no such type, or the category does not take it. */
export type TypeConflictReason = 'unknown' | 'not_accepted'

export interface TypeConflict {
  reason: TypeConflictReason
  /** The types the card may be instead; no type at all is always allowed too. */
  choices: CardTypeInfo[]
}

/**
 * Whether a card of this type can go straight into a category that takes
 * `accepted` (empty for any) in a vault with these types; if not, why and
 * what it could be instead. A card with no type goes anywhere.
 */
export function typeConflict(type: string, accepted: readonly string[], known: readonly CardTypeInfo[]): TypeConflict | null {
  if (!type) return null
  const exists = known.some((candidate) => candidate.id === type)
  if (exists && (accepted.length === 0 || accepted.includes(type))) return null
  return { reason: exists ? 'not_accepted' : 'unknown', choices: known.filter((candidate) => accepted.length === 0 || accepted.includes(candidate.id)) }
}

export interface ImportOptions {
  categoryId: string
  /** The type to make the card; '' for none. The file's own, unless that could not be used. */
  type: string
  /** Add the type's own fields to the file's blocks, rather than keep the file's blocks exactly. */
  addTypeFields?: boolean
  /** The title of a card whose file has none. */
  fallbackTitle: string
}

export interface ImportOutcome {
  cardId: string
  /** The names of the attachments that could not be restored. */
  failedAttachments: string[]
  /** How many comments could not be restored. */
  failedComments: number
}

/**
 * Makes a new card of a document, at the end of a category. The card and
 * everything in it get new ids. Attachments are uploaded before the blocks
 * are written, so the blocks can name the copies. The card's blocks end up
 * exactly the document's (none, if it has none) unless the type's fields
 * were asked for. An attachment or comment that fails is counted and the
 * rest carry on; if the card's own content cannot be written the card is
 * deleted again and the failure thrown, so a retry starts clean.
 */
export async function importCard(api: RepoApi, document: CardDocument, options: ImportOptions): Promise<ImportOutcome> {
  const source = document.card
  const created = await api.createCard({ title: source.title.trim() || options.fallbackTitle, type: options.type || undefined, category_id: options.categoryId })
  const cardId = created.id
  const failedAttachments: string[] = []
  try {
    const copies = new Map<string, string>()
    const seen = new Set((created.file_attachments ?? []).map((file) => file.id))
    for (const attachment of document.attachments) {
      try {
        const card = await api.createCardAttachment(cardId, { name: attachment.name, data: attachment.data })
        const copy = (card.file_attachments ?? []).find((file) => !seen.has(file.id))
        if (!copy) continue
        seen.add(copy.id)
        if (attachment.id) copies.set(attachment.id, copy.id)
      } catch {
        failedAttachments.push(attachment.name)
      }
    }

    const edit: CardEdit = { blocks: rehomeAttachmentRefs(source.blocks, copies, cardId) }
    if (source.description) edit.description = source.description
    if (source.tags.length > 0) edit.tags = source.tags
    const due = dueDateEdit(source.due_date)
    if (due) edit.due_date = due
    await api.updateCard(cardId, edit)
    if (options.addTypeFields && options.type) await api.applyCardType(cardId, options.type)
  } catch (error) {
    await api.deleteCard(cardId).catch(() => undefined)
    throw error
  }

  let failedComments = 0
  for (const comment of document.comments) {
    try {
      await api.createCardComment(cardId, { author: comment.author, text: comment.text })
    } catch {
      failedComments++
    }
  }
  return { cardId, failedAttachments, failedComments }
}
