// A file or folder dragged out of the Workspace panel's tree onto a card's
// Workspace Files block, as 1.0's was. The browser's own drag carries it,
// under a type of BRUV's own, so nothing else on the page takes it for
// text or a link.

export const WORKSPACE_DRAG_TYPE = 'application/x-bruv-workspace-entry'

export interface WorkspaceDrag {
  workspaceId: string
  path: string
  isDir: boolean
}

export function setWorkspaceDrag(data: DataTransfer | null, drag: WorkspaceDrag): void {
  if (!data) return
  data.setData(WORKSPACE_DRAG_TYPE, JSON.stringify(drag))
  data.effectAllowed = 'copy'
}

/** Whether a drag carries a workspace entry; while it is over a target, only its types can be read. */
export function hasWorkspaceDrag(data: DataTransfer | null): boolean {
  return data !== null && Array.from(data.types).includes(WORKSPACE_DRAG_TYPE)
}

/** The entry a drop carries, or null for anything else. */
export function readWorkspaceDrag(data: DataTransfer | null): WorkspaceDrag | null {
  const raw = data?.getData(WORKSPACE_DRAG_TYPE)
  if (!raw) return null
  try {
    const value: unknown = JSON.parse(raw)
    if (typeof value !== 'object' || value === null) return null
    const { workspaceId, path, isDir } = value as Record<string, unknown>
    if (typeof workspaceId !== 'string' || typeof path !== 'string' || workspaceId === '' || path === '') return null
    return { workspaceId, path, isDir: isDir === true }
  } catch {
    return null
  }
}
