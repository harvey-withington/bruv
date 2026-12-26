import type { UncliChat } from '@goodegg/uncli-chat/element'

// Which of UNCLI's CLIs take the MCP servers BRUV gives each session: its
// board tools, to read and change cards (decision 0011). UNCLI passes
// them only to the CLIs it knows how to; a chat on another can talk but
// not touch the board, and says so. UNCLI says which (its adapters'
// HostTools, since 0.25) but not yet through the host's provider list, so
// the list is BRUV's own, by UNCLI provider id, until it does.
const BOARD_TOOL_CLIS: ReadonlySet<string> = new Set(['antigravity', 'claude'])

// What those CLIs are called, for a chat's bar: UNCLI's element gives the
// id alone, and listing its CLIs for their names takes seconds.
const CLI_NAMES: Readonly<Record<string, string>> = { antigravity: 'Antigravity CLI', claude: 'Claude Code' }

/** A CLI's name by its UNCLI provider id; '' for one BRUV doesn't know. */
export function cliName(provider: string | null): string {
  return (provider && CLI_NAMES[provider]) || ''
}

/** Whether chats on this CLI (a UNCLI provider id) get BRUV's board tools. */
export function cliHasBoardTools(provider: string): boolean {
  return BOARD_TOOL_CLIS.has(provider)
}

/** Calls onChange with the CLI the element's shown session runs on, now
 *  and as it changes (null until it's known); returns the unsubscribe. */
export function followRunsOn(el: Pick<UncliChat, 'runsOn' | 'addEventListener' | 'removeEventListener'>, onChange: (provider: string | null) => void): () => void {
  onChange(el.runsOn?.provider || null)
  const changed = (e: CustomEvent<{ provider: string }>) => onChange(e.detail.provider || null)
  el.addEventListener('uncli-runs-on', changed)
  return () => el.removeEventListener('uncli-runs-on', changed)
}
