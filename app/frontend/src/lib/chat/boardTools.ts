import type { UncliChat } from '@goodegg/uncli-chat/element'
import type { UncliProvider } from '../api/contract.gen'

/** What a chat says of the CLI it runs on. */
export type CliFacts = Pick<UncliProvider, 'name' | 'board_tools'>

// UNCLI's element gives the CLI's id alone, and listing UNCLI's CLIs takes
// seconds, since it checks each one's sign-in. So the two most chats run on
// are known here, and the list is read only for another.
const KNOWN: Readonly<Record<string, CliFacts>> = {
  antigravity: { name: 'Antigravity CLI', board_tools: true },
  claude: { name: 'Claude Code', board_tools: true },
}

/** A CLI by its UNCLI provider id, if it is one BRUV knows without asking. */
export function knownCli(provider: string | null): CliFacts | null {
  return (provider && KNOWN[provider]) || null
}

/** A CLI by its UNCLI provider id: its name, and whether its chats get
 *  BRUV's board tools, to read and change cards (decision 0011). Null when
 *  the list can't be had or doesn't have it. */
export async function findCli(provider: string, list: () => Promise<UncliProvider[]>): Promise<CliFacts | null> {
  const known = knownCli(provider)
  if (known) return known
  try {
    return (await list()).find((p) => p.id === provider) ?? null
  } catch {
    return null // the chat goes on without its CLI's name
  }
}

/** Calls onChange with the CLI the element's shown session runs on, now
 *  and as it changes (null until it's known); returns the unsubscribe. */
export function followRunsOn(el: Pick<UncliChat, 'runsOn' | 'addEventListener' | 'removeEventListener'>, onChange: (provider: string | null) => void): () => void {
  onChange(el.runsOn?.provider || null)
  const changed = (e: CustomEvent<{ provider: string }>) => onChange(e.detail.provider || null)
  el.addEventListener('uncli-runs-on', changed)
  return () => el.removeEventListener('uncli-runs-on', changed)
}
