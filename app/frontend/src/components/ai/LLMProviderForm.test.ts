import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { confirmState } from '../../lib/confirm.svelte'
import { claude, kinds, local } from '../../lib/llm/fixtures'
import LLMProviderForm from './LLMProviderForm.svelte'

describe('LLMProviderForm', () => {
  it('adds a provider with what was filled in', async () => {
    const oncreate = vi.fn(async () => true)
    render(LLMProviderForm, { kinds, oncreate, oncancel: vi.fn() })
    await userEvent.type(screen.getByLabelText('Label'), 'Mine')
    await userEvent.selectOptions(screen.getByLabelText('Provider'), 'OpenAI')
    await userEvent.type(screen.getByLabelText('API Key'), 'sk-secret')
    expect(screen.getByLabelText('Base URL')).toHaveAttribute('placeholder', 'Leave blank for default')
    await userEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(oncreate).toHaveBeenCalledWith({ provider: 'openai', label: 'Mine', api_key: 'sk-secret' })
  })

  it('needs a base URL for an OpenAI-compatible provider, and says so; Enter in a field adds', async () => {
    const oncreate = vi.fn(async () => true)
    render(LLMProviderForm, { kinds, oncreate })
    await userEvent.selectOptions(screen.getByLabelText('Provider'), 'OpenAI-compatible (OpenRouter, LM Studio…)')
    expect(screen.getByRole('button', { name: 'Add' })).toBeDisabled()
    expect(screen.getByText('This kind of provider needs a base URL.')).toBeInTheDocument()
    expect(screen.getByLabelText('API Key (optional)')).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Base URL'), 'http://localhost:1234/v1{Enter}')
    expect(oncreate).toHaveBeenCalledWith({ provider: 'openai_compatible', base_url: 'http://localhost:1234/v1' })
  })

  it('has no key field for a provider that takes none, and the kind of a saved one is fixed', () => {
    render(LLMProviderForm, { kinds, account: local, onupdate: vi.fn(async () => true) })
    expect(screen.queryByLabelText('API Key')).toBeNull()
    expect(screen.getByLabelText('Provider')).toBeDisabled()
  })

  it('never shows a saved key, only that there is one, and sends one only when typed', async () => {
    const onupdate = vi.fn(async () => true)
    render(LLMProviderForm, { kinds, account: claude, onupdate })
    expect(screen.getByLabelText('API Key')).toHaveValue('')
    expect(screen.getByText('A key is saved: ••••wxyz. It is never shown again.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save provider' })).toBeDisabled()

    await userEvent.clear(screen.getByLabelText('Label'))
    await userEvent.type(screen.getByLabelText('Label'), 'Home Claude')
    await userEvent.click(screen.getByRole('button', { name: 'Save provider' }))
    expect(onupdate).toHaveBeenLastCalledWith({ label: 'Home Claude' })

    await userEvent.type(screen.getByLabelText('API Key'), 'sk-new')
    await userEvent.click(screen.getByRole('button', { name: 'Save provider' }))
    expect(onupdate).toHaveBeenLastCalledWith({ label: 'Home Claude', api_key: 'sk-new' })
  })

  it('warns that a new base URL forgets the saved key, until the key is typed again', async () => {
    render(LLMProviderForm, { kinds, account: claude, onupdate: vi.fn(async () => true) })
    expect(screen.queryByRole('status')).toBeNull()
    await userEvent.type(screen.getByLabelText('Base URL'), 'https://proxy.test')
    expect(screen.getByRole('status')).toHaveTextContent('Saving a new base URL forgets the saved API key')
    await userEvent.type(screen.getByLabelText('API Key'), 'sk-again')
    expect(screen.queryByRole('status')).toBeNull()
  })

  it('forgets the key only once confirmed', async () => {
    const onupdate = vi.fn(async () => true)
    render(LLMProviderForm, { kinds, account: claude, onupdate })
    await userEvent.click(screen.getByRole('button', { name: 'Forget key' }))
    expect(confirmState.pending).toMatchObject({ title: 'Forget the API key of Work Claude?', confirmLabel: 'Forget key' })
    confirmState.answer(false)
    await Promise.resolve()
    expect(onupdate).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Forget key' }))
    confirmState.answer(true)
    await waitFor(() => expect(onupdate).toHaveBeenCalledWith({ api_key: '' }))
  })

  it('shows the account as saved once it changes, and leaves what is typed alone when it has not', async () => {
    const view = render(LLMProviderForm, { kinds, account: claude, onupdate: vi.fn(async () => true) })
    await userEvent.type(screen.getByLabelText('API Key'), 'sk-new')
    await view.rerender({ account: { ...claude, key_hint: 'abcd' } })
    expect(screen.getByLabelText('API Key')).toHaveValue('')
    expect(screen.getByText(/••••abcd/)).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Label'), ' 2')
    await view.rerender({ account: { ...claude, key_hint: 'abcd' } })
    expect(screen.getByLabelText('Label')).toHaveValue('Work Claude 2')
  })

  it('says no key is saved, with nothing to forget', () => {
    render(LLMProviderForm, { kinds, account: { ...claude, has_key: false, key_hint: '' }, onupdate: vi.fn(async () => true) })
    expect(screen.getByText('No key is saved.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Forget key' })).toBeDisabled()
  })
})
