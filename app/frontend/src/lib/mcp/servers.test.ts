import { describe, expect, it, vi } from 'vitest'
import { mcpVault, server, spec } from './fixtures'

describe('MCPServerList', () => {
  it('reads the servers once somebody asks, and again when the feed says they changed', async () => {
    const { vault, backend, held, listMCPServers } = mcpVault([server('files')])
    backend.feed.emit('mcpservers.changed', {})
    expect(listMCPServers).not.toHaveBeenCalled()
    await vault.mcp.load()
    expect(vault.mcp.servers.map((each) => each.spec.name)).toEqual(['files'])
    expect(vault.mcp.secretsAvailable).toBe(true)
    held.servers = [server('files', 'failed')]
    backend.feed.emit('mcpservers.changed', {})
    await vi.waitFor(() => expect(vault.mcp.servers[0]?.health.status).toBe('failed'))
  })

  it('says why the servers could not be read', async () => {
    const { vault } = mcpVault([], { listMCPServers: async () => Promise.reject(new Error('offline')) })
    await vault.mcp.load()
    expect(vault.mcp.state).toBe('error')
    expect(vault.mcp.error).toBe('offline')
  })

  it('says servers are starting, and that secrets cannot be kept, when the server says so', async () => {
    const { vault } = mcpVault([server('files', 'starting')], {}, { starting: true, secrets_available: false })
    await vault.mcp.load()
    expect(vault.mcp.starting).toBe(true)
    expect(vault.mcp.secretsAvailable).toBe(false)
  })

  it('adds a server, or replaces one, and shows what the vault then holds', async () => {
    const { vault, createMCPServer, updateMCPServer } = mcpVault()
    await vault.mcp.save(spec('files'), true)
    expect(createMCPServer).toHaveBeenCalledExactlyOnceWith(spec('files'))
    expect(vault.mcp.servers).toHaveLength(1)
    await vault.mcp.save(spec('files', { enabled: false }), false)
    expect(updateMCPServer).toHaveBeenCalledExactlyOnceWith(spec('files', { enabled: false }))
    expect(vault.mcp.servers[0]?.health.status).toBe('disabled')
  })

  it('keeps only the secrets that were typed, then starts the servers again', async () => {
    const { vault, updateMCPServerSecret, applyMCPServerRestart } = mcpVault([server('files', 'ready', { spec: spec('files', { env_names: ['TOKEN', 'OTHER'] }) })])
    await vault.mcp.saveSecrets('files', { TOKEN: 's3cret', OTHER: '' })
    expect(updateMCPServerSecret).toHaveBeenCalledExactlyOnceWith('files', 'TOKEN', 's3cret')
    expect(applyMCPServerRestart).toHaveBeenCalledOnce()
    expect(vault.mcp.servers[0]?.secrets).toEqual({ TOKEN: true })
    await vault.mcp.saveSecrets('files', { TOKEN: '' })
    expect(applyMCPServerRestart).toHaveBeenCalledOnce()
    await vault.mcp.clearSecret('files', 'TOKEN')
    expect(updateMCPServerSecret).toHaveBeenLastCalledWith('files', 'TOKEN', '')
    expect(vault.mcp.servers[0]?.secrets).toEqual({ TOKEN: false })
  })

  it('approves the command exactly as it was shown, restarts and deletes', async () => {
    const { vault, applyMCPServerApproval, applyMCPServerRestart, deleteMCPServer } = mcpVault([server('files', 'unapproved')])
    await vault.mcp.load()
    await vault.mcp.approve(vault.mcp.servers[0]!)
    expect(applyMCPServerApproval).toHaveBeenCalledExactlyOnceWith('files', 'fp-files')
    expect(vault.mcp.servers[0]?.health.status).toBe('ready')
    await vault.mcp.restart()
    expect(applyMCPServerRestart).toHaveBeenCalledOnce()
    await vault.mcp.remove('files')
    expect(deleteMCPServer).toHaveBeenCalledExactlyOnceWith('files')
    expect(vault.mcp.servers).toEqual([])
  })
})
