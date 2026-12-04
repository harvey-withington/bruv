import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { lastSaved, loadedLLM } from '../../lib/llm/fixtures'
import LLMTaskTable from './LLMTaskTable.svelte'

describe('LLMTaskTable', () => {
  it('shows what serves each kind of work, and what Default means for the ones left on it', async () => {
    const { llm } = await loadedLLM()
    render(LLMTaskTable, { llm })
    expect(screen.getByLabelText('Default')).toHaveDisplayValue('Opus')
    expect(screen.getByLabelText('Agents')).toHaveDisplayValue('Auto · Everyday')
    expect(screen.getByLabelText('Card chat')).toHaveDisplayValue('Default (Opus)')
    expect(screen.getByText('The chat on a project.')).toBeInTheDocument()
  })

  it('saves a task its own choice, and puts it back on Default', async () => {
    const { llm, updateLLMRouting } = await loadedLLM()
    render(LLMTaskTable, { llm })
    await userEvent.selectOptions(screen.getByLabelText('Card chat'), 'llama3.1')
    await waitFor(() => expect(lastSaved(updateLLMRouting).tasks).toEqual({ agent_run: 'router:r-auto', card_chat: 'model:m-llama' }))
    await userEvent.selectOptions(screen.getByLabelText('Agents'), 'Default (Opus)')
    await waitFor(() => expect(lastSaved(updateLLMRouting).tasks).toEqual({ card_chat: 'model:m-llama' }))
    await userEvent.selectOptions(screen.getByLabelText('Default'), 'First available model')
    await waitFor(() => expect(lastSaved(updateLLMRouting).default).toBe(''))
    expect(screen.getByLabelText('Project chat')).toHaveDisplayValue('Default (First available model)')
  })

  it('stays on show with no models, disabled, saying what to do first', async () => {
    const { llm } = await loadedLLM({ getLLMRouting: async () => ({ models: [], routers: [], tasks: {} }) })
    render(LLMTaskTable, { llm })
    expect(screen.getByText(/Add a model to a provider above/)).toBeInTheDocument()
    expect(screen.getByLabelText('Default')).toBeDisabled()
    expect(screen.getByLabelText('Agents')).toBeDisabled()
  })
})
