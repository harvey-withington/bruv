import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeAll, describe, expect, it, vi } from 'vitest'
import { defineFakeUncliChat, findUncliChat } from '../../lib/chat/uncli.fixtures'
import UncliSetupDialog from './UncliSetupDialog.svelte'

vi.mock('@goodegg/uncli-chat/element', () => ({}))
beforeAll(defineFakeUncliChat)

describe('UncliSetupDialog', () => {
  it("shows UNCLI's own steps, with no session, signed in with the reach's token", async () => {
    const onclose = vi.fn()
    render(UncliSetupDialog, { reach: { url: 'http://127.0.0.1:9871/uncli', token: 'tok' }, cli: 'Claude Code', onclose })
    expect(screen.getByRole('dialog', { name: 'Set up Claude Code' })).toHaveTextContent('Close this once it')
    const el = await findUncliChat()
    expect(el.getAttribute('src')).toBe('http://127.0.0.1:9871/uncli')
    expect(el.host?.headers?.()).toEqual({ Authorization: 'Bearer tok' })
    await userEvent.keyboard('{Escape}')
    expect(onclose).toHaveBeenCalled()
  })
})
