import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import SettingsAITab from './SettingsAITab.svelte'
import { loadedForm } from './settingsFixtures'

describe('SettingsAITab', () => {
  it('shows how the AI behaves', async () => {
    const { form } = await loadedForm()
    render(SettingsAITab, { form })
    expect(screen.getByLabelText('Chat mode')).toHaveDisplayValue('Edit: the AI fills in card fields')
    expect(screen.getByLabelText('Minimum suggestion confidence')).toHaveDisplayValue('Any (show every suggestion)')
    expect(screen.getByLabelText('Reply budget')).toHaveDisplayValue('Warn past the budget')
    expect(screen.getByLabelText('Budget per reply (output tokens)')).toHaveValue(16000)
    expect(screen.getByLabelText('Conversation cache')).toHaveDisplayValue('5 minutes, cheaper')
    expect(screen.getByText(/Replies can run past the budget \(up to 64,000 tokens\)/)).toBeInTheDocument()
  })

  it('edits the working copy only, and Save sends just what changed', async () => {
    const { form, updateLLMConfig } = await loadedForm()
    render(SettingsAITab, { form })
    await userEvent.selectOptions(screen.getByLabelText('Chat mode'), 'Suggest: you approve each edit')
    await userEvent.selectOptions(screen.getByLabelText('Conversation cache'), '1 hour, for long sessions')
    await userEvent.type(screen.getByLabelText('What the AI should know about you'), 'I write in British English')
    expect(screen.getByText(/The cache lasts an hour/)).toBeInTheDocument()
    expect(updateLLMConfig).not.toHaveBeenCalled()
    expect(form.dirty).toBe(true)
    expect(await form.save()).toEqual([])
    expect(updateLLMConfig).toHaveBeenCalledWith({ ai_mode: 'suggest', prompt_cache: '1h', context: 'I write in British English' })
  })

  it('keeps the budget field on show with no budget, disabled, saying why', async () => {
    const { form } = await loadedForm()
    render(SettingsAITab, { form })
    await userEvent.selectOptions(screen.getByLabelText('Reply budget'), 'No budget')
    expect(screen.getByLabelText('Budget per reply (output tokens)')).toBeDisabled()
    expect(screen.getByText('Not used while there is no budget. Choose Warn or Stop above to set one.')).toBeInTheDocument()
    expect(screen.getByText(/without a warning/)).toBeInTheDocument()
  })

  it('saves a budget put within the limits', async () => {
    const { form, updateLLMConfig } = await loadedForm()
    render(SettingsAITab, { form })
    await fireEvent.input(screen.getByLabelText('Budget per reply (output tokens)'), { target: { value: '900000' } })
    await form.save()
    expect(updateLLMConfig).toHaveBeenCalledWith({ chat_budget_tokens: 64000 })
  })
})
