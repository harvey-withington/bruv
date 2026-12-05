import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { cardAgent, config, options } from '../../lib/agents/fixtures'
import AgentNotify from './AgentNotify.svelte'
import { openEditor } from './testing'

describe('AgentNotify', () => {
  it('chooses where and when to be told of a run', async () => {
    const { editor } = await openEditor(cardAgent({ config: config({ notify_on: ['failure'], notify_channel: 'email' }) }))
    render(AgentNotify, { editor, options: options() })
    expect(screen.getByText('Notifications')).toBeInTheDocument()
    const on = within(screen.getByRole('group', { name: 'Notify On' }))
    expect(on.getByRole('checkbox', { name: 'Failure' })).toBeChecked()
    await userEvent.click(on.getByRole('checkbox', { name: 'Success' }))
    expect(editor.draft.notify_on).toEqual(['failure', 'success'])
    const channel = within(screen.getByRole('group', { name: 'Channel' }))
    expect(channel.getByRole('checkbox', { name: 'System' })).not.toBeChecked()
    expect(channel.getByRole('checkbox', { name: 'Email' })).toBeChecked()
    await userEvent.click(channel.getByRole('checkbox', { name: 'Webhook' }))
    expect(editor.draft.notify_channel).toBe('email,webhook')
    await userEvent.click(channel.getByRole('checkbox', { name: 'Email' }))
    expect(editor.draft.notify_channel).toBe('webhook')
  })
})
