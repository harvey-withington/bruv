// The workspaces a card's Workspace Files block reaches. An entry names
// its workspace by id only; here each id is found (which project it
// belongs to), given a tree of its files, and asked whether each entry is
// still there. A workspace that is no longer connected is 'gone', which
// is not the same as not yet known.
import { parentPath } from './paths'
import type { FileEntry } from './entries'
import type { Presence, WorkspaceTree } from './tree.svelte'
import type { Workspaces } from './workspaces.svelte'

export type LinkedWorkspace =
  | { status: 'loading' }
  | { status: 'gone' }
  | {
      status: 'ready'
      workspaceId: string
      projectId: string
      tree: WorkspaceTree
    }

export type ReadyWorkspace = Extract<LinkedWorkspace, { status: 'ready' }>

export class LinkedWorkspaces {
  #found = $state<Record<string, LinkedWorkspace>>({})
  readonly #workspaces: Workspaces

  constructor(workspaces: Workspaces) {
    this.#workspaces = workspaces
  }

  ready(workspaceId: string): ReadyWorkspace | null {
    const found = this.#found[workspaceId]
    return found?.status === 'ready' ? found : null
  }

  /** The workspaces that are no longer connected, by id. */
  get gone(): string[] {
    return Object.keys(this.#found).filter((id) => this.#found[id]?.status === 'gone')
  }

  /** The projects whose workspaces are in use: what to watch for changes. */
  get projectIds(): string[] {
    return Object.values(this.#found).flatMap((found) => (found.status === 'ready' ? [found.projectId] : []))
  }

  /** Whether an entry is still in its workspace, as far as is known. Never 'missing' on a guess. */
  presence(entry: FileEntry): Presence {
    return this.ready(entry.workspace_id)?.tree.presence(entry.path) ?? 'unknown'
  }

  async #locate(workspaceId: string): Promise<void> {
    const location = await this.#workspaces.locate(workspaceId)
    const known = this.ready(workspaceId)
    if (!location) this.#found[workspaceId] = { status: 'gone' }
    else if (known?.projectId !== location.project_id)
      this.#found[workspaceId] = {
        status: 'ready',
        workspaceId,
        projectId: location.project_id,
        tree: this.#workspaces.treeFor(location.project_id),
      }
  }

  /** Finds the workspaces of these entries, and reads the folder each entry is in. */
  async ensure(entries: readonly FileEntry[]): Promise<void> {
    const ids = [...new Set(entries.map((entry) => entry.workspace_id))]
    await Promise.all(
      ids.map((id) => {
        if (this.#found[id]) return undefined
        this.#found[id] = { status: 'loading' }
        return this.#locate(id)
      }),
    )
    await Promise.all(entries.map((entry) => this.ready(entry.workspace_id)?.tree.ensure(parentPath(entry.path))))
  }

  /** Looks at everything again: a workspace changed. */
  async refresh(): Promise<void> {
    await Promise.all(Object.keys(this.#found).map((id) => this.#locate(id)))
    await Promise.all(Object.values(this.#found).map((found) => (found.status === 'ready' ? found.tree.refresh() : undefined)))
  }

  /**
   * The workspace to add files from: the one the entries already use, else
   * the first of the card's projects that has one. Null when none has. A
   * failure to ask is thrown.
   */
  async target(entries: readonly FileEntry[], projectIds: readonly string[]): Promise<ReadyWorkspace | null> {
    for (const entry of entries) {
      const known = this.ready(entry.workspace_id)
      if (known) return known
    }
    for (const projectId of new Set(projectIds)) {
      const state = await this.#workspaces.stateOf(projectId)
      if (!state.attached || !state.workspace) continue
      const workspaceId = state.workspace.id
      const found: ReadyWorkspace = this.ready(workspaceId) ?? {
        status: 'ready',
        workspaceId,
        projectId,
        tree: this.#workspaces.treeFor(projectId),
      }
      this.#found[workspaceId] = found
      return found
    }
    return null
  }
}
