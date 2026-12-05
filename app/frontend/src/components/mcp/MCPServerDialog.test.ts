import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { MCPServerView, MCPServers, RepoApi } from '../../lib/api/contract.gen'
import { mcpVault, server, spec } from '../../lib/mcp/fixtures'
import { toasts } from '../../lib/toast.svelte'
import MCPServerDialog from './MCPServerDialog.svelte'

async function setup(held: MCPServerView[] = [], editing?: string, repo: Partial<RepoApi> = {}, patch: Partial<MCPServers> = {}) {
  const made = mcpVault(held, repo, patch)
  await made.vault.mcp.load()
  const onclose = vi.fn()
  render(MCPServerDialog, { list: made.vault.mcp, server: made.vault.mcp.servers.find((each) => each.spec.name === editing), onclose })
  return { ...made, onclose }
}

const field = (name: string) => screen.getByRole('textbox', { name })
const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
})

describe('MCPServerDialog', () => {
  it('adds a server from what was typed, one argument a field, and says the command is approved', async () => {
    const { createMCPServer, onclose } = await setup()
    expect(screen.getByRole('dialog', { name: 'Add MCP server' })).toBeInTheDocument()
    await userEvent.type(field('Name'), 'files')
    await userEvent.type(field('Command'), 'npx')
    await userEvent.click(screen.getByRole('button', { name: 'Add argument' }))
    await userEvent.type(screen.getAllByRole('textbox', { name: 'Arguments' })[0]!, '-y')
    await userEvent.click(screen.getByRole('button', { name: 'Add argument' }))
    await userEvent.type(screen.getAllByRole('textbox', { name: 'Arguments' })[1]!, 'server-files')
    expect(screen.getByRole('note')).toHaveTextContent('Saving approves this command to run on the computer BRUV runs on: npx -y server-files')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(onclose).toHaveBeenCalledOnce())
    expect(createMCPServer).toHaveBeenCalledExactlyOnceWith({ name: 'files', description: undefined, command: 'npx', args: ['-y', 'server-files'], env_names: [], enabled: true })
  })

  it('says what is missing on Save, as 1.0 did, and saves nothing', async () => {
    const { createMCPServer } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(messages()).toEqual(['Server name is required'])
    await userEvent.type(field('Name'), 'files')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(messages()).toEqual(['Server name is required', 'Command is required'])
    expect(createMCPServer).not.toHaveBeenCalled()
  })

  it('will not add a server under a name another has', async () => {
    await setup([server('files')])
    await userEvent.type(field('Name'), 'Files')
    await userEvent.type(field('Command'), 'npx')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(messages()).toEqual(['Another server in this vault has that name.'])
  })

  it('changes a server, whose name stays as it is', async () => {
    const { updateMCPServer, onclose } = await setup([server('files')], 'files')
    expect(field('Name')).toBeDisabled()
    expect(screen.getByText('Name cannot be changed after creation — delete and re-add to rename.')).toBeInTheDocument()
    await userEvent.type(field('Description'), 'My notes')
    await userEvent.click(screen.getByRole('checkbox', { name: 'Enabled (spawn this server at vault open)' }))
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(onclose).toHaveBeenCalledOnce())
    expect(updateMCPServer).toHaveBeenCalledExactlyOnceWith({ name: 'files', description: 'My notes', command: 'npx', args: ['-y', 'server-files'], env_names: [], enabled: false })
  })

  it('keeps the value typed for an environment variable, and never one that was not typed', async () => {
    const { updateMCPServer, updateMCPServerSecret, applyMCPServerRestart } = await setup([server('files', 'ready', { spec: spec('files', { env_names: ['TOKEN'] }), secrets: { TOKEN: true } })], 'files')
    expect(screen.getByText('set')).toBeInTheDocument()
    await userEvent.type(field('Environment variables'), 'OTHER{Enter}')
    expect(screen.getByText('not set')).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Value of OTHER'), 's3cret')
    expect(screen.getByText('will update on save')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(applyMCPServerRestart).toHaveBeenCalledOnce())
    expect(updateMCPServer.mock.calls[0]?.[0].env_names).toEqual(['TOKEN', 'OTHER'])
    expect(updateMCPServerSecret).toHaveBeenCalledExactlyOnceWith('files', 'OTHER', 's3cret')
  })

  it('forgets a value that is kept', async () => {
    const { updateMCPServerSecret } = await setup([server('files', 'ready', { spec: spec('files', { env_names: ['TOKEN'] }), secrets: { TOKEN: true } })], 'files')
    await userEvent.click(screen.getByRole('button', { name: 'Forget the value of TOKEN' }))
    await waitFor(() => expect(updateMCPServerSecret).toHaveBeenCalledExactlyOnceWith('files', 'TOKEN', ''))
  })

  it('says values cannot be kept where there is no keychain', async () => {
    await setup([server('files', 'ready', { spec: spec('files', { env_names: ['TOKEN'] }) })], 'files', {}, { secrets_available: false })
    expect(screen.getByText(/has no keychain BRUV can use/)).toBeInTheDocument()
  })

  it('says why a server could not be saved, and stays open', async () => {
    const { onclose } = await setup([server('files')], 'files', { updateMCPServer: async () => Promise.reject(new Error('read-only vault')) })
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(messages()).toEqual(["Couldn't save the MCP server: read-only vault"]))
    expect(onclose).not.toHaveBeenCalled()
  })
})
