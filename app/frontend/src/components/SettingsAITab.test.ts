import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import SettingsAITab from './SettingsAITab.svelte'
import { loadedForm } from './settingsFixtures'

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

  it('drops the budget field with no budget, as 1.0 did, and says what that means', async () => {
    const { form } = await loadedForm()
    render(SettingsAITab, { form })
    await userEvent.selectOptions(screen.getByLabelText('Response budget'), 'No budget')
    expect(screen.queryByLabelText('Budget per reply (output tokens)')).toBeNull()
    expect(screen.getByText(/without warnings/)).toBeInTheDocument()
  })

  it('shows only the fields the search leaves on show', async () => {
    const { form } = await loadedForm()
    render(SettingsAITab, { form, visible: (key: string) => key === 'prompt_cache' })
    expect(screen.getByLabelText('Conversation cache')).toBeInTheDocument()
    expect(screen.getByText('AI Behavior')).toBeInTheDocument()
    expect(screen.queryByLabelText('Chat Mode')).toBeNull()
    expect(screen.queryByText('Providers')).toBeNull()
  })

  it('saves a budget put within the limits', async () => {
    const { form, updateLLMConfig } = await loadedForm()
    render(SettingsAITab, { form })
    await fireEvent.input(screen.getByLabelText('Budget per reply (output tokens)'), { target: { value: '900000' } })
    await form.save()
    expect(updateLLMConfig).toHaveBeenCalledWith({ chat_budget_tokens: 64000 })
  })
})
