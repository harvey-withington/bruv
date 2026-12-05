import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { LLMRouter } from '../../lib/api/contract.gen'
import { claude, local, router, routing } from '../../lib/llm/fixtures'
import RouterEditor from './RouterEditor.svelte'

function setup(edited: LLMRouter = router) {
  const onchange = vi.fn()
  const preview = vi.fn(async () => ({ assessment: { score: 5, band: 'low' as const, signals: [], message_tokens: 1 }, model_id: 'm-llama', via: 'fallback' as const }))
  render(RouterEditor, { router: edited, routing: routing(), providers: [claude, local], onchange, preview })
  return { onchange, preview }
}
const last = (onchange: ReturnType<typeof vi.fn>): LLMRouter => onchange.mock.calls.at(-1)![0]

describe('RouterEditor', () => {
  it('shows the name, the rules in order, and the fallback', () => {
    setup()
    expect(screen.getByLabelText('Name')).toHaveValue('Everyday')
    expect(screen.getAllByRole('listitem').map((item) => item.textContent?.replace(/\s+/g, ' ').trim())).toEqual(['#1 Low complexity → Fast tier', '#2 Hard ones High complexity · with tools → Opus'])
    expect(screen.getByLabelText('Fallback')).toHaveDisplayValue('Balanced tier')
  })

  it('renames the router, but never to nothing', async () => {
    const { onchange } = setup()
    await userEvent.clear(screen.getByLabelText('Name'))
    await userEvent.tab()
    expect(onchange).not.toHaveBeenCalled()
    await userEvent.type(screen.getByLabelText('Name'), ' day{Enter}')
    expect(last(onchange).name).toBe('Everyday day')
  })

  it('adds a rule aimed at the balanced tier and opens it; removes one without asking', async () => {
    const { onchange } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Add rule' }))
    const added = last(onchange).rules!.at(-1)!
    expect(added).toEqual({ id: expect.stringMatching(/^[0-9a-f]{8}$/), target: 'tier:balanced' })
    await userEvent.click(screen.getByRole('button', { name: 'Remove rule 1' }))
    expect(last(onchange).rules!.map((rule) => rule.id)).toEqual(['rule-high'])
  })

  it('opens one rule at a time and saves a change to it in place', async () => {
    const { onchange } = setup()
    await userEvent.click(screen.getByRole('button', { name: /#1/ }))
    await userEvent.click(within(screen.getByRole('group', { name: 'Complexity' })).getByRole('checkbox', { name: 'High' }))
    expect(last(onchange).rules!.map((rule) => rule.bands)).toEqual([['low', 'high'], ['high']])
    await userEvent.click(screen.getByRole('button', { name: /#2/ }))
    // The router's name, and the one open rule's.
    expect(screen.getAllByLabelText('Name')).toHaveLength(2)
    expect(screen.getAllByLabelText('Name')[1]).toHaveValue('Hard ones')
  })

  it('changes the fallback, the thresholds and the scoring words', async () => {
    const { onchange } = setup()
    await userEvent.selectOptions(screen.getByLabelText('Fallback'), 'Opus')
    expect(last(onchange).fallback).toBe('model:m-opus')
    await userEvent.click(screen.getByText('Complexity scoring'))
    expect(screen.getByLabelText('Medium from score')).toHaveValue(30)
    await userEvent.clear(screen.getByLabelText('High from score'))
    await userEvent.type(screen.getByLabelText('High from score'), '75{Enter}')
    expect(last(onchange).thresholds).toEqual({ medium: 30, high: 75 })
    await userEvent.clear(screen.getByLabelText('Medium from score'))
    await userEvent.tab()
    expect(last(onchange).thresholds.medium).toBeUndefined()
    await userEvent.type(screen.getByLabelText('Words that raise complexity'), 'prove, derive{Enter}')
    expect(last(onchange).reasoning_keywords).toEqual(['prove', 'derive'])
  })

  it('tries a message against this router', async () => {
    const { preview } = setup()
    await userEvent.type(screen.getByLabelText('A message to try'), 'hi')
    expect(await screen.findByRole('status')).toHaveTextContent('llama3.1')
    expect(preview).toHaveBeenLastCalledWith('card_chat', 'hi', true)
  })

  it('shows a router with no rules with only the way to add one', () => {
    setup({ ...router, rules: [] })
    expect(screen.queryByRole('button', { name: /#1/ })).toBeNull()
    expect(screen.getByRole('button', { name: 'Add rule' })).toBeInTheDocument()
  })
})
