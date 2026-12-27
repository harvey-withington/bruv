import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { loadedLLM } from '../../lib/llm/fixtures'
import LLMTaskTable from './LLMTaskTable.svelte'

describe('LLMTaskTable', () => {
  it('shows what serves each kind of work, and what Default means for the ones left on it', async () => {
    const { llm } = await loadedLLM()
    render(LLMTaskTable, { llm })
    expect(screen.getByLabelText('Default')).toHaveDisplayValue('Opus')
    expect(screen.getByLabelText('Agents')).toHaveDisplayValue('Auto · Everyday')
    expect(screen.getByLabelText('Card chat')).toHaveDisplayValue('Default (Opus)')
    expect(screen.getByText('The chat panel on a project board.')).toBeInTheDocument()
  })

  it('gives a task its own choice in the working copy, and puts it back on Default', async () => {
    const { llm } = await loadedLLM()
    render(LLMTaskTable, { llm })
    await userEvent.selectOptions(screen.getByLabelText('Card chat'), 'llama3.1')
    expect(llm.routing.tasks).toEqual({ agent_run: 'router:r-auto', card_chat: 'model:m-llama' })
    await userEvent.selectOptions(screen.getByLabelText('Agents'), 'Default (Opus)')
    expect(llm.routing.tasks).toEqual({ card_chat: 'model:m-llama' })
    await userEvent.selectOptions(screen.getByLabelText('Default'), 'First available model')
    expect(llm.routing.default).toBe('')
    expect(screen.getByLabelText('Project chat')).toHaveDisplayValue('Default (First available model)')
  })

  it('says what to do first while there is no model, as 1.0 did, with nothing to choose', async () => {
    const { llm } = await loadedLLM({ getLLMRouting: async () => ({ models: [], routers: [], tasks: {} }) })
    render(LLMTaskTable, { llm })
    expect(screen.getByText(/Add a model to a provider above/)).toBeInTheDocument()
    expect(screen.queryByLabelText('Default')).toBeNull()
  })

  it('says where chats on a CLI are set, with API models or none', async () => {
    const { llm } = await loadedLLM({ getLLMRouting: async () => ({ models: [], routers: [], tasks: {} }) })
    const { unmount } = render(LLMTaskTable, { llm, cliChats: 'This app: A CLI on DEVIANT' })
    expect(screen.getByText(/only for API models, and there are none.*under CLI providers \(This app: A CLI on DEVIANT\)/)).toBeInTheDocument()
    unmount()
    render(LLMTaskTable, { llm: (await loadedLLM()).llm, cliChats: 'This app: A CLI on DEVIANT' })
    expect(screen.getByText(/^For API models only/)).toBeInTheDocument()
    expect(screen.getByLabelText('Default')).toBeInTheDocument()
  })
})
