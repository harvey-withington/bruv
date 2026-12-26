// How the computer in front of the user reaches a workspace's files. In
// the desktop app using its own server they are in the workspace's
// folder. Using another server they are on that server's computer, and
// what this one has is its own copy of the workspace, once it has cloned
// one. Anywhere else there is nothing here to open: the buttons stay,
// disabled, and `why` says what is missing.
import { t } from '../i18n'
import { session } from '../session.svelte'
import { thisComputer } from '../thisComputer.svelte'
import { localCopyOf, type LocalCopy } from './localCopy.svelte'

export class DeviceFiles {
  readonly #repoId: string
  readonly #projectId: string
  /** This computer's copy, where the files are on another server. */
  readonly #copy: LocalCopy | null

  /** `workspaceId` is null when the project's workspace isn't known here: then only the app's own server reaches its files. */
  constructor(repoId: string, projectId: string, workspaceId: string | null) {
    this.#repoId = repoId
    this.#projectId = projectId
    const shell = thisComputer.local ? null : session.shell
    this.#copy = shell && workspaceId ? localCopyOf(shell, repoId, workspaceId, session.serverLabel) : null
    if (this.#copy && !this.#copy.info) void this.#copy.refresh()
  }

  /** True when the files can be opened on this computer. */
  get reachable(): boolean {
    if (thisComputer.local) return true
    return this.#copy?.info?.has_copy === true && !this.#copy.cloning
  }

  /** Why they can't be, in a line; '' when they can. */
  get why(): string {
    if (this.reachable) return ''
    return thisComputer.available ? t('workspace.device.needs_copy', { server: session.serverLabel }) : t('workspace.device.needs_desktop')
  }

  /** Opens a file or folder in the program this computer uses for it; '' is the workspace's own folder. */
  async open(path = ''): Promise<void> {
    if (thisComputer.local) await thisComputer.open({ repoId: this.#repoId, projectId: this.#projectId, path })
    else await this.#copy?.open(path)
  }

  /** Shows a file in this computer's file manager. */
  async reveal(path: string): Promise<void> {
    if (thisComputer.local) await thisComputer.reveal({ repoId: this.#repoId, projectId: this.#projectId, path })
    else await this.#copy?.reveal(path)
  }
}
