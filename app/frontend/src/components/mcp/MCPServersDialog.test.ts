import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { MCPServerView, MCPServers, RepoApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { mcpVault, server, spec } from '../../lib/mcp/fixtures'
import { session } from '../../lib/session.svelte'
import { toasts } from '../../lib/toast.svelte'
import MCPServersDialog from './MCPServersDialog.svelte'

function setup(held: MCPServerView[] = [], repo: Partial<RepoApi> = {}, patch: Partial<MCPServers> = {}) {
  const made = mcpVault(held, repo, patch)
  session.vault = made.vault
  const onclose = vi.fn()
  render(MCPServersDialog, { onclose })
  return { ...made, onclose }
}

beforeEach(() => {
  toasts.items = []
})
afterEach(() => {
  confirmState.answer(false)
  session.vault = null
})

describe('MCPServersDialog', () => {
  it('says a vault must be open', () => {
    render(MCPServersDialog, { onclose: vi.fn() })
    expect(screen.getByRole('dialog', { name: 'MCP Servers' })).toHaveTextContent('Open a vault to set up its MCP servers.')
  })

  it('is 1.0’s dialog: its title, the add button and the X, which closes it', async () => {
    const { onclose } = setup([server('files')])
    const dialog = screen.getByRole('dialog', { name: 'MCP Servers' })
    expect(within(dialog).getByRole('heading', { name: 'MCP Servers' })).toBeInTheDocument()
    expect(await within(dialog).findByRole('button', { name: 'Add MCP server' })).toBeInTheDocument()
    expect(within(dialog).queryByRole('button', { name: 'Save' })).toBeNull()
    await userEvent.click(within(dialog).getByRole('button', { name: 'Close' }))
    expect(onclose).toHaveBeenCalledOnce()
  })

  it('lists the vault’s servers under 1.0’s intro', async () => {
    setup([server('files'), server('search', 'disabled')])
    expect(await screen.findByText('files')).toBeInTheDocument()
    expect(screen.getByText('search')).toBeInTheDocument()
    expect(screen.getByText(/MCP \(Model Context Protocol\) servers expose external tools to agents in this vault/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Restart all' })).toBeEnabled()
  })

  it('says there are none yet, with nothing to restart, and offers to add the first', async () => {
    setup()
    expect(await screen.findByText('No MCP servers configured')).toBeInTheDocument()
    expect(screen.getByText('Add an external server to give agents in this vault access to new tools.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Add your first server' })).toBeEnabled()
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
    expect(screen.getByText(/has no keychain BRUV can use/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Restart all' })).toBeDisabled()
  })

  it('adds a server in the editor', async () => {
    const { createMCPServer } = setup()
    await userEvent.click(await screen.findByRole('button', { name: 'Add MCP server' }))
    await userEvent.type(screen.getByRole('textbox', { name: 'Name' }), 'files')
    await userEvent.type(screen.getByRole('textbox', { name: 'Command' }), 'npx')
    await userEvent.click(within(screen.getByRole('dialog', { name: 'Add MCP server' })).getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(createMCPServer).toHaveBeenCalledOnce())
    await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Add MCP server' })).not.toBeInTheDocument())
    expect(screen.getByText('files')).toBeInTheDocument()
    expect(toasts.items.map((toast) => toast.message)).toEqual(['MCP server saved'])
  })

  it('opens a server in the editor', async () => {
    setup([server('files')])
    await userEvent.click(await screen.findByRole('button', { name: 'Edit files' }))
    expect(screen.getByRole('dialog', { name: 'Edit MCP server' })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Name' })).toHaveValue('files')
  })

  it('disables a server at once, and enables it only once its command was shown', async () => {
    const { updateMCPServer } = setup([server('files')])
    await userEvent.click(await screen.findByRole('button', { name: 'Disable files' }))
    await waitFor(() => expect(updateMCPServer).toHaveBeenCalledExactlyOnceWith(spec('files', { enabled: false })))
    await userEvent.click(await screen.findByRole('button', { name: 'Enable files' }))
    expect(confirmState.pending?.message).toBe('Enabling “files” runs this command on your machine: npx -y server-files — it runs as you, with access to your files and network. Only enable servers from a vault you trust.')
    expect(updateMCPServer).toHaveBeenCalledOnce()
    confirmState.answer(true)
    await waitFor(() => expect(updateMCPServer).toHaveBeenLastCalledWith(spec('files', { enabled: true })))
  })

  it('approves a server only once its command and what it is given were shown', async () => {
    const { applyMCPServerApproval } = setup([server('files', 'unapproved', { spec: spec('files', { env_names: ['TOKEN'] }) })])
    await userEvent.click(await screen.findByRole('button', { name: 'Approve files' }))
    expect(confirmState.pending?.message).toBe("Approve “files” on this device? It will run this command as you, with access to your files and network: npx -y server-files (environment variables: TOKEN) — only approve servers from a vault you trust. If the command changes later, you'll be asked again.")
    confirmState.answer(false)
    expect(applyMCPServerApproval).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Approve files' }))
    confirmState.answer(true)
    await waitFor(() => expect(applyMCPServerApproval).toHaveBeenCalledExactlyOnceWith('files', 'fp-files'))
  })

  it('deletes a server once asked', async () => {
    const { deleteMCPServer } = setup([server('files')])
    await userEvent.click(await screen.findByRole('button', { name: 'Delete files' }))
    expect(confirmState.pending?.message).toBe('Delete MCP server "files"? This will also remove any stored API keys for it.')
    confirmState.answer(true)
    await waitFor(() => expect(screen.queryByText('files')).not.toBeInTheDocument())
    expect(deleteMCPServer).toHaveBeenCalledExactlyOnceWith('files')
  })

  it('restarts the servers, and says so when a change could not be made', async () => {
    const { applyMCPServerRestart } = setup([server('files')], { deleteMCPServer: async () => Promise.reject(new Error('busy')) })
    await userEvent.click(await screen.findByRole('button', { name: 'Restart all' }))
    await waitFor(() => expect(applyMCPServerRestart).toHaveBeenCalledOnce())
    await waitFor(() => expect(screen.getByRole('button', { name: 'Delete files' })).toBeEnabled())
    await userEvent.click(screen.getByRole('button', { name: 'Delete files' }))
    confirmState.answer(true)
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(['MCP servers restarted', 'Couldn\'t delete the MCP server: busy']))
  })
})
