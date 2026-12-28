import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import type { AgentModelOption, CardAgent } from '../../lib/api/contract.gen'
import { ai } from '../../lib/llm/ai.svelte'
import { claude, routing } from '../../lib/llm/fixtures'
import AgentSetup from './AgentSetup.svelte'
import { openEditor } from './testing'

const antigravity: AgentModelOption[] = [{ ref: 'cli:antigravity', label: 'Antigravity (CLI)', kind: 'cli' }]

async function setup(agent?: CardAgent, clis: AgentModelOption[] | null = []) {
  const made = await openEditor(agent)
  render(AgentSetup, { editor: made.editor, clis })
  return made
}

beforeEach(() => ai.disconnect())

describe('AgentSetup', () => {
  it('takes the agent’s goal', async () => {
    const { editor } = await setup()
    const goal = screen.getByRole('textbox', { name: 'Goal' })
    expect(goal).toHaveAttribute('placeholder', 'Describe what this agent should do…')
    await userEvent.type(goal, ' Daily.')
    expect(editor.draft.goal).toBe('Check the fares to Bali. Daily.')
  })

  it('runs on the model set for agent runs unless another is chosen', async () => {
    ai.routing = routing()
    ai.providers = [{ id: claude.id, label: claude.label, provider: claude.provider }]
    const { editor } = await setup()
    expect(screen.getByText('AI Model')).toBeInTheDocument()
    const model = screen.getByRole('combobox', { name: 'AI Model' })
    expect(model).toHaveValue('')
    expect(model.querySelector('option[value=""]')?.textContent).toMatch(/^Default \(/)
    await userEvent.selectOptions(model, 'model:m-opus')
    expect(editor.draft.llm).toBe('model:m-opus')
  })

  it('says where to turn CLIs on while none is on offer', async () => {
    await setup()
    expect(screen.getByText(/choose CLIs for agents in Settings, AI/)).toBeInTheDocument()
  })

  it('offers the CLIs the settings allow, and says what a run on one is', async () => {
    const { editor } = await setup(undefined, antigravity)
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'AI Model' }), 'Antigravity (CLI)')
    expect(editor.draft.llm).toBe('cli:antigravity')
    expect(screen.getByText(/Runs once, unattended, on the CLI/)).toBeInTheDocument()
  })

  it("warns when the CLI can't be kept off the web and the agent has no web tool, or can't use its tools", async () => {
    const goose: AgentModelOption = { ref: 'cli:goose', label: 'Goose (CLI)', kind: 'cli', needs_web: true, supports_tools: false }
    const made = await openEditor()
    made.editor.draft.llm = 'cli:goose'
    made.editor.draft.allowed_tools = ['get_card']
    render(AgentSetup, { editor: made.editor, clis: [goose] })
    expect(screen.getByText(/can't be kept off the web/)).toBeInTheDocument()
    expect(screen.getByText(/can't use this agent's tools/)).toBeInTheDocument()
    made.editor.draft.allowed_tools = ['get_card', 'web_search']
    await waitFor(() => expect(screen.queryByText(/can't be kept off the web/)).not.toBeInTheDocument())
  })

  it("warns that an agent set to a CLI that isn't on offer won't run", async () => {
    const made = await openEditor()
    made.editor.draft.llm = 'cli:claude'
    render(AgentSetup, { editor: made.editor, clis: antigravity })
    expect(screen.getByRole('note')).toHaveTextContent("This CLI isn't available now, so the agent won't run")
    expect(screen.getByRole('combobox', { name: 'AI Model' })).toHaveDisplayValue('Missing (deleted)')
  })
})
