import { describe, expect, it } from 'vitest'
import { claude, kinds } from './fixtures'
import { accountDraft, accountEdit, accountProblem, blankFields, clampBudget, fieldsOf, forgetsKey, tidyConfigEdit } from './account'

const [anthropic, , ollama, compatible] = kinds

describe('provider account fields', () => {
  it('never starts with a key: the saved one is not there to show', () => {
    expect(fieldsOf(claude)).toEqual({ label: 'Work Claude', provider: 'anthropic', base_url: '', api_key: '' })
  })

  it('drafts a new account with only what was filled in', () => {
    expect(accountDraft(blankFields('anthropic'), anthropic)).toEqual({ provider: 'anthropic' })
    expect(accountDraft({ label: ' Mine ', provider: 'anthropic', base_url: 'https://proxy.test/', api_key: ' sk-1 ' }, anthropic)).toEqual({ label: 'Mine', provider: 'anthropic', base_url: 'https://proxy.test', api_key: 'sk-1' })
  })

  it('sends no key to a provider that takes none', () => {
    expect(accountDraft({ ...blankFields('ollama'), api_key: 'left over' }, ollama)).toEqual({ provider: 'ollama' })
  })

  it('edits only what changed, and the key only when one was typed', () => {
    expect(accountEdit(claude, fieldsOf(claude))).toEqual({})
    expect(accountEdit(claude, { ...fieldsOf(claude), label: 'Home Claude' })).toEqual({ label: 'Home Claude' })
    expect(accountEdit(claude, { ...fieldsOf(claude), api_key: 'sk-new' })).toEqual({ api_key: 'sk-new' })
    expect(accountEdit(claude, { ...fieldsOf(claude), base_url: 'https://proxy.test/' })).toEqual({ base_url: 'https://proxy.test' })
  })

  it('warns when a new address would forget the saved key', () => {
    const moved = { ...fieldsOf(claude), base_url: 'https://proxy.test' }
    expect(forgetsKey(claude, moved)).toBe(true)
    expect(forgetsKey(claude, { ...moved, api_key: 'sk-again' })).toBe(false)
    expect(forgetsKey(claude, fieldsOf(claude))).toBe(false)
    expect(forgetsKey({ ...claude, has_key: false }, moved)).toBe(false)
  })

  it('says what is missing before a save', () => {
    expect(accountProblem(blankFields('anthropic'), anthropic, false)).toBe('')
    expect(accountProblem(blankFields('openai_compatible'), compatible, false)).toBe('llm.provider.needs_address')
    expect(accountProblem({ ...fieldsOf(claude), label: ' ' }, anthropic, true)).toBe('llm.provider.needs_label')
  })
})

describe('reply budget', () => {
  it('is kept within the limits, and is the default when it is no number', () => {
    expect(clampBudget(16000)).toBe(16000)
    expect(clampBudget(12.6)).toBe(1000)
    expect(clampBudget(2500.4)).toBe(2500)
    expect(clampBudget(900000)).toBe(64000)
    expect(clampBudget(null)).toBe(16000)
    expect(clampBudget('abc')).toBe(16000)
    expect(clampBudget(-5)).toBe(16000)
  })

  it('is tidied only in an edit that carries one', () => {
    expect(tidyConfigEdit({ ai_mode: 'chat' })).toEqual({ ai_mode: 'chat' })
    expect(tidyConfigEdit({ chat_budget_tokens: null })).toEqual({ chat_budget_tokens: 16000 })
    expect(tidyConfigEdit({ chat_budget_tokens: 70000 })).toEqual({ chat_budget_tokens: 64000 })
  })
})
