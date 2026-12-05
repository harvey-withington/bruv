import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { cardAgent, config, options } from '../../lib/agents/fixtures'
import type { CardAgent } from '../../lib/api/contract.gen'
import { ai } from '../../lib/llm/ai.svelte'
import { claude, routing } from '../../lib/llm/fixtures'
import AgentSetup from './AgentSetup.svelte'
import { openEditor } from './testing'

async function setup(agent?: CardAgent) {
  const made = await openEditor(agent)
  render(AgentSetup, { editor: made.editor, options: options() })
  return made
}

beforeEach(() => ai.disconnect())

describe('AgentSetup', () => {
  it('switches the agent on and off and takes its goal', async () => {
    const { editor } = await setup(cardAgent({ config: config({ enabled: false }) }))
    const on = screen.getByRole('switch', { name: 'Agent on' })
    expect(on).toHaveAttribute('aria-checked', 'false')
    await userEvent.click(on)
    expect(editor.draft.enabled).toBe(true)
    await userEvent.type(screen.getByRole('textbox', { name: 'Goal' }), ' Daily.')
    expect(editor.draft.goal).toBe('Check the fares to Bali. Daily.')
  })

  it('chooses when and where to be told of a run', async () => {
    const { editor } = await setup(cardAgent({ config: config({ notify_on: ['failure'], notify_channel: 'email' }) }))
    expect(screen.getByRole('checkbox', { name: 'Fails' })).toBeChecked()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Succeeds' }))
    expect(editor.draft.notify_on).toEqual(['failure', 'success'])
    // In the app is always on.
    expect(screen.getByRole('checkbox', { name: 'In the app' })).toBeDisabled()
    expect(screen.getByRole('checkbox', { name: 'Email' })).toBeChecked()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Webhook' }))
    expect(editor.draft.notify_channel).toBe('email,webhook')
    await userEvent.click(screen.getByRole('checkbox', { name: 'Email' }))
    expect(editor.draft.notify_channel).toBe('webhook')
  })

  it('runs on the model set for agent runs unless another is chosen', async () => {
    ai.routing = routing()
    ai.providers = [{ id: claude.id, label: claude.label, provider: claude.provider }]
    const { editor } = await setup()
    const model = screen.getByRole('combobox', { name: 'AI model' })
    expect(model).toHaveValue('')
    await userEvent.selectOptions(model, 'model:m-opus')
    expect(editor.draft.llm).toBe('model:m-opus')
  })
})
