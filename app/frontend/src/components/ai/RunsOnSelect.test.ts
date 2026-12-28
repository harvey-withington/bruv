import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { UncliProvider } from '../../lib/api/contract.gen'
import type { UncliChatChoice } from '../../lib/chat/uncli'
import RunsOnSelect from './RunsOnSelect.svelte'

const providers: UncliProvider[] = [{ id: 'claude', name: 'Claude Code', ready: true, models: [{ id: 'opus', label: 'Opus' }], board_tools: true, default_model: 'opus' }]

describe('RunsOnSelect', () => {
  it('chooses for card chats, and for project chats, the same unless chosen', async () => {
    const choice: UncliChatChoice = ({ uncli_runs_on: { provider: 'claude', model: 'opus' }, uncli_project_runs_on: { provider: '', model: '' }, uncli_carry_on: false })
    render(RunsOnSelect, { providers, choice })
    const card = screen.getByLabelText('New card chats open on')
    const project = screen.getByLabelText('New project chats open on')
    expect(card).toHaveDisplayValue('Claude Code · Opus')
    expect(project).toHaveDisplayValue('Same as card chats')
    await userEvent.selectOptions(project, 'Claude Code · its default (Opus)')
    expect(choice.uncli_project_runs_on).toEqual({ provider: 'claude', model: '' })
    await userEvent.selectOptions(card, "UNCLI's default")
    expect(choice.uncli_runs_on).toEqual({ provider: '', model: '' })
    await userEvent.click(screen.getByRole('checkbox', { name: 'Carry on chats a restart cut off' }))
    expect(choice.uncli_carry_on).toBe(true)
  })
})
