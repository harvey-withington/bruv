import { waitFor } from '@testing-library/svelte'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { toasts } from '../toast.svelte'
import { attached, workspace, workspaceVault } from './fixtures'

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
  localStorage.clear()
})

describe('Workspaces', () => {
  it("shows a project's workspace, and that a project has none", async () => {
    const { workspaces, stored } = await workspaceVault()
    expect([workspaces.loadState, workspaces.workspace?.id]).toEqual(['ready', 'w1'])
    stored({ attached: false })
    await workspaces.show('p2')
    expect([workspaces.loadState, workspaces.current?.attached, workspaces.workspace]).toEqual(['ready', false, null])
  })

  it('says why a workspace could not be read, and reads it again on retry', async () => {
    const getWorkspace = vi.fn().mockRejectedValueOnce(new Error('offline')).mockResolvedValue(attached())
    const { workspaces } = await workspaceVault(attached(), { getWorkspace })
    expect([workspaces.loadState, workspaces.error]).toEqual(['error', 'offline'])
    await workspaces.retry()
    expect(workspaces.loadState).toBe('ready')
  })

  it('reads the workspace and the folders on show again when the feed says it changed', async () => {
    const { workspaces, backend, getWorkspace, listWorkspaceDir, stored } = await workspaceVault()
    await workspaces.tree.ensure('')
    stored(attached({ git_serve: 'ready' }))
    backend.feed.emit('workspace.changed', { project_id: 'other' })
    expect(getWorkspace).toHaveBeenCalledTimes(1)
    backend.feed.emit('workspace.changed', { project_id: 'p1' })
    await waitFor(() => expect(workspaces.workspace?.git_serve).toBe('ready'))
    expect(listWorkspaceDir).toHaveBeenCalledTimes(2)
    expect([workspaces.revision('p1'), workspaces.revision('other'), workspaces.revision('p9')]).toEqual([1, 1, 0])
  })

  it('counts changes to the folder templates', async () => {
    const { workspaces, backend } = await workspaceVault()
    backend.feed.emit('foldertemplates.changed', {})
    expect(workspaces.templatesRevision).toBe(1)
  })

  it('disconnects the workspace on show', async () => {
    const deleteWorkspace = vi.fn(async () => undefined)
    const { workspaces, stored } = await workspaceVault(attached(), { deleteWorkspace })
    stored({ attached: false })
    expect(await workspaces.detach()).toBe(true)
    expect(deleteWorkspace).toHaveBeenCalledExactlyOnceWith('p1')
    expect(workspaces.current?.attached).toBe(false)
  })

  it('shows a change that could not be made as a toast', async () => {
    const { workspaces } = await workspaceVault(attached(), {
      deleteWorkspace: async () => Promise.reject(new Error('locked')),
      updateWorkspace: async () => Promise.reject(new Error('read-only')),
      updateWorkspaceIndex: async () => Promise.reject(new Error('gone')),
    })
    expect(await workspaces.detach()).toBe(false)
    expect(await workspaces.update({ launch_command: 'code .' })).toBe(false)
    await workspaces.reindex()
    expect(messages()).toEqual(["Couldn't disconnect the workspace: locked", "Couldn't save the workspace's settings: read-only", "Couldn't rebuild the index: gone"])
    expect(workspaces.reindexing).toBe(false)
  })

  it('takes the workspace as changed from the server', async () => {
    const updateWorkspace = vi.fn(async () => workspace({ launch_command: 'code .' }))
    const { workspaces } = await workspaceVault(attached(), { updateWorkspace })
    expect(await workspaces.update({ launch_command: 'code .' })).toBe(true)
    expect(updateWorkspace).toHaveBeenCalledExactlyOnceWith('p1', { launch_command: 'code .' })
    expect(workspaces.workspace?.launch_command).toBe('code .')
  })

  it("connects a folder and shows it; a refusal is the caller's to show", async () => {
    const createWorkspace = vi.fn(async () => workspace())
    const { workspaces, stored } = await workspaceVault({ attached: false }, { createWorkspace })
    stored(attached())
    await workspaces.attach('p1', 'D:/work/song')
    expect(createWorkspace).toHaveBeenCalledExactlyOnceWith('p1', 'D:/work/song')
    expect(workspaces.current?.attached).toBe(true)

    const refusing = await workspaceVault({ attached: false }, { createWorkspace: async () => Promise.reject(new Error('RIPPED has no folder at D:/nope')) })
    await expect(refusing.workspaces.attach('p1', 'D:/nope')).rejects.toThrow('RIPPED has no folder at D:/nope')
    expect(messages()).toEqual([])
  })

  it('makes a file or a folder by kind', async () => {
    const createWorkspaceFile = vi.fn(async (_id: string, path: string) => path)
    const createWorkspaceDir = vi.fn(async (_id: string, path: string) => path)
    const { workspaces } = await workspaceVault(attached(), { createWorkspaceFile, createWorkspaceDir })
    expect(await workspaces.createEntry('p1', 'file', 'a/b.md')).toBe('a/b.md')
    expect(await workspaces.createEntry('p1', 'folder', 'a/c')).toBe('a/c')
    expect([createWorkspaceFile.mock.calls, createWorkspaceDir.mock.calls]).toEqual([[['p1', 'a/b.md']], [['p1', 'a/c']]])
  })

  it('finds the project of a workspace once, until a workspace changes', async () => {
    const getWorkspaceLocation = vi.fn(async (id: string) => (id === 'w1' ? { project_id: 'p1', workspace: workspace() } : Promise.reject(new Error('no workspace'))))
    const { workspaces, backend } = await workspaceVault(attached(), { getWorkspaceLocation })
    expect((await workspaces.locate('w1'))?.project_id).toBe('p1')
    expect(await workspaces.locate('w1')).not.toBeNull()
    expect(await workspaces.locate('gone')).toBeNull()
    expect(getWorkspaceLocation).toHaveBeenCalledTimes(2)
    backend.feed.emit('workspace.changed', { project_id: 'p1' })
    await workspaces.locate('w1')
    expect(getWorkspaceLocation).toHaveBeenCalledTimes(3)
  })

  it('reads and saves a file with the hash it was read with', async () => {
    const updateWorkspaceFile = vi.fn(async () => ({ diverged: false, stamp: { hash: 'h2', size: 3 } }))
    const { workspaces } = await workspaceVault(attached(), { getWorkspaceFile: async () => ({ content: 'one', stamp: { hash: 'h1', size: 3 } }), updateWorkspaceFile })
    const source = workspaces.document({ projectId: 'p1', path: 'notes/today.md' })
    expect((await source.open()).content).toBe('one')
    await source.save('two', 'h1')
    expect(updateWorkspaceFile).toHaveBeenCalledExactlyOnceWith('p1', 'notes/today.md', 'two', 'h1')
  })

  it('gives the address a published workspace is cloned from', async () => {
    const { workspaces } = await workspaceVault()
    expect(workspaces.cloneUrl(workspace())).toBe('/repos/r1/workspaces/w1/git/')
  })

  it("lists the vault's templates, or those a project can use", async () => {
    const listFolderTemplates = vi.fn(async () => [])
    const listProjectFolderTemplates = vi.fn(async () => [])
    const { workspaces } = await workspaceVault(attached(), { listFolderTemplates, listProjectFolderTemplates })
    await workspaces.templates().refresh()
    await workspaces.templates('p1').refresh()
    expect([listFolderTemplates.mock.calls.length, listProjectFolderTemplates.mock.calls]).toEqual([1, [['p1']]])
  })
})
