import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { SvelteSet } from 'svelte/reactivity'
import { describe, expect, it, vi } from 'vitest'
import { buildFilesTree, type FileEntry } from '../../lib/workspace/entries'
import { attached, workspace, workspaceVault } from '../../lib/workspace/fixtures'
import { LinkedWorkspaces } from '../../lib/workspace/linked.svelte'
import WorkspaceFilesRows from './WorkspaceFilesRows.svelte'

const entry = (path: string, isDir = false): FileEntry => ({ id: `e-${path}`, workspace_id: 'w1', path, ...(isDir ? { is_dir: true } : {}) })

async function setup(entries: FileEntry[]) {
  const made = await workspaceVault(attached(), { getWorkspaceLocation: async () => ({ project_id: 'p1', workspace: workspace() }) })
  const linked = new LinkedWorkspaces(made.workspaces)
  await linked.ensure(entries)
  const handlers = { onopen: vi.fn(), onremove: vi.fn(), onrelink: vi.fn() }
  render(WorkspaceFilesRows, { nodes: buildFilesTree(entries), linked, toggled: new SvelteSet<string>(), ...handlers })
  return handlers
}

describe('WorkspaceFilesRows', () => {
  it('folds a folder the paths imply, which has nothing of its own to remove', async () => {
    const { onopen } = await setup([entry('notes/today.md')])
    const folder = screen.getByRole('button', { name: 'notes' })
    // Only the file under it is on the card, to remove.
    expect(screen.getAllByRole('button', { name: 'Remove from card' })).toHaveLength(1)
    await userEvent.click(screen.getByRole('button', { name: 'today.md' }))
    expect(onopen).toHaveBeenCalledExactlyOnceWith('w1', 'notes/today.md')
    await userEvent.click(folder)
    expect(folder).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByRole('button', { name: 'today.md' })).toBeNull()
  })

  it('hands back the entry to remove or to choose again', async () => {
    const lost = entry('notes/lost.md')
    const { onremove, onrelink, onopen } = await setup([lost])
    expect(await screen.findByRole('button', { name: 'lost.md Missing' })).toBeDisabled()
    await userEvent.click(screen.getByRole('button', { name: 'Relink' }))
    expect(onrelink).toHaveBeenCalledExactlyOnceWith(lost)
    await userEvent.click(screen.getByRole('button', { name: 'Remove from card' }))
    expect(onremove).toHaveBeenCalledExactlyOnceWith(lost)
    expect(onopen).not.toHaveBeenCalled()
  })

  it('lists what a named folder holds now, under it', async () => {
    const { onopen } = await setup([entry('notes', true)])
    await userEvent.click(screen.getByRole('button', { name: 'notes' }))
    await userEvent.click(await screen.findByRole('button', { name: 'today.md' }))
    expect(onopen).toHaveBeenCalledExactlyOnceWith('w1', 'notes/today.md')
  })
})
