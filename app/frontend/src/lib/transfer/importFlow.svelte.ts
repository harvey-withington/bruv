// Importing a card file into a category, from the press of the button to
// the toast: pick the file, read it, ask what the card should be if its
// type cannot be used here, make the card, say how it went. Nothing is
// made until every question is answered, so backing out leaves no trace.
// One of Trello's own exports is the server's to read: it makes the card,
// or says why not (a board belongs on a stream).
import type { CardTypeInfo, CategoryView } from '../api/contract.gen'
import { pickTextFile } from '../download'
import { t } from '../i18n'
import { showToast } from '../toast.svelte'
import type { VaultStore } from '../vault.svelte'
import { parseCardDocument } from './cardJson'
import { fileErrorKey, importCard, typeConflict, type TypeConflictReason } from './cardTransfer'

/** What to make of a card whose type cannot be used. */
export interface TypeAnswer {
  /** The type to import it as; '' for none. */
  type: string
  /** Add that type's own fields to the imported blocks. */
  addTypeFields: boolean
}

/** The question the import is waiting on, for ImportConfirmDialog to put. */
export interface TypeQuestion {
  /** What the file's card type is called: its label here, or its id if the vault has no such type. */
  typeName: string
  categoryName: string
  reason: TypeConflictReason
  choices: CardTypeInfo[]
  /** Call with the answer, or null to call the import off. */
  onanswer: (answer: TypeAnswer | null) => void
}

export class CardImporter {
  /** The category a card is being made in, while it is. */
  busyCategoryId = $state<string | null>(null)
  question = $state<TypeQuestion | null>(null)

  #ask(question: Omit<TypeQuestion, 'onanswer'>): Promise<TypeAnswer | null> {
    return new Promise((resolve) => {
      this.question = {
        ...question,
        onanswer: (answer) => {
          this.question = null
          resolve(answer)
        },
      }
    })
  }

  /** Runs one import into a category. Resolves the new card's id, or null when nothing was made. */
  async run(vault: VaultStore, category: CategoryView): Promise<string | null> {
    if (this.busyCategoryId || this.question) return null
    const text = await pickTextFile('.json,application/json')
    if (text === null) return null
    const file = parseCardDocument(text)
    if (!file.ok) {
      if (file.error === 'trello') return this.#fromTrello(vault, category.id, text)
      showToast(t(fileErrorKey(file.error)), 'error')
      return null
    }

    let answer: TypeAnswer | null = { type: file.document.card.type, addTypeFields: false }
    const conflict = typeConflict(answer.type, category.accepted_types ?? [], vault.cardTypes)
    if (conflict) answer = await this.#ask({ typeName: vault.cardType(answer.type)?.label ?? answer.type, categoryName: category.name, ...conflict })
    if (!answer) return null

    const options = { categoryId: category.id, fallbackTitle: t('transfer.import_fallback_title'), ...answer }
    this.busyCategoryId = category.id
    const outcome = await vault.attempt('transfer.import_error', (api) => importCard(api, file.document, options))
    this.busyCategoryId = null
    if (!outcome) return null

    if (outcome.failedAttachments.length + outcome.failedComments > 0) showToast(t('transfer.import_partial'), 'error')
    else showToast(t('transfer.import_done'), 'success')
    return outcome.cardId
  }

  async #fromTrello(vault: VaultStore, categoryId: string, json: string): Promise<string | null> {
    this.busyCategoryId = categoryId
    const result = await vault.importTrelloCard(categoryId, json)
    this.busyCategoryId = null
    if (!result) return null
    const linked = result.linked_attachments?.length ?? 0
    if (linked > 0) showToast(t('transfer.trello_linked', { count: linked }), 'error')
    else showToast(t('transfer.import_done'), 'success')
    return result.card.id
  }
}
