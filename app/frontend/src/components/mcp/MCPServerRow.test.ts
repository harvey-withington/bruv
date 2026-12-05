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
  it('shows the exact command, how the server is doing and the tools it offers', () => {
    setup(server('files', 'ready', { spec: spec('files', { description: 'Reads my notes' }) }))
    expect(screen.getByText('files')).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Running')
    expect(screen.getByLabelText('Command')).toHaveTextContent('npx -y server-files')
    expect(screen.getByText('Reads my notes')).toBeInTheDocument()
    expect(screen.getByText('Tools (1)')).toBeInTheDocument()
    expect(screen.getByText('Read a file.')).toBeInTheDocument()
  })

  it('edits, switches off and deletes', async () => {
    const { onedit, ontoggle, ondelete } = setup(server('files'))
    await userEvent.click(screen.getByRole('button', { name: 'Edit files' }))
    await userEvent.click(screen.getByRole('switch', { name: 'files switched on' }))
    await userEvent.click(screen.getByRole('button', { name: 'Delete files' }))
    expect(onedit).toHaveBeenCalledOnce()
    expect(ontoggle).toHaveBeenCalledExactlyOnceWith(false)
    expect(ondelete).toHaveBeenCalledOnce()
  })

  it('says a server that was not approved is not running, with what it would be given, and approves it', async () => {
    const { onapprove } = setup(server('files', 'unapproved', { spec: spec('files', { env_names: ['TOKEN'] }) }))
    expect(screen.getByRole('status')).toHaveTextContent('Not approved')
    expect(screen.getByText(/hasn't been approved/)).toBeInTheDocument()
    expect(screen.getByText('It would be given the values kept there for: TOKEN')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Approve files' }))
    expect(onapprove).toHaveBeenCalledOnce()
  })

  it('says why a server failed', () => {
    setup(server('files', 'failed', { health: { name: 'files', status: 'failed', tool_count: 0, last_error: 'exit status 1' } }))
    expect(screen.getByRole('alert')).toHaveTextContent('The server isn\'t running: exit status 1')
  })

  it('says which environment variables have no value kept', () => {
    setup(server('files', 'ready', { spec: spec('files', { env_names: ['TOKEN', 'OTHER'] }), secrets: { TOKEN: true } }))
    expect(screen.getByText('No value is kept for: OTHER')).toBeInTheDocument()
  })

  it('says a running server with no tools offers none, and holds its buttons while a change is made', () => {
    setup(server('files', 'ready', { tools: [] }), true)
    expect(screen.getByText('The server is running but offers no tools.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Edit files' })).toBeDisabled()
    expect(screen.getByRole('switch', { name: 'files switched on' })).toBeDisabled()
  })
})
