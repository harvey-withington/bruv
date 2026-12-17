import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { UncliProvider } from '../../lib/api/contract.gen'
import RunsOnSelect from './RunsOnSelect.svelte'

const providers: UncliProvider[] = [{ id: 'claude', name: 'Claude Code', ready: true, models: [{ id: 'opus', label: 'Opus' }], default_model: 'opus' }]

describe('RunsOnSelect', () => {
  it('shows the choice and says each new one', async () => {
    const onchange = vi.fn()
    render(RunsOnSelect, { providers, value: { provider: 'claude', model: 'opus' }, onchange })
    const pick = screen.getByLabelText('New chats open on')
    expect(pick).toHaveDisplayValue('Claude Code · Opus')
    await userEvent.selectOptions(pick, "UNCLI's default")
    expect(onchange).toHaveBeenCalledWith({ provider: '', model: '' })
  })
})
