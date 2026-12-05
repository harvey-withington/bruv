// What the agent screens' tests share: an editor already read.
import { vi } from 'vitest'
import type { CardAgent, RepoApi } from '../../lib/api/contract.gen'
import { agentVault } from '../../lib/agents/fixtures'

/** A vault with the agent of card c1 open in its editor and read. */
export async function openEditor(agent?: CardAgent, repo: Partial<RepoApi> = {}) {
  const made = agentVault(repo, { agent })
  const editor = made.vault.agents.edit('c1')
  await vi.waitFor(() => {
    if (editor.state !== 'ready' || !made.vault.agents.options) throw new Error('not read yet')
  })
  return { ...made, editor }
}
