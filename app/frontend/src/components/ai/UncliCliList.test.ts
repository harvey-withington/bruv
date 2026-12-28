import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { UncliProvider } from '../../lib/api/contract.gen'
import UncliCliList from './UncliCliList.svelte'

vi.mock('../../lib/chat/uncliSetup.svelte', async (original) => {
  const { mockBackend } = await import('@goodegg/uncli-client/mock')
  return { ...(await original<typeof import('../../lib/chat/uncliSetup.svelte')>()), setupBackend: () => mockBackend() }
})

const providers: UncliProvider[] = [
  { id: 'claude', name: 'Claude Code', ready: false, reason: "Claude Code isn't signed in", models: [], board_tools: true },
  { id: 'codex', name: 'Codex', ready: false, reason: "Codex isn't installed", models: [], board_tools: false },
]
const reach = { url: 'http://ripped:9870/uncli', token: 'phone' }

describe('UncliCliList', () => {
  it('sets up each CLI that is not ready, then reads the CLIs again', async () => {
    const onchanged = vi.fn()
    render(UncliCliList, { providers, error: '', computer: 'RIPPED', reach, onchanged })
    expect(screen.getByRole('list', { name: 'CLIs on RIPPED' })).toBeInTheDocument()
    const buttons = screen.getAllByRole('button', { name: 'Set up' })
    expect(buttons).toHaveLength(2)
    await userEvent.click(buttons[1]!)
    expect(screen.getByRole('dialog', { name: 'Set up Codex on RIPPED' })).toBeInTheDocument()
    await userEvent.keyboard('{Escape}')
    expect(onchanged).toHaveBeenCalledOnce()
  })

  it("keeps Set up in sight, off, where UNCLI can't be reached", () => {
    render(UncliCliList, { providers, error: '', computer: 'RIPPED', reach: null, unavailable: 'Save first.', onchanged: vi.fn() })
    for (const b of screen.getAllByRole('button', { name: 'Set up' })) expect(b).toBeDisabled()
    expect(screen.getByText('Save first.')).toBeInTheDocument()
  })

  it("says which CLIs' chats can't use the board tools", () => {
    render(UncliCliList, { providers, error: '', computer: 'RIPPED', reach, onchanged: vi.fn() })
    expect(screen.getAllByText(/can't use BRUV's board tools/)).toHaveLength(1)
  })

  it('says while it reads, and when there are none', () => {
    const { unmount } = render(UncliCliList, { providers: null, error: '', computer: 'RIPPED', reach, onchanged: vi.fn() })
    expect(screen.getByText(/Checking the CLIs/)).toBeInTheDocument()
    unmount()
    render(UncliCliList, { providers: [], error: '', computer: 'RIPPED', reach, onchanged: vi.fn() })
    expect(screen.getByText(/no CLIs to choose from/)).toBeInTheDocument()
  })
})
