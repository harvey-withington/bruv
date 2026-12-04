import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoApi, WorkspaceState } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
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
    expect(within(panel).getByText('BRUV')).toBeInTheDocument()
    await userEvent.click(await screen.findByRole('button', { name: 'README.md' }))
    expect(vault.workspaces.viewing).toEqual({ projectId: 'p1', path: 'README.md' })
    await userEvent.click(screen.getByRole('button', { name: 'Close the workspace panel' }))
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it('folds what it knows of the folder, its settings and its publishing under the files', async () => {
    await setup(attached({ adapter: 'obsidian-vault', git_serve: 'ready' }))
    expect(await screen.findByRole('button', { name: 'Details Obsidian vault' })).toHaveAttribute('aria-expanded', 'false')
    expect(screen.getByRole('button', { name: 'Settings' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Publishing Published' }))
    expect(screen.getByText('/repos/r1/workspaces/w1/git/')).toBeInTheDocument()
  })

  it('offers a project with no workspace one', async () => {
    await setup({ attached: false })
    expect(await screen.findByText('This project has no workspace.')).toBeInTheDocument()
    expect(screen.queryByRole('toolbar')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Connect a folder' }))
    expect(screen.getByRole('dialog', { name: 'Connect a workspace' })).toBeInTheDocument()
  })

  it('makes a file where asked, shows it in the tree and opens it', async () => {
    const createWorkspaceFile = vi.fn<RepoApi['createWorkspaceFile']>(async (_projectId, path) => path)
    const { vault, listWorkspaceDir } = await setup(attached(), { createWorkspaceFile })
    await userEvent.click(await screen.findByRole('button', { name: 'New file in notes' }))
    await userEvent.type(screen.getByLabelText('Name, in notes'), 'idea.md{Enter}')
    await waitFor(() => expect(vault.workspaces.viewing).toEqual({ projectId: 'p1', path: 'notes/idea.md' }))
    expect(createWorkspaceFile).toHaveBeenCalledExactlyOnceWith('p1', 'notes/idea.md')
    expect(screen.queryByRole('dialog', { name: 'New file' })).toBeNull()
    // The folder it went in is read again, and opened.
    await waitFor(() => expect(listWorkspaceDir).toHaveBeenCalledWith('p1', 'notes'))
    expect(vault.workspaces.tree.isOpen('notes')).toBe(true)
  })

  it("makes a folder, or a folder from a template, in the workspace's own folder from the toolbar", async () => {
    const createWorkspaceDir = vi.fn<RepoApi['createWorkspaceDir']>(async (_projectId, path) => path)
    const { vault } = await setup(attached(), { createWorkspaceDir, listProjectFolderTemplates: async () => [] })
    const toolbar = await screen.findByRole('toolbar', { name: 'Workspace actions' })
    await userEvent.click(within(toolbar).getByRole('button', { name: 'New folder' }))
    await userEvent.type(screen.getByLabelText("Name, in the workspace's folder"), 'drafts{Enter}')
    await waitFor(() => expect(createWorkspaceDir).toHaveBeenCalledExactlyOnceWith('p1', 'drafts'))
    expect(vault.workspaces.viewing).toBeNull()
    await userEvent.click(within(toolbar).getByRole('button', { name: 'New from template' }))
    expect(screen.getByRole('dialog', { name: 'New from template' })).toBeInTheDocument()
  })

  it('disconnects the workspace only once the user is sure, and says the files stay', async () => {
    const deleteWorkspace = vi.fn<RepoApi['deleteWorkspace']>(async () => undefined)
    const { stored } = await setup(attached(), { deleteWorkspace })
    await userEvent.click(await screen.findByRole('button', { name: 'Disconnect' }))
    expect(confirmState.pending?.title).toBe('Disconnect the workspace of BRUV?')
    expect(confirmState.pending?.message).toMatch(/every file in it stay exactly as they are/)
    stored({ attached: false })
    confirmState.answer(true)
    await waitFor(() => expect(deleteWorkspace).toHaveBeenCalledExactlyOnceWith('p1'))
    expect(await screen.findByText('This project has no workspace.')).toBeInTheDocument()
  })

  it('rebuilds the index from the toolbar', async () => {
    const updateWorkspaceIndex = vi.fn<RepoApi['updateWorkspaceIndex']>()
    await setup(attached(), { updateWorkspaceIndex })
    await userEvent.click(await screen.findByRole('button', { name: 'Rebuild the index' }))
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
