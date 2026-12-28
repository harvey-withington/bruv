// The tools an agent may be given, grouped for the permission list as
// 1.0 grouped them. The rows come from the server's own list, and every
// tool the agent holds shows ticked, whatever is stored: one the server
// no longer offers still appears, in a group of its own, so it can be
// seen and taken away. Each MCP server's tools are a group of their own,
// after BRUV's.
import type { AgentTool } from '../api/contract.gen'
import { toolName } from '../chat/labels'
import { t } from '../i18n'
import { TOOL_SEPARATOR } from '../mcp/spec'

type OwnGroupId = 'web' | 'self' | 'read' | 'write' | 'filing' | 'board' | 'other'
/** One of BRUV's own groups, an MCP server's (`mcp:<server>`), or the tools no longer on offer. */
export type ToolGroupId = OwnGroupId | `${typeof SERVER_GROUP}${string}` | 'unavailable'

/** What the group of an MCP server's tools starts with; the server's name follows. */
const SERVER_GROUP = 'mcp:'

export interface ToolRow {
  id: string
  name: string
  /** What the tool does, for the tools 1.0 said it of; '' for the rest. */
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

// 1.0's groups, each tool in the order 1.0 listed it.
const KNOWN: Readonly<Record<Exclude<OwnGroupId, 'other'>, readonly string[]>> = {
  web: ['web_fetch', 'web_search', 'http_request'],
  self: ['update_self', 'notify'],
  read: ['get_card', 'search_cards', 'list_cards', 'recent_cards', 'list_categories', 'list_card_types', 'list_card_comments', 'get_card_attachment', 'get_card_agent'],
  write: ['create_card', 'update_card', 'set_card_title', 'set_card_description', 'set_card_type', 'set_card_due_date', 'set_card_fields', 'add_card_blocks', 'add_card_tags', 'remove_card_tags', 'create_card_type', 'add_card_comment', 'add_card_attachment'],
  filing: ['pin_card', 'unpin_card', 'create_category'],
  board: ['list_brands', 'list_streams', 'list_projects', 'create_brand', 'create_stream', 'create_project'],
}

/** Whether an agent's tools include a way to the web (the server's hasWeb). */
export const hasWebTool = (allowed: readonly string[]): boolean => allowed.some((id) => KNOWN.web.includes(id))

const OWN: readonly OwnGroupId[] = ['web', 'self', 'read', 'write', 'filing', 'board', 'other']
/** The built-in tools 1.0 described under their names. */
const DESCRIBED: readonly string[] = ['web_fetch', 'web_search', 'http_request', 'update_self', 'notify']

const serverOf = (group: string): string => (group.startsWith(SERVER_GROUP) ? group.slice(SERVER_GROUP.length) : '')

function groupOf(tool: AgentTool): ToolGroupId {
  const server = serverOf(tool.group)
  if (server) return `${SERVER_GROUP}${server}`
  for (const id of OWN) if (id !== 'other' && KNOWN[id].includes(tool.id)) return id
  return 'other'
}

/** A BRUV tool's name in 1.0's words; one 1.0 didn't name reads as its id. */
function ownName(id: string): string {
  const label = t(`agent.tool.${id}`)
  return label === `agent.tool.${id}` ? toolName(id) : label
}

const ownHint = (id: string): string => (DESCRIBED.includes(id) ? t(`agent.tool_desc.${id}`) : '')

const order = (group: ToolGroupId, id: string): number => {
  const known = group in KNOWN ? KNOWN[group as keyof typeof KNOWN].indexOf(id) : -1
  return known < 0 ? Number.MAX_SAFE_INTEGER : known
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
    if (server) {
      const own = tool.id.startsWith(server + TOOL_SEPARATOR) ? tool.id.slice(server.length + TOOL_SEPARATOR.length) : tool.id
      add(groupOf(tool), { id: tool.id, name: own, hint: '', granted: granted.has(tool.id) })
    } else {
      add(groupOf(tool), { id: tool.id, name: ownName(tool.id), hint: ownHint(tool.id), granted: granted.has(tool.id) })
    }
  }
  for (const id of allowed) {
    if (!offered.has(id)) add('unavailable', { id, name: id, hint: '', granted: true })
  }
  const servers = [...rows.keys()].filter((id) => serverOf(id) !== '').sort((a, b) => a.localeCompare(b))
  const groups: ToolGroupId[] = [...OWN, ...servers, 'unavailable']
  return groups
    .filter((id) => rows.has(id))
    .map((id) => {
      const list = [...(rows.get(id) ?? [])].sort((a, b) => order(id, a.id) - order(id, b.id))
      return { id, server: serverOf(id), rows: list, granted: list.filter((row) => row.granted).length }
    })
}

/** The allowed tools with a whole group in or out. */
export function withGroup(allowed: readonly string[], group: ToolGroup, on: boolean): string[] {
  const ids = new Set(group.rows.map((row) => row.id))
  const rest = allowed.filter((id) => !ids.has(id))
  return on ? [...rest, ...ids] : rest
}
