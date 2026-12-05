import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoApi, WorkspaceState } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { toasts } from '../../lib/toast.svelte'
import { viewport } from '../../lib/viewport.svelte'
import { attached, workspaceVault } from '../../lib/workspace/fixtures'
import { workspacePanel } from '../../lib/workspace/panel.svelte'
import WorkspacePanel from './WorkspacePanel.svelte'

async function setup(current: WorkspaceState = attached(), repo: Partial<RepoApi> = {}, projectId: string | null = 'p1') {
  const made = await workspaceVault(current, repo)
  const onclose = vi.fn()
  render(WorkspacePanel, { vault: made.vault, projectId, projectName: 'BRUV', local: true, onclose })
  return { ...made, onclose, panel: screen.getByRole('complementary', { name: 'Workspace' }) }
}

beforeEach(() => {
  viewport.layout = 'wide'
  workspacePanel.reset()
  confirmState.answer(false)
})

describe('WorkspacePanel', () => {
  it("shows the files of the project's workspace, and opens the one pressed", async () => {
    const { vault, panel, onclose } = await setup()
    expect(within(panel).getByRole('heading', { name: 'Workspace' })).toBeInTheDocument()
    await userEvent.click(await screen.findByRole('button', { name: 'README.md' }))
    expect(vault.workspaces.viewing).toEqual({ projectId: 'p1', path: 'README.md' })
    await userEvent.click(screen.getByRole('button', { name: 'Close' }))
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it("folds, under the files, what this device does with them and what BRUV knows of the folder, as 1.0's", async () => {
    await setup(attached({ adapter: 'obsidian-vault', git_serve: 'ready' }))
    expect(await screen.findByRole('button', { name: 'Details obsidian-vault' })).toHaveAttribute('aria-expanded', 'false')
    await userEvent.click(screen.getByRole('button', { name: 'On this device Local' }))
    expect(screen.getByRole('button', { name: 'Open folder' })).toBeInTheDocument()
    expect(screen.getByText('/repos/r1/workspaces/w1/git/')).toBeInTheDocument()
  })

  it('offers a project with no workspace one', async () => {
    await setup({ attached: false })
    expect(await screen.findByText('Connect this project to a real body of work — a folder, a repo, a vault.')).toBeInTheDocument()
    expect(screen.queryByRole('toolbar')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Attach a workspace' }))
    expect(screen.getByRole('dialog', { name: 'Attach Workspace' })).toBeInTheDocument()
  })

  it('makes a file where asked, shows it in the tree and opens it', async () => {
    const createWorkspaceFile = vi.fn<RepoApi['createWorkspaceFile']>(async (_projectId, path) => path)
    const { vault, listWorkspaceDir } = await setup(attached(), { createWorkspaceFile })
    const notes = within((await screen.findByRole('button', { name: 'notes' })).parentElement!)
    await userEvent.click(notes.getByRole('button', { name: 'New file' }))
    await userEvent.type(screen.getByLabelText('Inside notes'), 'idea.md{Enter}')
    await waitFor(() => expect(vault.workspaces.viewing).toEqual({ projectId: 'p1', path: 'notes/idea.md' }))
    expect(createWorkspaceFile).toHaveBeenCalledExactlyOnceWith('p1', 'notes/idea.md')
    expect(screen.queryByRole('dialog', { name: 'New file' })).toBeNull()
    // The folder it went in is read again, and opened.
    await waitFor(() => expect(listWorkspaceDir).toHaveBeenCalledWith('p1', 'notes'))
    expect(vault.workspaces.tree.isOpen('notes')).toBe(true)
  })

  it("makes a folder, or a folder from a template, in the workspace's own folder from the Files heading", async () => {
    const createWorkspaceDir = vi.fn<RepoApi['createWorkspaceDir']>(async (_projectId, path) => path)
    const { vault } = await setup(attached(), { createWorkspaceDir, listProjectFolderTemplates: async () => [] })
    const toolbar = await screen.findByRole('toolbar', { name: 'Files' })
    await userEvent.click(within(toolbar).getByRole('button', { name: 'New folder' }))
    await userEvent.type(screen.getByLabelText('At the workspace root'), 'drafts{Enter}')
    await waitFor(() => expect(createWorkspaceDir).toHaveBeenCalledExactlyOnceWith('p1', 'drafts'))
    expect(vault.workspaces.viewing).toBeNull()
    await userEvent.click(within(toolbar).getByRole('button', { name: 'From template' }))
    expect(screen.getByRole('dialog', { name: 'From template' })).toBeInTheDocument()
  })

  it('detaches the workspace only once the user is sure, and says the files stay', async () => {
    const deleteWorkspace = vi.fn<RepoApi['deleteWorkspace']>(async () => undefined)
    const { stored } = await setup(attached(), { deleteWorkspace })
    await userEvent.click(await screen.findByRole('button', { name: 'Detach workspace' }))
    expect(confirmState.pending?.message).toBe('Detach this workspace? The folder and its files are not touched — only the project link is removed.')
    stored({ attached: false })
    confirmState.answer(true)
    await waitFor(() => expect(deleteWorkspace).toHaveBeenCalledExactlyOnceWith('p1'))
    expect(await screen.findByText('Connect this project to a real body of work — a folder, a repo, a vault.')).toBeInTheDocument()
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toContain('Workspace detached'))
  })

  it('refreshes the index from the header', async () => {
    const updateWorkspaceIndex = vi.fn<RepoApi['updateWorkspaceIndex']>()
    await setup(attached(), { updateWorkspaceIndex })
    await userEvent.click(await screen.findByRole('button', { name: 'Refresh index' }))
    await waitFor(() => expect(updateWorkspaceIndex).toHaveBeenCalledExactlyOnceWith('p1'))
  })

  it('says why the workspace could not be read, and reads it again', async () => {
    // A workspace that couldn't be read is read once more when the panel opens on it; this one fails then too.
    const getWorkspace = vi.fn().mockRejectedValueOnce(new Error('offline')).mockRejectedValueOnce(new Error('offline')).mockResolvedValue(attached())
    await setup(attached(), { getWorkspace })
    expect(await screen.findByText("Couldn't load the workspace: offline")).toBeInTheDocument()
    // It waits to be asked: a server that is down is not asked again and again.
    await new Promise((resolve) => setTimeout(resolve, 20))
    expect(getWorkspace).toHaveBeenCalledTimes(2)
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('toolbar')).toBeInTheDocument()
  })

  it('says to open a project when none is on show', async () => {
    await setup(attached(), {}, null)
    expect(await screen.findByText('Open a project to see its workspace.')).toBeInTheDocument()
  })
})
