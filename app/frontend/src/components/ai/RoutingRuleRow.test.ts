import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { claude, local, router, routing } from '../../lib/llm/fixtures'
import RoutingRuleRow from './RoutingRuleRow.svelte'

const [low, high] = router.rules!

function setup(rule = low!, expanded = true) {
  const handlers = { ontoggle: vi.fn(), onchange: vi.fn(), onremove: vi.fn() }
  render(RoutingRuleRow, { rule, position: 2, routing: routing(), providers: [claude, local], expanded, ...handlers })
  return handlers
}

describe('RoutingRuleRow', () => {
  it('reads as a sentence while closed, and opens and removes when asked', async () => {
    const { ontoggle, onremove } = setup(high, false)
    const toggle = screen.getByRole('button', { name: /Hard ones/ })
    expect(toggle).toHaveTextContent('#2')
    expect(toggle).toHaveTextContent('High complexity · with tools → Opus')
    expect(toggle).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByLabelText('Rule name')).toBeNull()
    await userEvent.click(toggle)
    expect(ontoggle).toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Remove rule 2' }))
    expect(onremove).toHaveBeenCalled()
  })

  it('shows the conditions it has while open', () => {
    setup(high)
    expect(screen.getByLabelText('Rule name')).toHaveValue('Hard ones')
    expect(screen.getByRole('checkbox', { name: 'High' })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Low' })).not.toBeChecked()
    expect(screen.getByLabelText('Tools')).toHaveDisplayValue('Only when tools are offered')
    expect(screen.getByLabelText('Use')).toHaveDisplayValue('Opus')
  })

  it('reports each condition changed as the whole rule', async () => {
    const { onchange } = setup()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Medium' }))
    expect(onchange).toHaveBeenLastCalledWith({ ...low, bands: ['low', 'medium'] })
    await userEvent.click(screen.getByRole('checkbox', { name: 'Low' }))
    expect(onchange).toHaveBeenLastCalledWith({ ...low, bands: [] })
    await userEvent.click(screen.getByRole('checkbox', { name: 'Agents' }))
    expect(onchange).toHaveBeenLastCalledWith({ ...low, tasks: ['agent_run'] })
    await userEvent.type(screen.getByLabelText('Message contains any of'), 'summarise{Enter}')
    expect(onchange).toHaveBeenLastCalledWith({ ...low, keywords: ['summarise'] })
    await userEvent.type(screen.getByLabelText('Min'), '200{Enter}')
    expect(onchange).toHaveBeenLastCalledWith({ ...low, min_tokens: 200 })
    await userEvent.selectOptions(screen.getByLabelText('Tools'), 'Only when no tools are offered')
    expect(onchange).toHaveBeenLastCalledWith({ ...low, tools: 'no' })
    await userEvent.selectOptions(screen.getByLabelText('Use'), 'llama3.1')
    expect(onchange).toHaveBeenLastCalledWith({ ...low, target: 'model:m-llama' })
    await userEvent.type(screen.getByLabelText('Rule name'), 'Small talk{Enter}')
    expect(onchange).toHaveBeenLastCalledWith({ ...low, name: 'Small talk' })
  })

  it('offers tiers and models to send to, never a router', () => {
    setup()
    expect(screen.getByRole('option', { name: 'Fast tier' })).toBeInTheDocument()
    expect(screen.queryByRole('option', { name: 'Auto · Everyday' })).toBeNull()
  })
})
