import { mockBackend } from '@goodegg/uncli-client/mock'
import type { CLIStatus } from '@goodegg/uncli-client'
import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import UncliSetupDialog from './UncliSetupDialog.svelte'

const backend = vi.hoisted(() => ({ current: null as unknown }))
vi.mock('../../lib/chat/uncliSetup.svelte', async (original) => ({
  ...(await original<typeof import('../../lib/chat/uncliSetup.svelte')>()),
  setupBackend: () => backend.current,
}))

const claude = { id: 'claude', name: 'Claude Code', ready: false, models: [] }

function open(cli: Partial<CLIStatus>) {
  backend.current = mockBackend({ cli })
  const onclose = vi.fn()
  render(UncliSetupDialog, { reach: { url: 'http://ripped:9870/uncli', token: 'phone' }, provider: claude, onclose })
  return onclose
}

describe('UncliSetupDialog', () => {
  it('installs the CLI, then signs it in with the code the page shows', async () => {
    open({ installed: false, loggedIn: false })
    expect(screen.getByRole('dialog', { name: 'Set up Claude Code' })).toBeInTheDocument()
    await userEvent.click(await screen.findByRole('button', { name: 'Install' }))
    expect(await screen.findByRole('progressbar')).toBeInTheDocument()
    expect(await screen.findByText(/Installed, version/, {}, { timeout: 5000 })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByRole('link', { name: 'Open the sign-in page' })).toHaveAttribute('target', '_blank')
    await userEvent.type(screen.getByLabelText('Sign-in code'), 'good-code')
    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByText('Signed in as you@example.com.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Done' })).toBeInTheDocument()
  }, 15_000)

  it('says when the code is wrong', async () => {
    open({ installed: true, loggedIn: false })
    await userEvent.click(await screen.findByRole('button', { name: 'Sign in' }))
    await userEvent.type(await screen.findByLabelText('Sign-in code'), 'nope')
    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Invalid code')
  })

  it('closes', async () => {
    const onclose = open({})
    await userEvent.click(await screen.findByRole('button', { name: 'Done' }))
    expect(onclose).toHaveBeenCalled()
  })
})
