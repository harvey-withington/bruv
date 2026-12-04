import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { RoutePreview, Task } from '../../lib/api/contract.gen'
import { routing } from '../../lib/llm/fixtures'
import RouteTryIt from './RouteTryIt.svelte'

const answer: RoutePreview = {
  assessment: { score: 72, band: 'high', message_tokens: 40, signals: [{ key: 'reasoning_keyword', points: 30, detail: 'prove' }, { key: 'tools', points: 10 }, { key: 'light_keyword', points: -15 }] },
  model_id: 'm-opus',
  via: 'rule',
  rule_index: 2,
  rule_name: 'Hard ones',
}

function setup(preview: (task: Task, message: string, tools: boolean) => Promise<RoutePreview>, doc = routing()) {
  return render(RouteTryIt, { routing: doc, preview, delay: 0 })
}

describe('RouteTryIt', () => {
  it('shows nothing until a message is typed, then the pick, how, the score and its signals', async () => {
    const preview = vi.fn(async () => answer)
    setup(preview)
    expect(screen.queryByRole('status')).toBeNull()
    await userEvent.type(screen.getByLabelText('A message to try'), 'prove it')
    const result = await screen.findByRole('status')
    expect(preview).toHaveBeenLastCalledWith('card_chat', 'prove it', true)
    expect(result).toHaveTextContent('Opus rule Hard ones')
    expect(result).toHaveTextContent('High complexity (score 72)')
    expect(result).toHaveTextContent('+30 reasoning words (prove)')
    expect(result).toHaveTextContent('+10 tools offered')
    expect(result).toHaveTextContent('-15 light task')
  })

  it('asks again when the task, the tools or the routing change', async () => {
    const preview = vi.fn(async () => answer)
    const view = setup(preview)
    await userEvent.type(screen.getByLabelText('A message to try'), 'hi')
    await screen.findByRole('status')
    await userEvent.selectOptions(screen.getByLabelText('Task to try it as'), 'Agents')
    await waitFor(() => expect(preview).toHaveBeenLastCalledWith('agent_run', 'hi', true))
    await userEvent.click(screen.getByLabelText('Tools offered'))
    await waitFor(() => expect(preview).toHaveBeenLastCalledWith('agent_run', 'hi', false))
    const calls = preview.mock.calls.length
    await view.rerender({ routing: { ...routing(), default: '' } })
    await waitFor(() => expect(preview.mock.calls.length).toBe(calls + 1))
  })

  it('names a rule by its place when it has no name, and says how else a model was come by', async () => {
    const view = setup(async () => ({ ...answer, rule_name: '' }))
    await userEvent.type(screen.getByLabelText('A message to try'), 'a')
    expect(await screen.findByRole('status')).toHaveTextContent('Opus rule #2')
    view.unmount()
    setup(async () => ({ ...answer, model_id: 'm-llama', via: 'fallback' }))
    await userEvent.type(screen.getByLabelText('A message to try'), 'a')
    expect(await screen.findByRole('status')).toHaveTextContent('llama3.1 no rule matched: the fallback')
  })

  it('says so when no model fits', async () => {
    setup(async () => ({ assessment: answer.assessment, model_id: '' }))
    await userEvent.type(screen.getByLabelText('A message to try'), 'a')
    expect(await screen.findByRole('status')).toHaveTextContent('No model no model that is on fits')
  })

  it('says why the route could not be worked out, and clears when the message is emptied', async () => {
    setup(async () => Promise.reject(new Error('no router with id "r-auto"')))
    await userEvent.type(screen.getByLabelText('A message to try'), 'a')
    expect(await screen.findByRole('alert')).toHaveTextContent('Couldn\'t work out the route: no router with id "r-auto"')
    await userEvent.clear(screen.getByLabelText('A message to try'))
    await waitFor(() => expect(screen.queryByRole('alert')).toBeNull())
  })
})
