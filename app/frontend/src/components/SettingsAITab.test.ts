import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import SettingsAITab from './SettingsAITab.svelte'
import { llmConfig, loadedForm } from './settingsFixtures'

describe('SettingsAITab', () => {
  it('shows how the AI behaves', async () => {
    const { form } = await loadedForm()
    render(SettingsAITab, { form })
    expect(screen.getByText('AI Behavior')).toBeInTheDocument()
    expect(screen.getByLabelText('Chat Mode')).toHaveDisplayValue('Edit — AI fills in card fields')
    expect(screen.getByLabelText('Minimum Suggestion Confidence')).toHaveDisplayValue('Any (show all suggestions)')
    expect(screen.getByLabelText('Response budget')).toHaveDisplayValue('Warn when budget exceeded')
    expect(screen.getByLabelText('Budget per reply (output tokens)')).toHaveValue(16000)
    expect(screen.getByLabelText('Conversation cache')).toHaveDisplayValue('5 minutes — cheaper')
    expect(screen.getByText(/Replies can run past the budget \(up to 64,000 tokens\)/)).toBeInTheDocument()
  })

  it('edits the working copy only, and Save sends just what changed', async () => {
    const { form, updateLLMConfig } = await loadedForm()
    render(SettingsAITab, { form })
    await userEvent.selectOptions(screen.getByLabelText('Chat Mode'), 'Suggest — approve each edit')
    await userEvent.selectOptions(screen.getByLabelText('Conversation cache'), '1 hour — for long sessions')
    await userEvent.type(screen.getByLabelText('Additional Context for AI'), 'I write in British English')
    expect(screen.getByText(/The cache lasts an hour/)).toBeInTheDocument()
    expect(updateLLMConfig).not.toHaveBeenCalled()
    expect(form.dirty).toBe(true)
    expect(await form.save()).toEqual([])
    expect(updateLLMConfig).toHaveBeenCalledWith({ ai_mode: 'suggest', prompt_cache: '1h', context: 'I write in British English' })
  })

  it('keeps the budget field on show with no budget, disabled, saying what turns it on', async () => {
    const { form } = await loadedForm()
    render(SettingsAITab, { form })
    await userEvent.selectOptions(screen.getByLabelText('Response budget'), 'No budget')
    expect(screen.getByLabelText('Budget per reply (output tokens)')).toBeDisabled()
    expect(screen.getByText('Used when the response budget warns or stops.')).toBeInTheDocument()
    expect(screen.getByText(/without warnings/)).toBeInTheDocument()
  })

  it('shows the providers, models and routers, and saves their changes with the rest', async () => {
    const { form, updateLLMRouting } = await loadedForm()
    render(SettingsAITab, { form })
    expect(screen.getByRole('region', { name: 'API providers' })).toHaveTextContent('Work Claude')
    form.ai.setDefault('model:m-llama')
    expect(updateLLMRouting).not.toHaveBeenCalled()
    expect(await form.save()).toEqual([])
    expect(updateLLMRouting).toHaveBeenCalledWith(expect.objectContaining({ default: 'model:m-llama' }))
  })

  it('shows only the fields the search leaves on show', async () => {
    const { form } = await loadedForm()
    render(SettingsAITab, { form, visible: (key: string) => key === 'prompt_cache' })
    expect(screen.getByLabelText('Conversation cache')).toBeInTheDocument()
    expect(screen.getByText('AI Behavior')).toBeInTheDocument()
    expect(screen.queryByLabelText('Chat Mode')).toBeNull()
    expect(screen.queryByText('API providers')).toBeNull()
  })

  it('puts the CLI providers first once chats run on one, and says what is only for API models', async () => {
    const order = () => screen.getAllByRole('region').map((region) => region.querySelector('h3')?.textContent?.trim())
    const api = await loadedForm()
    const { unmount } = render(SettingsAITab, { form: api.form })
    expect(order()).toEqual(['API providers', 'Use For', 'Routers', 'CLI providers, through UNCLI', 'Agents', 'AI Behavior'])
    expect(screen.queryByText(/Chats on a CLI don't use this/)).toBeNull()
    unmount()
    const cli = await loadedForm({ server: { getLLMConfig: async () => ({ ...llmConfig, chat_engine: 'uncli' }) } })
    render(SettingsAITab, { form: cli.form })
    expect(order()).toEqual(['CLI providers, through UNCLI', 'API providers', 'Use For', 'Routers', 'Agents', 'AI Behavior'])
    expect(screen.getAllByText(/Chats on a CLI don't use this/)).toHaveLength(2)
    expect(screen.getByText(/^For API models only/)).toBeInTheDocument()
  })

  it('saves a budget put within the limits', async () => {
    const { form, updateLLMConfig } = await loadedForm()
    render(SettingsAITab, { form })
    await fireEvent.input(screen.getByLabelText('Budget per reply (output tokens)'), { target: { value: '900000' } })
    await form.save()
    expect(updateLLMConfig).toHaveBeenCalledWith({ chat_budget_tokens: 64000 })
  })
})
