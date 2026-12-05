import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { LLMModel } from '../../lib/api/contract.gen'
import { haiku, opus } from '../../lib/llm/fixtures'
import type { ModelTestResult } from '../../lib/llm/settings.svelte'
import LLMModelRow from './LLMModelRow.svelte'

function setup(model: LLMModel = opus, test?: ModelTestResult) {
  const handlers = { onchange: vi.fn(), ontest: vi.fn(), ondelete: vi.fn() }
  const view = render(LLMModelRow, { model, test, ...handlers })
  return { ...handlers, view }
}

describe('LLMModelRow', () => {
  it('shows the model as 1.0 did: on, its label, its name, its tier, whether it takes tools', () => {
    setup()
    expect(screen.getByRole('checkbox', { name: 'Use Opus' })).toBeChecked()
    expect(screen.getByLabelText('Label for claude-opus-5')).toHaveValue('Opus')
    expect(screen.getByLabelText('Model name of Opus')).toHaveValue('claude-opus-5')
    expect(screen.getByLabelText('Tier of Opus')).toHaveDisplayValue('Powerful tier')
    expect(screen.getByLabelText('Tools')).toBeChecked()
  })

  it('reports each change as a patch', async () => {
    const { onchange } = setup(haiku)
    await userEvent.click(screen.getByRole('checkbox', { name: 'Use claude-haiku-5' }))
    expect(onchange).toHaveBeenLastCalledWith({ enabled: true })
    await userEvent.type(screen.getByLabelText('Label for claude-haiku-5'), 'Haiku{Enter}')
    expect(onchange).toHaveBeenLastCalledWith({ label: 'Haiku' })
    await userEvent.selectOptions(screen.getByLabelText('Tier of claude-haiku-5'), 'Balanced tier')
    expect(onchange).toHaveBeenLastCalledWith({ tier: 'balanced' })
    await userEvent.click(screen.getByLabelText('Tools'))
    expect(onchange).toHaveBeenLastCalledWith({ supports_tools: false })
  })

  it('never reports an emptied name: a model has to have one', async () => {
    const { onchange } = setup()
    await userEvent.clear(screen.getByLabelText('Model name of Opus'))
    await userEvent.tab()
    expect(onchange).not.toHaveBeenCalled()
    expect(screen.getByLabelText('Model name of Opus')).toHaveValue('claude-opus-5')
  })

  it('asks for a test and a delete, and shows how the test went', async () => {
    const { ontest, ondelete } = setup(opus, { phase: 'ok', model: 'claude-opus-5-20270101' })
    expect(screen.getByRole('status')).toHaveTextContent('Connected (claude-opus-5-20270101)')
    await userEvent.click(screen.getByRole('button', { name: 'Test Opus' }))
    expect(ontest).toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Delete Opus' }))
    expect(ondelete).toHaveBeenCalled()
  })

  it('says why a test failed, and cannot be tested again while one runs', () => {
    const { view } = setup(opus, { phase: 'failed', error: 'the key was refused' })
    expect(screen.getByRole('status')).toHaveTextContent("Couldn't get a reply: the key was refused")
    view.unmount()
    setup(opus, { phase: 'running' })
    expect(screen.getByRole('button', { name: 'Test Opus' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Test Opus' })).toHaveAttribute('title', 'Testing…')
  })
})
