// What the provider form sends: only what was changed, and an API key
// only when one was typed. Keys are write-only: the server never sends
// one back, so the form never has one to send unless the user typed it.
import type { LLMAccount, LLMAccountDraft, LLMAccountEdit, LLMConfigEdit, ProviderInfo, ProviderKind } from '../api/contract.gen'

export interface AccountFields {
  label: string
  provider: ProviderKind
  base_url: string
  /** What was typed into the key field; empty when nothing was. */
  api_key: string
}

export const blankFields = (provider: ProviderKind): AccountFields => ({ label: '', provider, base_url: '', api_key: '' })

export const fieldsOf = (account: LLMAccount): AccountFields => ({ label: account.label, provider: account.provider, base_url: account.base_url, api_key: '' })

const address = (text: string) => text.trim().replace(/\/+$/, '')

/** A new account as the server takes it. */
export function accountDraft(fields: AccountFields, kind: ProviderInfo | undefined): LLMAccountDraft {
  const draft: LLMAccountDraft = { provider: fields.provider }
  if (fields.label.trim()) draft.label = fields.label.trim()
  if (address(fields.base_url)) draft.base_url = address(fields.base_url)
  if (kind?.uses_key !== false && fields.api_key.trim()) draft.api_key = fields.api_key.trim()
  return draft
}

/** The fields that differ from the saved account; empty when nothing would change. */
export function accountEdit(account: LLMAccount, fields: AccountFields): LLMAccountEdit {
  const edit: LLMAccountEdit = {}
  if (fields.label.trim() !== account.label) edit.label = fields.label.trim()
  if (address(fields.base_url) !== account.base_url) edit.base_url = address(fields.base_url)
  if (fields.api_key.trim()) edit.api_key = fields.api_key.trim()
  return edit
}

/** What saving a provider sends: its changed fields, and an emptied key when the saved one is to be forgotten; null when nothing would change. */
export function providerEdit(account: LLMAccount, fields: AccountFields, forgetKey: boolean): LLMAccountEdit | null {
  const edit = accountEdit(account, fields)
  if (forgetKey && !fields.api_key.trim()) edit.api_key = ''
  return Object.keys(edit).length > 0 ? edit : null
}

/** Saving these fields would make the server forget the saved key: the address changed and no key was typed. */
export function forgetsKey(account: LLMAccount, fields: AccountFields): boolean {
  return account.has_key && address(fields.base_url) !== account.base_url && !fields.api_key.trim()
}

/** Why the fields can't be saved yet, as a string key; '' when they can. */
export function accountProblem(fields: AccountFields, kind: ProviderInfo | undefined, editing: boolean): string {
  if (editing && !fields.label.trim()) return 'llm.provider.needs_label'
  if (kind && !kind.default_base_url && !address(fields.base_url)) return 'llm.provider.needs_address'
  return ''
}

export const BUDGET_MIN = 1000
export const BUDGET_MAX = 64000
export const BUDGET_DEFAULT = 16000

/** A reply budget the server will take: a whole number of tokens within the limits, the default when it is no number at all. */
export function clampBudget(tokens: unknown): number {
  const count = Math.round(Number(tokens))
  if (!Number.isFinite(count) || count <= 0) return BUDGET_DEFAULT
  return Math.min(Math.max(count, BUDGET_MIN), BUDGET_MAX)
}

/** A behaviour edit with its budget, when it carries one, put within the limits. */
export function tidyConfigEdit(edit: LLMConfigEdit): LLMConfigEdit {
  return 'chat_budget_tokens' in edit ? { ...edit, chat_budget_tokens: clampBudget(edit.chat_budget_tokens) } : edit
}
