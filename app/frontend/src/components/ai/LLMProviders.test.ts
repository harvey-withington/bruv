import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import type { ServerApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { loadedLLM, opus } from '../../lib/llm/fixtures'
import { toasts } from '../../lib/toast.svelte'
import LLMProviders from './LLMProviders.svelte'

async function setup(server: Partial<ServerApi> = {}) {
  const made = await loadedLLM(server)
  render(LLMProviders, { llm: made.llm })
  return made
}
const row = (name: string) => screen.getByText(name).closest('li') as HTMLElement

beforeEach(() => {
  toasts.items = []
})

describe('LLMProviders', () => {
  it('lists the providers in order, each with its kind and how many models it has', async () => {
    await setup({ getLLMRouting: async () => ({ models: [opus], routers: [], tasks: {} }) })
    expect(screen.getAllByRole('listitem').map((item) => within(item).getByRole('button').textContent)).toEqual([expect.stringContaining('Work Claude'), expect.stringContaining('Local')])
    expect(row('Work Claude')).toHaveTextContent('Anthropic')
    expect(row('Work Claude')).toHaveTextContent('Models: 1')
    expect(row('Local')).toHaveTextContent('Ollama (local)')
    expect(within(row('Local')).getByText('No models')).toHaveAttribute('title', expect.stringContaining('Find models'))
  })

  it('opens one provider at a time, on its fields and its models', async () => {
    await setup()
    await userEvent.click(screen.getByRole('button', { name: /^Work Claude/ }))
    expect(screen.getByLabelText('Label')).toHaveValue('Work Claude')
    expect(screen.getByLabelText('Model name of Opus')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /^Local/ }))
    expect(screen.getByLabelText('Label')).toHaveValue('Local')
    expect(screen.queryByLabelText('Model name of Opus')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: /^Local/ }))
    expect(screen.queryByLabelText('Label')).toBeNull()
  })

  it('changes a provider in the working copy, saved with the dialog', async () => {
    const { llm, updateLLMAccount } = await setup()
    await userEvent.click(screen.getByRole('button', { name: /^Work Claude/ }))
    await userEvent.type(screen.getByLabelText('API Key'), 'sk-new')
    expect(screen.queryByRole('button', { name: 'Save provider' })).toBeNull()
    expect(updateLLMAccount).not.toHaveBeenCalled()
    await llm.save()
    expect(updateLLMAccount).toHaveBeenCalledWith('acc-claude', { api_key: 'sk-new' })
  })

  it('adds a provider to the list, then opens it on Find models, saving it first so the provider can be asked', async () => {
    const { createLLMAccount } = await setup({ listLLMProviderModels: async () => [{ id: 'gpt-5.5', tier: 'powerful' }] })
    await userEvent.click(screen.getByRole('button', { name: 'Add provider' }))
    await userEvent.selectOptions(screen.getByLabelText('Provider'), 'OpenAI')
    await userEvent.type(screen.getByLabelText('API Key'), 'sk-1')
    await userEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(await screen.findByRole('checkbox', { name: /gpt-5.5/ })).toBeInTheDocument()
    expect(createLLMAccount).toHaveBeenCalledExactlyOnceWith({ provider: 'openai', api_key: 'sk-1' })
    expect(within(row('New')).getByLabelText('Label')).toHaveValue('New')
    expect(screen.getByRole('button', { name: 'Add provider' })).toBeInTheDocument()
  })

  it('says why Find models could not ask, when the provider could not be saved', async () => {
    await setup({ createLLMAccount: async () => Promise.reject(new Error('disk full')) })
    await userEvent.click(screen.getByRole('button', { name: 'Add provider' }))
    await userEvent.type(screen.getByLabelText('Label'), 'Mine')
    await userEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(await screen.findByText("Couldn't list models: disk full")).toBeInTheDocument()
    expect(within(row('Mine')).getByLabelText('Label')).toHaveValue('Mine')
  })

  it('deletes a provider only once confirmed, saying what goes with it', async () => {
    const { llm, deleteLLMAccount } = await setup()
    await userEvent.click(screen.getByRole('button', { name: /^Work Claude/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }))
    expect(confirmState.pending).toMatchObject({ title: 'Delete the provider Work Claude?', message: 'Its API key and its 2 models go with it. Anything using them goes back to Default.' })
    confirmState.answer(false)
    await Promise.resolve()
    expect(llm.accounts).toHaveLength(2)
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }))
    confirmState.answer(true)
    await waitFor(() => expect(screen.queryByText('Work Claude')).toBeNull())
    expect(deleteLLMAccount).not.toHaveBeenCalled()
    await llm.save()
    expect(deleteLLMAccount).toHaveBeenCalledWith('acc-claude')
  })

  it('says what to do when there are no providers', async () => {
    await setup({ listLLMAccounts: async () => [] })
    expect(screen.getByText(/No AI providers yet. Add one/)).toBeInTheDocument()
  })
})
