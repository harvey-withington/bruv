// What BRUV can do on the computer its user is sitting at: open a file in
// its own program, show it in the file manager, run a workspace's launch
// command, ask for a folder in the system's own dialog. Only the desktop
// app can (`available`), and what is about a vault's files only while it
// is using its own server (`local`): connected to another server, the
// files are on that server's computer, and this one has at most its own
// copy of a workspace (lib/workspace/deviceFiles chooses between the
// two). What can't be done stays on show, disabled, saying so.
import type { UpdateCheck } from './api/contract.gen'
import { t } from './i18n'
import { session } from './session.svelte'
import { errorMessage, showToast } from './toast.svelte'

/** A file or folder of a project's workspace; path '' is the workspace's own folder. */
export interface WorkspacePlace {
  repoId: string
  projectId: string
  path: string
}

class ThisComputer {
  /** True in the desktop app. */
  get available(): boolean {
    return session.shell != null
  }

  /** True where the vaults' files are on this computer: the desktop app using its own server. */
  get local(): boolean {
    return session.local
  }

  /** Does something on this computer; a failure is a toast. Resolves to whether it worked. */
  async #attempt(failKey: string, action: () => Promise<void> | undefined): Promise<boolean> {
    try {
      await action()
      return true
    } catch (error) {
      showToast(t(failKey, { error: errorMessage(error) }), 'error')
      return false
    }
  }

  /** Opens a workspace's file or folder in the program this computer uses for it. */
  open(place: WorkspacePlace): Promise<boolean> {
    return this.#attempt('computer.error.open', () => session.shell?.applyWorkspaceOpen(place.repoId, place.projectId, place.path))
  }

  /** Shows a workspace's file in this computer's file manager. */
  reveal(place: WorkspacePlace): Promise<boolean> {
    return this.#attempt('computer.error.reveal', () => session.shell?.applyWorkspaceReveal(place.repoId, place.projectId, place.path))
  }

  /** Runs the launch command in a workspace's settings. */
  launch(repoId: string, projectId: string): Promise<boolean> {
    return this.#attempt('computer.error.launch', () => session.shell?.applyWorkspaceLaunch(repoId, projectId))
  }

  /** Opens the folder BRUV keeps its own files in. */
  openDataFolder(): Promise<boolean> {
    return this.#attempt('computer.error.open', () => session.shell?.applyDataFolderOpen())
  }

  /** Asks for a folder in the system's dialog; null when none was chosen. */
  async chooseFolder(title: string): Promise<string | null> {
    let chosen = ''
    await this.#attempt('computer.error.choose_folder', async () => {
      chosen = (await session.shell?.getFolderChoice(title)) ?? ''
    })
    return chosen || null
  }

  /** Asks whether a newer BRUV is out; null where there is no desktop app to ask. */
  async checkForUpdates(): Promise<UpdateCheck | null> {
    return (await session.shell?.getUpdateCheck()) ?? null
  }
}

export const thisComputer = new ThisComputer()
