// What a Workspace Files block keeps: the files and folders of a
// workspace a card is about, each by its path. Readers take whatever is
// stored (a vault is written by many hands) and never throw.
import { newId } from '../blocks/values'
import { cleanPath } from './paths'

export interface FileEntry {
  id: string
  workspace_id: string
  path: string
  is_dir?: boolean
}

export type FilesDisplay = 'tree' | 'flat'

/** One row of the block shown as a tree. */
export interface FilesNode {
  /** Workspace and path: what the row is keyed by. */
  key: string
  name: string
  path: string
  workspaceId: string
  /** Set on a row that is an entry; absent on a folder that only the paths under it imply. */
  entry?: FileEntry
  children: FilesNode[]
}

const key = (workspaceId: string, path: string) => `${workspaceId}:${path}`

export function asFileEntries(value: unknown): FileEntry[] {
  if (!Array.isArray(value)) return []
  return value.flatMap((item: unknown, index): FileEntry[] => {
    if (typeof item !== 'object' || item === null) return []
    const row = item as Record<string, unknown>
    const path = typeof row.path === 'string' ? cleanPath(row.path) : ''
    const workspaceId = typeof row.workspace_id === 'string' ? row.workspace_id : ''
    if (!path || !workspaceId) return []
    const id = typeof row.id === 'string' && row.id ? row.id : `wsf-${index}`
    return [row.is_dir === true ? { id, workspace_id: workspaceId, path, is_dir: true } : { id, workspace_id: workspaceId, path }]
  })
}

export function asFilesDisplay(meta: Record<string, unknown> | undefined): FilesDisplay {
  return meta?.display === 'flat' ? 'flat' : 'tree'
}

export function newFileEntry(workspaceId: string, path: string, isDir: boolean): FileEntry {
  const entry: FileEntry = { id: newId('wsf'), workspace_id: workspaceId, path: cleanPath(path) }
  if (isDir) entry.is_dir = true
  return entry
}

/** The entries with those added that are not already there (same workspace and path). */
export function mergeFileEntries(existing: readonly FileEntry[], added: readonly FileEntry[]): FileEntry[] {
  const seen = new Set(existing.map((entry) => key(entry.workspace_id, entry.path)))
  const merged = [...existing]
  for (const entry of added) {
    if (seen.has(key(entry.workspace_id, entry.path))) continue
    seen.add(key(entry.workspace_id, entry.path))
    merged.push(entry)
  }
  return merged
}

/** The entries with one swapped for others, which go last: what is shown is sorted, so where they are kept does not matter. */
export function replaceFileEntry(existing: readonly FileEntry[], id: string, replacements: readonly FileEntry[]): FileEntry[] {
  const at = existing.findIndex((entry) => entry.id === id)
  if (at < 0) return mergeFileEntries(existing, replacements)
  return mergeFileEntries([...existing.slice(0, at), ...existing.slice(at + 1)], replacements)
}

const byName = (a: string, b: string) => a.localeCompare(b, undefined, { sensitivity: 'base' })

/** The entries as a flat list: by workspace, then by path. */
export function sortedFileEntries(entries: readonly FileEntry[]): FileEntry[] {
  return [...entries].sort((a, b) => a.workspace_id.localeCompare(b.workspace_id) || byName(a.path, b.path))
}

export function isFolderNode(node: FilesNode): boolean {
  return node.entry ? node.entry.is_dir === true : true
}

function sortNodes(nodes: FilesNode[]): void {
  nodes.sort((a, b) => Number(!isFolderNode(a)) - Number(!isFolderNode(b)) || byName(a.name, b.name))
  for (const node of nodes) sortNodes(node.children)
}

/**
 * The entries grouped by the folders their paths share: `notes/a.md` and
 * `notes/b.md` sit under an implied `notes`. Folders first, then files,
 * each by name.
 */
export function buildFilesTree(entries: readonly FileEntry[]): FilesNode[] {
  const roots: FilesNode[] = []
  for (const entry of entries) {
    let level = roots
    let path = ''
    const parts = entry.path.split('/')
    parts.forEach((name, index) => {
      path = path ? `${path}/${name}` : name
      let node = level.find((candidate) => candidate.path === path && candidate.workspaceId === entry.workspace_id)
      if (!node) {
        node = { key: key(entry.workspace_id, path), name, path, workspaceId: entry.workspace_id, children: [] }
        level.push(node)
      }
      if (index === parts.length - 1) node.entry = entry
      level = node.children
    })
  }
  sortNodes(roots)
  return roots
}
