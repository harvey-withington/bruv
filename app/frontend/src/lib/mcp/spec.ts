// An MCP server's settings as the editor holds them: the command line
// they amount to, a blank one to start from, and what is wrong with one
// before it is sent.
import type { MCPServerSpec } from '../api/contract.gen'

/** What sits between a server's name and a tool's in the name an agent is given the tool by. */
export const TOOL_SEPARATOR = '__'

export const blankSpec = (): MCPServerSpec => ({ name: '', description: '', command: '', args: [], env_names: [], enabled: true })

/** The exact command a server runs, as it is shown before it is approved. */
export function commandLine(spec: Pick<MCPServerSpec, 'command' | 'args'>): string {
  return [spec.command, ...(spec.args ?? [])].join(' ').trim()
}

/** Arguments as the editor shows them: one a line. */
export const argsText = (args: readonly string[] | undefined): string => (args ?? []).join('\n')

/** The arguments typed, one a line; empty lines are not arguments. */
export function argsOf(text: string): string[] {
  return text
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line !== '')
}

/** The settings as they are sent: trimmed, with nothing empty in their lists. */
export function cleaned(spec: MCPServerSpec): MCPServerSpec {
  const names = (spec.env_names ?? []).map((name) => name.trim()).filter((name) => name !== '')
  return {
    name: spec.name.trim(),
    description: spec.description?.trim() || undefined,
    command: spec.command.trim(),
    args: (spec.args ?? []).filter((arg) => arg !== ''),
    env_names: [...new Set(names)],
    enabled: spec.enabled,
  }
}

/** The key of what is wrong with the settings, or '' when they can be saved. `taken` is the names other servers have. */
export function specProblem(spec: MCPServerSpec, taken: readonly string[]): string {
  const name = spec.name.trim()
  if (!name) return 'mcp.problem.name'
  if (name.includes(TOOL_SEPARATOR)) return 'mcp.problem.name_separator'
  if (taken.some((other) => other.toLowerCase() === name.toLowerCase())) return 'mcp.problem.name_taken'
  if (!spec.command.trim()) return 'mcp.problem.command'
  return ''
}
