// What importing a Trello board needs besides the file: the choices for
// its archived cards, the Trello key and token (kept in the server's
// preferences, and saved back only where the user changed them), and the
// words that say how the import went.
import type { PreferencesEdit, ServerApi, TrelloCredentials, TrelloImportResult } from './api/contract.gen'
import { t } from './i18n'
import { errorMessage, showToast } from './toast.svelte'

/** What becomes of a board's archived lists and cards; the first is the server's default. */
export const ARCHIVE_MODES = ['archive', 'skip', 'inline'] as const
export type ArchiveMode = (typeof ARCHIVE_MODES)[number]

/** The part of the server's API the key and token are read and saved through. */
export type PreferencesApi = Pick<ServerApi, 'getPreferences' | 'updatePreferences'>

/**
 * The Trello API key and token as a form holds them: prefilled with the
 * saved ones, sent with an import and saved afterwards only where they
 * differ from what is saved.
 */
export class TrelloAccess {
  key = $state('')
  token = $state('')
  /** What the server has saved; null until that has been read. */
  #saved: { key: string; token: string } | null = null

  /** Fills the fields with the saved key and token. What the user typed meanwhile stays. */
  async load(server: PreferencesApi): Promise<void> {
    try {
      const preferences = await server.getPreferences()
      this.#saved = { key: preferences.trello_api_key, token: preferences.trello_api_token }
      if (this.key === '') this.key = this.#saved.key
      if (this.token === '') this.token = this.#saved.token
    } catch (error) {
      showToast(t('trello.credentials_load_error', { error: errorMessage(error) }), 'error')
    }
  }

  // A field that differs from what is saved was changed. With nothing read
  // to compare against, only a filled one counts: a blank that was never
  // prefilled must not wipe what is saved.
  #changed(value: string, saved: string | undefined): boolean {
    return saved === undefined ? value !== '' : value !== saved
  }

  /**
   * The key and token to send with an import: only the ones the user
   * changed. One left out means the saved one; an emptied one means none.
   */
  get given(): TrelloCredentials {
    const given: TrelloCredentials = {}
    const key = this.key.trim()
    const token = this.token.trim()
    if (this.#changed(key, this.#saved?.key)) given.api_key = key
    if (this.#changed(token, this.#saved?.token)) given.api_token = token
    return given
  }

  /** Saves the key and token the user changed, for the next import. A failure is said, and is no reason to call the import failed. */
  async remember(server: PreferencesApi): Promise<void> {
    const { api_key, api_token } = this.given
    const edit: PreferencesEdit = {}
    if (typeof api_key === 'string') edit.trello_api_key = api_key
    if (typeof api_token === 'string') edit.trello_api_token = api_token
    if (Object.keys(edit).length === 0) return
    try {
      const preferences = await server.updatePreferences(edit)
      this.#saved = { key: preferences.trello_api_key, token: preferences.trello_api_token }
    } catch (error) {
      showToast(t('trello.credentials_save_error', { error: errorMessage(error) }), 'error')
    }
  }
}

/** What an imported board made, in words: the project and its counts, then whatever was archived, left out or kept as a link. */
export function boardImportSummary(result: TrelloImportResult): string {
  const { project, categories, cards, tags, comments, attachments } = result
  const parts = [t('trello.done', { project: project.name, categories, cards, tags, comments, attachments })]
  if (result.archived > 0) parts.push(t('trello.done_archived', { count: result.archived }))
  if (result.skipped_closed > 0) parts.push(t('trello.done_skipped', { count: result.skipped_closed }))
  if (result.linked_attachments > 0) parts.push(t('trello.done_linked', { count: result.linked_attachments }))
  return parts.join(' ')
}
