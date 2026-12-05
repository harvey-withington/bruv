// What the MCP server tests share: a server as the vault lists it, and a
// vault whose backend holds a few and answers as the server would.
import { vi } from 'vitest'
import type { HealthStatus, MCPServerSpec, MCPServerView, MCPServers, RepoApi } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { VaultStore } from '../vault.svelte'

export const spec = (name: string, patch: Partial<MCPServerSpec> = {}): MCPServerSpec => ({ name, command: 'npx', args: ['-y', `server-${name}`], env_names: [], enabled: true, ...patch })

export function server(name: string, status: HealthStatus = 'ready', patch: Partial<MCPServerView> = {}): MCPServerView {
  const tools = status === 'ready' ? [{ name: 'read', id: `${name}__read`, description: 'Read a file.' }] : []
  return { spec: spec(name, { enabled: status !== 'disabled' }), health: { name, status, tool_count: tools.length }, tools, fingerprint: `fp-${name}`, secrets: {}, ...patch }
}

/** A vault whose backend holds the servers given. Each change answers as the server would, and the list is read from what it then holds. */
export function mcpVault(start: MCPServerView[] = [], repo: Partial<RepoApi> = {}, patch: Partial<MCPServers> = {}) {
  const held = { servers: start }
  const listMCPServers = vi.fn<RepoApi['listMCPServers']>(async () => ({ servers: held.servers, starting: false, secrets_available: true, ...patch }))
  const createMCPServer = vi.fn<RepoApi['createMCPServer']>(async (next) => {
    held.servers = [...held.servers, server(next.name, next.enabled ? 'ready' : 'disabled', { spec: next })]
  })
  const updateMCPServer = vi.fn<RepoApi['updateMCPServer']>(async (next) => {
    held.servers = held.servers.map((each) => (each.spec.name === next.name ? server(next.name, next.enabled ? 'ready' : 'disabled', { spec: next, secrets: each.secrets }) : each))
  })
  const deleteMCPServer = vi.fn<RepoApi['deleteMCPServer']>(async (name) => {
    held.servers = held.servers.filter((each) => each.spec.name !== name)
  })
  const applyMCPServerApproval = vi.fn<RepoApi['applyMCPServerApproval']>(async (name) => {
    held.servers = held.servers.map((each) => (each.spec.name === name ? server(name, 'ready', { spec: each.spec }) : each))
  })
  const applyMCPServerRestart = vi.fn<RepoApi['applyMCPServerRestart']>(async () => undefined)
  const updateMCPServerSecret = vi.fn<RepoApi['updateMCPServerSecret']>(async (name, variable, value) => {
    held.servers = held.servers.map((each) => (each.spec.name === name ? { ...each, secrets: { ...each.secrets, [variable]: value !== '' } } : each))
  })
  const backend = mockBackend({ repo: { listMCPServers, createMCPServer, updateMCPServer, deleteMCPServer, applyMCPServerApproval, applyMCPServerRestart, updateMCPServerSecret, ...repo } })
  const vault = new VaultStore('r1', backend.repo('r1'))
  return { vault, backend, held, listMCPServers, createMCPServer, updateMCPServer, deleteMCPServer, applyMCPServerApproval, applyMCPServerRestart, updateMCPServerSecret }
}
