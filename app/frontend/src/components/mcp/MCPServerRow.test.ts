import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { MCPServerView } from '../../lib/api/contract.gen'
import { server, spec } from '../../lib/mcp/fixtures'
import MCPServerRow from './MCPServerRow.svelte'

function setup(view: MCPServerView, busy = false) {
  const handlers = { onedit: vi.fn(), ontoggle: vi.fn<(enabled: boolean) => void>(), onapprove: vi.fn(), ondelete: vi.fn() }
  render(MCPServerRow, { server: view, busy, ...handlers })
  return handlers
}

describe('MCPServerRow', () => {
  it('shows how the server is doing, its tool count and the tools it offers', () => {
    setup(server('files', 'ready', { spec: spec('files', { description: 'Reads my notes' }) }))
    expect(screen.getByText('files')).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('ready')
    expect(screen.getByText('1 tools')).toBeInTheDocument()
    expect(screen.getByText('Reads my notes')).toBeInTheDocument()
    expect(screen.getByText('Show tools')).toBeInTheDocument()
    expect(screen.getByText('— Read a file.')).toBeInTheDocument()
  })

  it('edits, disables and deletes', async () => {
    const { onedit, ontoggle, ondelete } = setup(server('files'))
    await userEvent.click(screen.getByRole('button', { name: 'Edit files' }))
    await userEvent.click(screen.getByRole('button', { name: 'Disable files' }))
    await userEvent.click(screen.getByRole('button', { name: 'Delete files' }))
    expect(onedit).toHaveBeenCalledOnce()
    expect(ontoggle).toHaveBeenCalledExactlyOnceWith(false)
    expect(ondelete).toHaveBeenCalledOnce()
  })

  it('enables a server that is off', async () => {
    const { ontoggle } = setup(server('files', 'disabled'))
    expect(screen.getByRole('status')).toHaveTextContent('disabled')
    await userEvent.click(screen.getByRole('button', { name: 'Enable files' }))
    expect(ontoggle).toHaveBeenCalledExactlyOnceWith(true)
  })

  it('says a server that was not approved won’t run, and approves it', async () => {
    const { onapprove } = setup(server('files', 'unapproved'))
    expect(screen.getByRole('status')).toHaveTextContent('not approved')
    expect(screen.getByRole('note')).toHaveTextContent(/Not approved on this device/)
    await userEvent.click(screen.getByRole('button', { name: 'Approve files' }))
    expect(onapprove).toHaveBeenCalledOnce()
  })

  it('shows why a server failed', () => {
    setup(server('files', 'failed', { health: { name: 'files', status: 'failed', tool_count: 0, last_error: 'exit status 1' } }))
    expect(screen.getByText('exit status 1')).toBeInTheDocument()
  })

  it('says which environment variables have no value kept', () => {
    setup(server('files', 'ready', { spec: spec('files', { env_names: ['TOKEN', 'OTHER'] }), secrets: { TOKEN: true } }))
    expect(screen.getByText('No value is kept for: OTHER')).toBeInTheDocument()
  })

  it('holds its buttons while a change is made', () => {
    setup(server('files'), true)
    expect(screen.getByRole('button', { name: 'Edit files' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Disable files' })).toBeDisabled()
  })
})
