// The workspaces of the open vault: the folder of real files a project
// may be connected to. One is "on show" (the Workspace panel's, for the
// project on show); a card's Workspace Files block may reach another's.
// Kept current from the vault's feed: `workspace.changed` reloads what is
// shown of that project's workspace, `foldertemplates.changed` the lists
// of folder templates.
import type { FolderTemplate, FolderTemplateDescriptor, FolderTemplateInspection, FolderTemplateParam, FolderTemplatePreview, RepoApi, Workspace, WorkspaceEdit, WorkspaceLocation, WorkspacePublishReport, WorkspaceState } from '../api/contract.gen'
import { t } from '../i18n'
import { LiveList, type ListState } from '../liveList.svelte'
import { errorMessage } from '../toast.svelte'
import type { DocumentSource } from './document.svelte'
import { WorkspaceTree } from './tree.svelte'

/** Runs a change against the vault, showing a failure as a toast: `VaultStore.attempt`. */
export type Attempt = <T>(failKey: string, change: (api: RepoApi) => Promise<T>) => Promise<T | undefined>

export type EntryKind = 'file' | 'folder'

/** What can be made in a folder of a workspace. */
export type NewAction = EntryKind | 'template'

/** What kind of folder a workspace is, in words; an adapter this version does not know is shown by its id. */
export function adapterName(adapter: string): string {
  const name = t(`workspace.adapter.${adapter}`)
  return name.startsWith('workspace.adapter.') ? adapter : name
}

/** A file open in the editor. */
export interface OpenFile {
  projectId: string
  path: string
}

export class Workspaces {
  /** The project whose workspace is on show. */
  projectId = $state<string | null>(null)
  /** That project's workspace, or that it has none. */
  current = $state<WorkspaceState | null>(null)
  loadState = $state<ListState>('idle')
  error = $state('')
  reindexing = $state(false)
  /** The files of the workspace on show. */
  readonly tree: WorkspaceTree
  /** The file the editor has open, whichever workspace it is in. */
  viewing = $state<OpenFile | null>(null)

  #revisions = $state<Record<string, number>>({})
  #templatesRevision = $state(0)
  readonly #locations = new Map<string, Promise<WorkspaceLocation | null>>()
  readonly #repoId: string
  readonly #api: RepoApi
  readonly #resolve: (path: string) => string
  readonly #attempt: Attempt

  constructor(repoId: string, api: RepoApi, resolve: (path: string) => string, attempt: Attempt) {
    this.#repoId = repoId
    this.#api = api
    this.#resolve = resolve
    this.#attempt = attempt
    this.tree = new WorkspaceTree((dir) => (this.projectId ? api.listWorkspaceDir(this.projectId, dir) : Promise.resolve([])))
  }

  get workspace(): Workspace | null {
    return this.current?.workspace ?? null
  }

  // ---- the workspace on show ---------------------------------------------

  /** Puts a project's workspace on show, or none. */
  async show(projectId: string | null): Promise<void> {
    if (projectId === this.projectId && this.loadState !== 'error' && this.loadState !== 'idle') return
    this.projectId = projectId
    this.current = null
    this.tree.clear()
    await this.#load(true)
  }

  /** Reads again what is on show: the feed said it changed, or could not say what did. */
  reload(): void {
    if (this.loadState === 'idle') return
    void this.#load(false)
    void this.tree.refresh()
  }

  retry(): Promise<void> {
    return this.#load(true)
  }

