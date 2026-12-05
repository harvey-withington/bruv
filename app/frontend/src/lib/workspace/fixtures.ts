// What the workspace tests share: a workspace, the files in it, and a
// vault whose backend answers for them.
import { vi } from 'vitest'
import type { FolderTemplate, FolderTemplateInspection, RepoApi, Workspace, WorkspaceCheckout, WorkspaceEntry, WorkspaceOverview, WorkspacePublishReport, WorkspaceState } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { VaultStore } from '../vault.svelte'

export const NOW = '2027-01-01T00:00:00Z'

export const workspace = (patch: Partial<Workspace> = {}): Workspace => ({ id: 'w1', project_id: 'p1', origin: { kind: 'local', url: 'D:/work/song' }, adapter: 'plain-folder', created_at: NOW, updated_at: NOW, ...patch })

export const overview = (patch: Partial<WorkspaceOverview> = {}): WorkspaceOverview => ({ generated_at: NOW, adapter: 'plain-folder', summary: 'Folder with 3 files in 1 folder (2.0 KB).', details: {}, warnings: [], entries: 4, ...patch })

export const attached = (patch: Partial<Workspace> = {}, index: Partial<WorkspaceOverview> = {}): WorkspaceState => ({ attached: true, workspace: workspace(patch), index: overview(index) })

export const DISK: Record<string, WorkspaceEntry[]> = {
  '': [{ path: 'README.md' }, { path: 'notes', is_dir: true }],
  notes: [{ path: 'notes/today.md' }, { path: 'notes/plan.txt' }],
}

export const template = (id: string, patch: Partial<FolderTemplate> = {}): FolderTemplate => ({
  id,
  name: 'Screenplay',
  description: 'A Fountain screenplay with a title page.',
  default_target_path: '',
  parameters: [{ name: 'title', type: 'text', prompt: 'Screenplay title?', placeholder: 'e.g. Brick and Steel', replace_in_file_names: true, replace_in_files: true }],
  scope: 'global',
  ...patch,
})

/** What the machine holding a folder finds there before publishing it: a plain folder of three files. */
/** How this computer's copy of a workspace stands: none, until told otherwise. */
export const checkout = (patch: Partial<WorkspaceCheckout> = {}): WorkspaceCheckout => ({ workspace_id: 'w1', has_copy: false, local_path: '', branch: '', status: 'idle', progress: '', error: '', dirty: false, ahead: 0, behind: 0, diverged: false, git_available: true, ...patch })

export const publishReport = (patch: Partial<WorkspacePublishReport> = {}): WorkspacePublishReport => ({ path: 'D:/work/song', git_available: true, git_version: 'git version 2.47.0', state: '', is_repo: false, has_commits: false, uncommitted_paths: 0, has_gitignore: false, files: 3, bytes: 2048, truncated: false, ...patch })

/** What looking at a template (or a folder that might be one) says. */
export const inspection = (patch: Partial<FolderTemplateInspection> = {}): FolderTemplateInspection => ({ name: 'Screenplay', description: '', default_target_path: '', parameters: [], is_template: true, size_bytes: 4096, large_warning: false, issues: [], ...patch })

const node = (id: string, name: string) => ({ id, name, slug: id, position: 0, created_at: NOW, updated_at: NOW })
export const tree = {
  brands: [{ ...node('b1', 'Good Egg'), streams: [{ ...node('s1', 'Apps'), brand_id: 'b1', projects: [{ ...node('p1', 'BRUV'), stream_id: 's1', brand_id: 'b1', categories: [{ ...node('todo', 'To do'), project_id: 'p1' }] }] }] }],
}

/** A vault whose project p1 has the given workspace (or none) on show. */
export async function workspaceVault(current: WorkspaceState = attached(), repo: Partial<RepoApi> = {}, disk = DISK) {
  const held = { current }
  const getWorkspace = vi.fn(async () => held.current)
  const listWorkspaceDir = vi.fn(async (_projectId: string, dir: string) => {
    const entries = disk[dir]
    if (!entries) throw new Error('no such folder')
    return entries
  })
  // A change that fails reloads the vault: what that reads is here, so a test sees only its own failure.
  const catalog: Partial<RepoApi> = { listCardTypes: async () => [], listCardTemplates: async () => [], getTagColors: async () => ({}), listUnfiledCards: async () => [] }
  const backend = mockBackend({ repo: { getTree: async () => tree, ...catalog, getWorkspace, listWorkspaceDir, ...repo } })
  const vault = new VaultStore('r1', backend.repo('r1'))
  await vault.loadTree()
  await vault.workspaces.show('p1')
  return {
    vault,
    backend,
    workspaces: vault.workspaces,
    getWorkspace,
    listWorkspaceDir,
    /** Changes what the vault answers the next time the workspace is read. */
    stored: (next: WorkspaceState) => (held.current = next),
  }
}
