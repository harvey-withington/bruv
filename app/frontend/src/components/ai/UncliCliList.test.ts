import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeAll, describe, expect, it, vi } from 'vitest'
import type { UncliProvider } from '../../lib/api/contract.gen'
import { defineFakeUncliChat, findUncliChat } from '../../lib/chat/uncli.fixtures'
import UncliCliList from './UncliCliList.svelte'

vi.mock('@goodegg/uncli-chat/element', () => ({}))
beforeAll(defineFakeUncliChat)

const providers: UncliProvider[] = [
  { id: 'claude', name: 'Claude Code', ready: false, reason: "Claude Code isn't signed in", models: [] },
  { id: 'codex', name: 'Codex', ready: false, reason: "Codex isn't installed", models: [] },
]
const reach = { url: 'http://ripped:9870/uncli', token: 'phone' }

describe('UncliCliList', () => {
  it("sets up UNCLI's first CLI in UNCLI's own steps, then reads the CLIs again", async () => {
    const onchanged = vi.fn()
    render(UncliCliList, { providers, error: '', reach, onchanged })
    expect(screen.getAllByRole('button', { name: 'Set up' })).toHaveLength(1)
    await userEvent.click(screen.getByRole('button', { name: 'Set up' }))
    expect(screen.getByRole('dialog', { name: 'Set up Claude Code' })).toBeInTheDocument()
    const el = await findUncliChat()
    expect(el.getAttribute('src')).toBe('http://ripped:9870/uncli')
    expect(el.host?.headers?.()).toEqual({ Authorization: 'Bearer phone' })
    expect(el.session).toBe('')
    await userEvent.keyboard('{Escape}')
    expect(onchanged).toHaveBeenCalledOnce()
  })

  it("keeps Set up in sight, off, where UNCLI can't be reached", () => {
    render(UncliCliList, { providers, error: '', reach: null, unavailable: 'Save first.', onchanged: vi.fn() })
    expect(screen.getByRole('button', { name: 'Set up' })).toBeDisabled()
    expect(screen.getByText('Save first.')).toBeInTheDocument()
  })

  it('says while it reads, and when there are none', () => {
    const { unmount } = render(UncliCliList, { providers: null, error: '', reach, onchanged: vi.fn() })
    expect(screen.getByText('Loading…')).toBeInTheDocument()
    unmount()
    render(UncliCliList, { providers: [], error: '', reach, onchanged: vi.fn() })
    expect(screen.getByText(/no CLIs to choose from/)).toBeInTheDocument()
  })
})
