// This computer's own copy of a workspace whose files are on another
// server: cloned from the server that publishes it, then kept in step
// with it. All of it runs in the desktop shell, on this computer; the
// server only speaks git. How a get, a send or a merge ended is said in
// the user's words, with the server's name, never in git's.
import type { ShellApi, WorkspaceCheckout, WorkspaceSync } from '../api/contract.gen'
import { t } from '../i18n'
import { errorMessage, showToast } from '../toast.svelte'

/** How often a clone under way is asked how far it is. */
export const FOLLOW_MS = 700

type CopyShell = Pick<
  ShellApi,
  | 'getWorkspaceCheckout'
  | 'createWorkspaceCheckout'
  | 'applyWorkspaceCheckoutPull'
  | 'applyWorkspaceCheckoutPush'
  | 'applyWorkspaceCheckoutMerge'
  | 'applyWorkspaceCheckoutOpen'
  | 'applyWorkspaceCheckoutReveal'
  | 'deleteWorkspaceCheckout'
>

/** What is said when work moved; every other ending has one line of its own. */
const MOVED = {
  pull: 'workspace.copy.result.pull_ok',
  push: 'workspace.copy.result.push_ok',
  merge: 'workspace.copy.result.merge_ok',
} as const

const FAILED = {
  pull: 'workspace.copy.error.pull',
  push: 'workspace.copy.error.push',
  merge: 'workspace.copy.error.merge',
} as const

type SyncKind = keyof typeof MOVED

export class LocalCopy {
  /** How the copy stands; null until it has been asked. */
  info = $state.raw<WorkspaceCheckout | null>(null)
  /** Something that changes the copy is under way. */
  busy = $state(false)

  readonly #shell: CopyShell
  readonly #repoId: string
  readonly #workspaceId: string
  /** What the server is called, for what is said about it. */
  readonly server: string

  constructor(shell: CopyShell, repoId: string, workspaceId: string, server: string) {
    this.#shell = shell
    this.#repoId = repoId
    this.#workspaceId = workspaceId
    this.server = server
  }

  get cloning(): boolean {
    return this.info?.status === 'cloning'
  }

  /** Asks how the copy stands. It asks nothing of the server. */
  async refresh(): Promise<void> {
    try {
      this.info = await this.#shell.getWorkspaceCheckout(this.#repoId, this.#workspaceId)
    } catch (error) {
      showToast(t('workspace.copy.error.status', { error: errorMessage(error) }), 'error')
    }
  }

  /** Starts cloning into a new folder named after `name`, inside `parent` ('' is the usual folder). */
  async clone(name: string, parent = ''): Promise<void> {
    await this.#change(async () => {
      this.info = await this.#shell.createWorkspaceCheckout({ repo_id: this.#repoId, workspace_id: this.#workspaceId, name, parent })
    }, 'workspace.copy.error.clone')
  }

  pull = (): Promise<void> => this.#sync('pull', () => this.#shell.applyWorkspaceCheckoutPull(this.#repoId, this.#workspaceId))
  push = (): Promise<void> => this.#sync('push', () => this.#shell.applyWorkspaceCheckoutPush(this.#repoId, this.#workspaceId))
  merge = (): Promise<void> => this.#sync('merge', () => this.#shell.applyWorkspaceCheckoutMerge(this.#repoId, this.#workspaceId))

  /** Opens a file or folder of the copy in the program this computer uses for it; '' is the copy's own folder. */
  async open(path = ''): Promise<void> {
    try {
      await this.#shell.applyWorkspaceCheckoutOpen(this.#repoId, this.#workspaceId, path)
    } catch (error) {
      showToast(t('workspace.copy.error.open', { error: errorMessage(error) }), 'error')
    }
  }

  /** Shows a file of the copy in this computer's file manager. */
  async reveal(path: string): Promise<void> {
    try {
      await this.#shell.applyWorkspaceCheckoutReveal(this.#repoId, this.#workspaceId, path)
    } catch (error) {
      showToast(t('workspace.copy.error.reveal', { error: errorMessage(error) }), 'error')
    }
  }

  /** Stops tracking the copy. Its folder stays where it is. */
  async forget(): Promise<void> {
    await this.#change(async () => {
      await this.#shell.deleteWorkspaceCheckout(this.#repoId, this.#workspaceId)
      await this.refresh()
    }, 'workspace.copy.error.forget')
  }

  async #change(action: () => Promise<void>, failKey: string): Promise<void> {
    if (this.busy) return
    this.busy = true
    try {
      await action()
    } catch (error) {
      showToast(t(failKey, { error: errorMessage(error) }), 'error')
    } finally {
      this.busy = false
    }
  }

  async #sync(kind: SyncKind, run: () => Promise<WorkspaceSync>): Promise<void> {
    await this.#change(async () => {
      this.#report(kind, await run())
      await this.refresh()
    }, FAILED[kind])
  }

  #report(kind: SyncKind, result: WorkspaceSync): void {
    const server = this.server
    switch (result.status) {
      case 'diverged':
        showToast(t('workspace.copy.result.diverged', { server }), 'error')
        break
      case 'server_dirty':
        showToast(t('workspace.copy.result.server_dirty', { server }), 'error')
        break
      case 'conflict':
        showToast(t('workspace.copy.result.conflict', { files: result.detail.split('\n').join(', ') }), 'error')
        break
      case 'up_to_date':
        showToast(t('workspace.copy.result.up_to_date'), 'success')
        break
      default:
        showToast(t(MOVED[kind], { server }), 'success')
    }
  }
}

const copies = new WeakMap<CopyShell, Map<string, LocalCopy>>()

/** The one LocalCopy of a workspace through a shell, so everything that shows the copy sees it change together. */
export function localCopyOf(shell: CopyShell, repoId: string, workspaceId: string, server: string): LocalCopy {
  let known = copies.get(shell)
  if (!known) copies.set(shell, (known = new Map()))
  const key = `${repoId}|${workspaceId}`
  let copy = known.get(key)
  if (!copy) known.set(key, (copy = new LocalCopy(shell, repoId, workspaceId, server)))
  return copy
}
