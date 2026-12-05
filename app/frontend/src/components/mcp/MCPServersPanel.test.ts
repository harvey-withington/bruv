import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { MCPServerView, MCPServers, RepoApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { mcpVault, server, spec } from '../../lib/mcp/fixtures'
import { session } from '../../lib/session.svelte'
import { toasts } from '../../lib/toast.svelte'
import MCPServersPanel from './MCPServersPanel.svelte'

function setup(held: MCPServerView[] = [], repo: Partial<RepoApi> = {}, patch: Partial<MCPServers> = {}) {
  const made = mcpVault(held, repo, patch)
  session.vault = made.vault
  render(MCPServersPanel)
  return made
}

beforeEach(() => {
  toasts.items = []
})
afterEach(() => {
  confirmState.answer(false)
  session.vault = null
})

describe('MCPServersPanel', () => {
  it('says a vault must be open', () => {
    render(MCPServersPanel)
    expect(screen.getByText('Open a vault to set up its MCP servers.')).toBeInTheDocument()
  })

  it('lists the vault’s servers', async () => {
    setup([server('files'), server('search', 'disabled')])
    expect(await screen.findByText('files')).toBeInTheDocument()
    expect(screen.getByText('search')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Restart all' })).toBeEnabled()
  })

  it('says there are none yet, with nothing to restart', async () => {
    setup()
    expect(await screen.findByText(/No MCP servers yet/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Restart all' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Restart all' })).toHaveAttribute('title', 'There are no servers to restart')
  })

  it('says why the servers could not be read, and tries again', async () => {
    let fail = true
    setup([server('files')], { listMCPServers: async () => (fail ? Promise.reject(new Error('offline')) : { servers: [server('files')], starting: false, secrets_available: true }) })
    expect(await screen.findByText('Couldn\'t load the MCP servers: offline')).toBeInTheDocument()
    fail = false
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('files')).toBeInTheDocument()
  })

  it('says servers are starting, and that values cannot be kept', async () => {
    setup([server('files', 'starting')], {}, { starting: true, secrets_available: false })
    expect(await screen.findByText('Starting servers…')).toBeInTheDocument()
    expect(screen.getByRole('note')).toHaveTextContent(/has no keychain BRUV can use/)
    expect(screen.getByRole('button', { name: 'Restart all' })).toBeDisabled()
  })

  it('adds a server in the editor', async () => {
    const { createMCPServer } = setup()
    await userEvent.click(await screen.findByRole('button', { name: 'Add server' }))
    await userEvent.type(screen.getByRole('textbox', { name: 'Name' }), 'files')
    await userEvent.type(screen.getByRole('textbox', { name: 'Command' }), 'npx')
    await userEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Add server' }))
    await waitFor(() => expect(createMCPServer).toHaveBeenCalledOnce())
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(screen.getByLabelText('Command')).toHaveTextContent('npx')
  })

  it('opens a server in the editor', async () => {
    setup([server('files')])
    await userEvent.click(await screen.findByRole('button', { name: 'Edit files' }))
    expect(screen.getByRole('dialog', { name: 'Edit MCP server' })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Name' })).toHaveValue('files')
  })

  it('switches a server off at once, and on only once its command was shown', async () => {
    const { updateMCPServer } = setup([server('files')])
    await userEvent.click(await screen.findByRole('switch', { name: 'files switched on' }))
    await waitFor(() => expect(updateMCPServer).toHaveBeenCalledExactlyOnceWith(spec('files', { enabled: false })))
    await waitFor(() => expect(screen.getByRole('switch', { name: 'files switched on' })).toBeEnabled())
    await userEvent.click(screen.getByRole('switch', { name: 'files switched on' }))
    expect(confirmState.pending?.message).toBe('This approves the command to run on the computer BRUV runs on: npx -y server-files')
    expect(updateMCPServer).toHaveBeenCalledOnce()
    confirmState.answer(true)
    await waitFor(() => expect(updateMCPServer).toHaveBeenLastCalledWith(spec('files', { enabled: true })))
  })

  it('approves a server only once its command and what it is given were shown', async () => {
    const { applyMCPServerApproval } = setup([server('files', 'unapproved', { spec: spec('files', { env_names: ['TOKEN'] }) })])
    await userEvent.click(await screen.findByRole('button', { name: 'Approve files' }))
    expect(confirmState.pending?.message).toBe('It runs this command on the computer BRUV runs on: npx -y server-files and is given the values kept there for: TOKEN')
    confirmState.answer(false)
    expect(applyMCPServerApproval).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Approve files' }))
    confirmState.answer(true)
    await waitFor(() => expect(applyMCPServerApproval).toHaveBeenCalledExactlyOnceWith('files', 'fp-files'))
  })

  it('deletes a server once asked', async () => {
    const { deleteMCPServer } = setup([server('files')])
    await userEvent.click(await screen.findByRole('button', { name: 'Delete files' }))
    expect(confirmState.pending?.title).toBe('Delete files?')
    confirmState.answer(true)
    await waitFor(() => expect(screen.queryByText('files')).not.toBeInTheDocument())
    expect(deleteMCPServer).toHaveBeenCalledExactlyOnceWith('files')
  })

  it('restarts the servers, and says so when a change could not be made', async () => {
    const { applyMCPServerRestart } = setup([server('files')], { deleteMCPServer: async () => Promise.reject(new Error('busy')) })
    await userEvent.click(await screen.findByRole('button', { name: 'Restart all' }))
    await waitFor(() => expect(applyMCPServerRestart).toHaveBeenCalledOnce())
    await userEvent.click(screen.getByRole('button', { name: 'Delete files' }))
    confirmState.answer(true)
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(['Couldn\'t delete the server: busy']))
  })
})
