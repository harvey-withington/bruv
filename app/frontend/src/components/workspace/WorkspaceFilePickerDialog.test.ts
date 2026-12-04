import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { RepoApi } from '../../lib/api/contract.gen'
import { attached, workspaceVault } from '../../lib/workspace/fixtures'
import type { TreeNode } from '../../lib/workspace/tree.svelte'
import WorkspaceFilePickerDialog from './WorkspaceFilePickerDialog.svelte'

async function setup(repo: Partial<RepoApi> = {}) {
  const made = await workspaceVault(attached(), repo)
  const onpick = vi.fn<(nodes: TreeNode[]) => void>()
  const onclose = vi.fn()
  render(WorkspaceFilePickerDialog, { vault: made.vault, projectId: 'p1', tree: made.workspaces.treeFor('p1'), card: { id: 'c1', title: 'Song' }, onpick, onclose })
  return { ...made, onpick, onclose }
}

describe('WorkspaceFilePickerDialog', () => {
  it('hands back the files and folders ticked', async () => {
    const { onpick } = await setup()
    const add = screen.getByRole('button', { name: 'Add' })
    expect(add).toBeDisabled()
    expect(screen.getByText('Tick the files and folders this card is about.')).toBeInTheDocument()
    await userEvent.click(await screen.findByRole('button', { name: 'Select README.md' }))
    await userEvent.click(screen.getByRole('button', { name: 'Select notes' }))
    // Pressing a file's name ticks it too; pressing a folder's opens it.
    await userEvent.click(screen.getByRole('button', { name: 'README.md' }))
    expect(screen.getByText('1 chosen')).toBeInTheDocument()
    await userEvent.click(add)
    expect(onpick).toHaveBeenCalledExactlyOnceWith([expect.objectContaining({ path: 'notes', isDir: true })])
  })

  it('makes a file the folder lacks, and ticks it', async () => {
    const createWorkspaceFile = vi.fn<RepoApi['createWorkspaceFile']>(async (_projectId, path) => path)
    const { onpick } = await setup({ createWorkspaceFile })
    await userEvent.click(screen.getByRole('button', { name: 'New file' }))
    await userEvent.type(screen.getByLabelText("Name, in the workspace's folder"), 'chorus.md{Enter}')
    await waitFor(() => expect(screen.getByText('1 chosen')).toBeInTheDocument())
    expect(createWorkspaceFile).toHaveBeenCalledExactlyOnceWith('p1', 'chorus.md')
    await userEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(onpick).toHaveBeenCalledExactlyOnceWith([{ path: 'chorus.md', name: 'chorus.md', isDir: false, symlink: false }])
  })

  it('closes without choosing', async () => {
    const { onpick, onclose } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalledTimes(1)
    expect(onpick).not.toHaveBeenCalled()
  })
})
