import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { LLMAccount } from '../../lib/api/contract.gen'
import { claude, kinds, loadedLLM, local } from '../../lib/llm/fixtures'
import LLMProviderForm from './LLMProviderForm.svelte'

/** A provider in the settings' working copy, as the list hands it to the form. */
async function provider(account: LLMAccount) {
  const { llm } = await loadedLLM({ listLLMAccounts: async () => [account] })
  return { llm, account: llm.accounts[0]! }
}

describe('LLMProviderForm', () => {
  it('adds a provider with what was filled in', async () => {
    const oncreate = vi.fn()
    render(LLMProviderForm, { kinds, oncreate, oncancel: vi.fn() })
    await userEvent.type(screen.getByLabelText('Label'), 'Mine')
    await userEvent.selectOptions(screen.getByLabelText('Provider'), 'OpenAI')
    await userEvent.type(screen.getByLabelText('API Key'), 'sk-secret')
    expect(screen.getByLabelText('Base URL')).toHaveAttribute('placeholder', 'Leave blank for default')
    await userEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(oncreate).toHaveBeenCalledWith({ label: 'Mine', provider: 'openai', base_url: '', api_key: 'sk-secret' })
  })

  it('needs a base URL for an OpenAI-compatible provider, and says so; Enter in a field adds', async () => {
    const oncreate = vi.fn()
    render(LLMProviderForm, { kinds, oncreate })
    await userEvent.selectOptions(screen.getByLabelText('Provider'), 'OpenAI-compatible (OpenRouter, LM Studio…)')
    expect(screen.getByRole('button', { name: 'Add' })).toBeDisabled()
    expect(screen.getByText('This kind of provider needs a base URL.')).toBeInTheDocument()
    expect(screen.getByLabelText('API Key (optional)')).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Base URL'), 'http://localhost:1234/v1{Enter}')
    expect(oncreate).toHaveBeenCalledWith({ label: '', provider: 'openai_compatible', base_url: 'http://localhost:1234/v1', api_key: '' })
  })

  it('has no key field for a provider that takes none, and the kind of one in the list is fixed', async () => {
    const { account } = await provider(local)
    render(LLMProviderForm, { kinds, account })
    expect(screen.queryByLabelText('API Key')).toBeNull()
    expect(screen.getByLabelText('Provider')).toBeDisabled()
    expect(screen.queryByRole('button', { name: 'Add' })).toBeNull()
  })

  it('edits the working copy, never shows a saved key, only that there is one', async () => {
    const { llm, account } = await provider(claude)
    render(LLMProviderForm, { kinds, account })
    expect(screen.getByLabelText('API Key')).toHaveValue('')
    expect(screen.getByText('A key is saved: ••••wxyz. It is never shown again.')).toBeInTheDocument()
    await userEvent.clear(screen.getByLabelText('Label'))
    await userEvent.type(screen.getByLabelText('Label'), 'Home Claude')
    await userEvent.type(screen.getByLabelText('API Key'), 'sk-new')
    expect(account.fields).toMatchObject({ label: 'Home Claude', api_key: 'sk-new' })
    expect(llm.dirty).toBe(true)
  })

  it('warns that a new base URL forgets the saved key, until the key is typed again', async () => {
    const { account } = await provider(claude)
    render(LLMProviderForm, { kinds, account })
    expect(screen.queryByRole('status')).toBeNull()
    await userEvent.type(screen.getByLabelText('Base URL'), 'https://proxy.test')
    expect(screen.getByRole('status')).toHaveTextContent('Saving a new base URL forgets the saved API key')
    await userEvent.type(screen.getByLabelText('API Key'), 'sk-again')
    expect(screen.queryByRole('status')).toBeNull()
  })

  it('forgets the key on Save, and says so', async () => {
    const { llm, account } = await provider(claude)
    const onforget = vi.fn(() => llm.forgetKey(account))
    render(LLMProviderForm, { kinds, account, onforget })
    await userEvent.click(screen.getByRole('button', { name: 'Forget key' }))
    expect(onforget).toHaveBeenCalledOnce()
    expect(await screen.findByText('The saved key is forgotten when you save.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Forget key' })).toBeDisabled()
  })

  it('says no key is saved, with nothing to forget', async () => {
    const { account } = await provider({ ...claude, has_key: false, key_hint: '' })
    render(LLMProviderForm, { kinds, account })
    expect(screen.getByText('No key is saved.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Forget key' })).toBeDisabled()
  })
})