  async #load(visibly: boolean): Promise<void> {
    const id = this.projectId
    if (!id) {
      this.loadState = 'idle'
      return
    }
    if (visibly) this.loadState = 'loading'
    try {
      const current = await this.#api.getWorkspace(id)
      if (this.projectId !== id) return
      this.current = current
      this.loadState = 'ready'
    } catch (error) {
      if (this.projectId !== id || this.current) return
      this.error = errorMessage(error)
      this.loadState = 'error'
    }
  }

  /** Reads the folder again and makes a fresh index of it. */
  async reindex(): Promise<void> {
    const id = this.projectId
    if (!id || this.reindexing) return
    this.reindexing = true
    await this.#attempt('workspace.error.reindex', (api) => api.updateWorkspaceIndex(id))
    this.reindexing = false
    this.reload()
  }

  /** Disconnects the workspace on show. The folder and its files are untouched. */
  async detach(): Promise<boolean> {
    const id = this.projectId
    if (!id) return false
    const done = await this.#attempt('workspace.error.detach', async (api) => {
      await api.deleteWorkspace(id)
      return true
    })
    if (done) await this.#load(false)
    return done === true
  }

  /** Changes the launch command, whether BRUV commits what it writes, or whether the folder is published. */
  async update(edit: WorkspaceEdit, failKey = 'workspace.error.save'): Promise<boolean> {
    const id = this.projectId
    if (!id) return false
    const workspace = await this.#attempt(failKey, (api) => api.updateWorkspace(id, edit))
    if (workspace && this.projectId === id && this.current) this.current = { ...this.current, workspace }
    return workspace !== undefined
  }

  /** Where another device clones a published workspace from. */
  cloneUrl(workspace: Workspace): string {
    return this.#resolve(`/repos/${encodeURIComponent(this.#repoId)}/workspaces/${encodeURIComponent(workspace.id)}/git/`)
  }

  // ---- the feed ------------------------------------------------------------

  workspaceChanged(projectId: string): void {
    this.#locations.clear()
    this.#revisions[projectId] = (this.#revisions[projectId] ?? 0) + 1
    if (projectId === this.projectId) this.reload()
  }

  templatesChanged(): void {
    this.#templatesRevision++
  }

  /** Goes up each time a project's workspace changes: read it in an effect to keep a tree of it current. */
  revision(projectId: string): number {
    return this.#revisions[projectId] ?? 0
  }

  /** Goes up each time the folder templates change. */
  get templatesRevision(): number {
    return this.#templatesRevision
  }

  // ---- any project's workspace: a failure is the caller's to show -------------

  stateOf(projectId: string): Promise<WorkspaceState> {
    return this.#api.getWorkspace(projectId)
  }

  /** The project a workspace belongs to; null when it is no longer connected. Remembered until a workspace changes. */
  locate(workspaceId: string): Promise<WorkspaceLocation | null> {
    let found = this.#locations.get(workspaceId)
    if (!found) {
      found = this.#api.getWorkspaceLocation(workspaceId).catch(() => null)
      this.#locations.set(workspaceId, found)
    }
    return found
  }

  /** A tree of a project's workspace, for a picker or a block. */
  treeFor(projectId: string): WorkspaceTree {
    return new WorkspaceTree((dir) => this.#api.listWorkspaceDir(projectId, dir))
  }

  /** A text file of a workspace, as the editor reads and writes it. */
  document(file: OpenFile): DocumentSource {
    return {
      open: () => this.#api.getWorkspaceFile(file.projectId, file.path),
      stamp: () => this.#api.getWorkspaceFileStamp(file.projectId, file.path),
      save: (content, expectedHash) => this.#api.updateWorkspaceFile(file.projectId, file.path, content, expectedHash),
    }
  }

  open(file: OpenFile): void {
    this.viewing = file
  }

  close(): void {
    this.viewing = null
  }

  /** Connects a folder, by its full path on the machine serving the vault. */
  async attach(projectId: string, dir: string): Promise<Workspace> {
    const workspace = await this.#api.createWorkspace(projectId, dir)
    if (projectId === this.projectId) await this.#load(false)
    return workspace
  }

  /** Generates a folder from a template and connects it. */
  async attachFromTemplate(projectId: string, ref: string, targetParent: string, values: Record<string, string>): Promise<Workspace> {
    const workspace = await this.#api.createWorkspaceFromTemplate(projectId, ref, targetParent, values)
    if (projectId === this.projectId) await this.#load(false)
    return workspace
  }

  /** Makes an empty file or a folder, with any folders missing above it; resolves its path. */
  createEntry(projectId: string, kind: EntryKind, path: string): Promise<string> {
    return kind === 'file' ? this.#api.createWorkspaceFile(projectId, path) : this.#api.createWorkspaceDir(projectId, path)
  }

  /** Generates a folder from a template inside a workspace; resolves its path there. */
  generateFolder(projectId: string, ref: string, targetPath: string, cardId: string, values: Record<string, string>): Promise<string> {
    return this.#api.createWorkspaceFolderFromTemplate(projectId, ref, targetPath, cardId, values)
  }

  publishReport(projectId: string): Promise<WorkspacePublishReport> {
    return this.#api.getWorkspacePublishReport(projectId)
  }

  // ---- folder templates ------------------------------------------------------

  /** The vault's folder templates, or with a project those usable from it (its workspace's own first). */
  templates(projectId?: string): LiveList<FolderTemplate> {
    return new LiveList(() => (projectId ? this.#api.listProjectFolderTemplates(projectId) : this.#api.listFolderTemplates()))
  }

  templateParams(ref: string): Promise<FolderTemplateParam[]> {
    return this.#api.getFolderTemplateParams(ref)
  }

  templatePreview(ref: string, values: Record<string, string>): Promise<FolderTemplatePreview> {
    return this.#api.getFolderTemplatePreview(ref, values)
  }

  /** Looks at a template, or at a folder (by its full path) that might be one. */
  inspectTemplate(ref: string): Promise<FolderTemplateInspection> {
    return this.#api.getFolderTemplateInspection(ref)
  }

  /** Copies a template folder into the vault: for one brand, or with '' for every brand. */
  importTemplate(srcDir: string, brandId: string): Promise<FolderTemplate> {
    return this.#api.importFolderTemplate(srcDir, brandId)
  }

  saveTemplate(ref: string, descriptor: FolderTemplateDescriptor): Promise<void> {
    return this.#api.updateFolderTemplate(ref, descriptor)
  }

  async deleteTemplate(id: string): Promise<boolean> {
    const done = await this.#attempt('foldertemplate.error.delete', async (api) => {
      await api.deleteFolderTemplate(id)
      return true
    })
    return done === true
  }
}
