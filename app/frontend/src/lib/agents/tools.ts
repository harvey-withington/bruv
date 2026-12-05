// The tools an agent may be given, grouped for the permission list. The
// rows come from the server's own list, and every tool the agent holds
// shows ticked, whatever is stored: one the server no longer offers still
// appears, in a group of its own, so it can be seen and taken away. Each
// MCP server's tools are a group of their own, after BRUV's.
import type { AgentTool } from '../api/contract.gen'
import { toolName } from '../chat/labels'
import { TOOL_SEPARATOR } from '../mcp/spec'

type OwnGroupId = 'web' | 'self' | 'read' | 'write'
/** One of BRUV's own groups, an MCP server's (`mcp:<server>`), or the tools no longer on offer. */
export type ToolGroupId = OwnGroupId | `${typeof SERVER_GROUP}${string}` | 'unavailable'

/** What the group of an MCP server's tools starts with; the server's name follows. */
const SERVER_GROUP = 'mcp:'

export interface ToolRow {
  id: string
  name: string
  /** What the tool does, in a sentence; empty for one the server doesn't offer. */
  hint: string
  granted: boolean
}

export interface ToolGroup {
  id: ToolGroupId
  /** The MCP server whose tools these are; '' for a group of BRUV's own. */
  server: string
  rows: ToolRow[]
  granted: number
}

const OWN: readonly ToolGroupId[] = ['web', 'self', 'read', 'write']

const serverOf = (group: string): string => (group.startsWith(SERVER_GROUP) ? group.slice(SERVER_GROUP.length) : '')

function groupOf(tool: AgentTool): ToolGroupId {
  if (serverOf(tool.group)) return `${SERVER_GROUP}${serverOf(tool.group)}`
  if (tool.group === 'web') return 'web'
  if (tool.group === 'agent') return 'self'
  return tool.writes ? 'write' : 'read'
}

/** The first sentence of a tool's description: the rest is for the model. */
export function firstSentence(text: string): string {
  const line = (text.split('\n')[0] ?? '').trim()
  const end = line.search(/\.\s+[A-Z]/)
  return end < 0 ? line : line.slice(0, end + 1)
}

export function toolGroups(options: readonly AgentTool[], allowed: readonly string[]): ToolGroup[] {
  const granted = new Set(allowed)
  const rows = new Map<ToolGroupId, ToolRow[]>()
  const add = (group: ToolGroupId, row: ToolRow) => rows.set(group, [...(rows.get(group) ?? []), row])
  const offered = new Set<string>()
  for (const tool of options) {
    offered.add(tool.id)
    const server = serverOf(tool.group)
    // A server's tool goes by its own name: the group already says whose it is.
    const own = server && tool.id.startsWith(server + TOOL_SEPARATOR) ? tool.id.slice(server.length + TOOL_SEPARATOR.length) : tool.id
    add(groupOf(tool), { id: tool.id, name: toolName(own), hint: firstSentence(tool.description), granted: granted.has(tool.id) })
  }
  for (const id of allowed) {
    if (!offered.has(id)) add('unavailable', { id, name: toolName(id), hint: '', granted: true })
  }
  const servers = [...rows.keys()].filter((id) => serverOf(id) !== '').sort((a, b) => a.localeCompare(b))
  const order: ToolGroupId[] = [...OWN, ...servers, 'unavailable']
  return order.filter((id) => rows.has(id)).map((id) => {
    const list = rows.get(id) ?? []
    return { id, server: serverOf(id), rows: list, granted: list.filter((row) => row.granted).length }
  })
}

/** The allowed tools with a whole group in or out. */
export function withGroup(allowed: readonly string[], group: ToolGroup, on: boolean): string[] {
  const ids = new Set(group.rows.map((row) => row.id))
  const rest = allowed.filter((id) => !ids.has(id))
  return on ? [...rest, ...ids] : rest
}
