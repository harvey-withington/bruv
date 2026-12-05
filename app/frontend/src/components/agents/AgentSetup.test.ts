import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import type { CardAgent } from '../../lib/api/contract.gen'
import { ai } from '../../lib/llm/ai.svelte'
import { claude, routing } from '../../lib/llm/fixtures'
import AgentSetup from './AgentSetup.svelte'
import { openEditor } from './testing'

async function setup(agent?: CardAgent) {
  const made = await openEditor(agent)
  render(AgentSetup, { editor: made.editor })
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
})
