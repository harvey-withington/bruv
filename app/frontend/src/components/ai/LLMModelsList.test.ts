import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import type { ServerApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { claude, lastSaved, loadedLLM, local } from '../../lib/llm/fixtures'
import { toasts } from '../../lib/toast.svelte'
import LLMModelsList from './LLMModelsList.svelte'

async function setup(server: Partial<ServerApi> = {}, account = claude, discover = false) {
  const made = await loadedLLM(server)
  render(LLMModelsList, { llm: made.llm, account, discover })
  return made
}

beforeEach(() => {
  toasts.items = []
})

describe('LLMModelsList', () => {
  it("lists the provider's models and saves a change to one", async () => {
    const { updateLLMRouting } = await setup()
    expect(screen.getByLabelText('Model name of Opus')).toBeInTheDocument()
    expect(screen.queryByLabelText('Model name of llama3.1')).toBeNull()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Use claude-haiku-5' }))
    await waitFor(() => expect(lastSaved(updateLLMRouting).models[1]!.enabled).toBe(true))
  })

  it('adds a model manually, by the name asked for, suggesting the one the provider starts with', async () => {
    const { updateLLMRouting } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Add manually' }))
    await userEvent.type(screen.getByPlaceholderText('Model id, e.g. claude-opus-5'), 'claude-sonnet-5{Enter}')
    await waitFor(() => expect(lastSaved(updateLLMRouting).models.at(-1)).toMatchObject({ account_id: 'acc-claude', name: 'claude-sonnet-5', tier: 'balanced', enabled: true, supports_tools: true }))
    expect(await screen.findByLabelText('Model name of claude-sonnet-5')).toBeInTheDocument()
  })

  it('finds models: what the provider offers, less what is there, added with the tier it guessed', async () => {
    const { updateLLMRouting } = await setup({
      listLLMProviderModels: async () => [
        { id: 'claude-opus-5', tier: 'powerful' },
        { id: 'claude-sonnet-5', label: 'Claude Sonnet 5', tier: 'balanced' },
      ],
    })
    await userEvent.click(screen.getByRole('button', { name: 'Find models' }))
    expect(await screen.findByRole('checkbox', { name: /claude-opus-5/ })).toBeDisabled()
    await userEvent.click(screen.getByRole('checkbox', { name: /claude-sonnet-5/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Add (1)' }))
    await waitFor(() => expect(lastSaved(updateLLMRouting).models.at(-1)).toMatchObject({ name: 'claude-sonnet-5', label: 'Claude Sonnet 5', tier: 'balanced' }))
    expect(screen.getByRole('button', { name: 'Find models' })).toBeInTheDocument()
  })

  it('opens on Find models for a provider only just added, and warns that it has no models once that is closed', async () => {
    await setup({ getLLMRouting: async () => ({ models: [], routers: [], tasks: {} }), listLLMProviderModels: async () => [{ id: 'llama3.1', tier: 'balanced' }] }, local, true)
    expect(await screen.findByRole('checkbox', { name: /llama3.1/ })).toBeInTheDocument()
    expect(screen.queryByText(/No models yet/)).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(screen.getByText(/No models yet — AI can't use this provider until you add one/)).toBeInTheDocument()
  })

  it('tests a model and shows the answer beside it', async () => {
    await setup({ getLLMModelTest: async () => ({ model: 'claude-opus-5', reply: 'ok' }) })
    await userEvent.click(screen.getByRole('button', { name: 'Test Opus' }))
    expect(await screen.findByText('Connected (claude-opus-5)')).toBeInTheDocument()
  })

  it('deletes a model only once confirmed', async () => {
    const { updateLLMRouting } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Delete Opus' }))
    expect(confirmState.pending).toMatchObject({ title: 'Delete the model Opus?', message: 'Anything using it goes back to Default.' })
    confirmState.answer(false)
    await Promise.resolve()
    expect(updateLLMRouting).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Delete Opus' }))
    confirmState.answer(true)
    await waitFor(() => expect(screen.queryByLabelText('Model name of Opus')).toBeNull())
    expect(lastSaved(updateLLMRouting).default).toBe('')
  })
})
