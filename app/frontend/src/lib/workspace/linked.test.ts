import { describe, expect, it, vi } from 'vitest'
import type { RepoApi } from '../api/contract.gen'
import type { FileEntry } from './entries'
import { attached, workspace, workspaceVault } from './fixtures'
import { LinkedWorkspaces } from './linked.svelte'

const entry = (path: string, workspaceId = 'w1'): FileEntry => ({ id: `e-${path}`, workspace_id: workspaceId, path })
const here: RepoApi['getWorkspaceLocation'] = async () => ({ project_id: 'p1', workspace: workspace() })

async function setup(repo: Partial<RepoApi> = {}, current = attached()) {
  const made = await workspaceVault(current, { getWorkspaceLocation: here, ...repo })
  return { ...made, linked: new LinkedWorkspaces(made.workspaces) }
}

describe('LinkedWorkspaces', () => {
  it('finds the project a workspace belongs to and says which entries are still there', async () => {
    const { linked, listWorkspaceDir } = await setup()
    const readme = entry('README.md')
    const entries = [readme, entry('notes/today.md'), entry('notes/lost.md')]
    expect(linked.presence(readme)).toBe('unknown')
    await linked.ensure(entries)
    expect(linked.ready('w1')?.projectId).toBe('p1')
    expect(entries.map((each) => linked.presence(each))).toEqual(['present', 'present', 'missing'])
    // Each folder is read once, however many entries are in it.
    expect(listWorkspaceDir).toHaveBeenCalledTimes(2)
    expect(linked.projectIds).toEqual(['p1'])
  })

  it('never calls an entry missing when its folder could not be read', async () => {
    const { linked } = await setup()
    const lost = entry('archive/old.md')
    await linked.ensure([lost])
    expect(linked.presence(lost)).toBe('unknown')
  })

  it('tells a workspace that is no longer connected from one not yet found', async () => {
    const { linked } = await setup({ getWorkspaceLocation: async () => Promise.reject(new Error('not found')) })
    expect(linked.gone).toEqual([])
    await linked.ensure([entry('README.md', 'w9')])
    expect(linked.gone).toEqual(['w9'])
    expect(linked.presence(entry('README.md', 'w9'))).toBe('unknown')
  })

  it('reads the folders again when asked, and sees what has gone', async () => {
    const disk = { '': [{ path: 'README.md' }] }
    const made = await workspaceVault(attached(), { getWorkspaceLocation: here }, disk)
    const linked = new LinkedWorkspaces(made.workspaces)
    const readme = entry('README.md')
    await linked.ensure([readme])
    expect(linked.presence(readme)).toBe('present')
    disk[''] = []
    await linked.refresh()
    expect(linked.presence(readme)).toBe('missing')
  })

  it('adds from the workspace the entries already use', async () => {
    const { linked, getWorkspace } = await setup()
    const entries = [entry('README.md')]
    await linked.ensure(entries)
    getWorkspace.mockClear()
    expect((await linked.target(entries, ['p1']))?.workspaceId).toBe('w1')
    expect(getWorkspace).not.toHaveBeenCalled()
  })

  it("adds from the first of the card's projects that has a workspace, and from none when none has", async () => {
    const getWorkspace = vi.fn<RepoApi['getWorkspace']>(async (projectId) => (projectId === 'p2' ? attached({ id: 'w2', project_id: 'p2' }) : { attached: false }))
    const { linked } = await setup({ getWorkspace })
    const found = await linked.target([], ['p1', 'p2', 'p2'])
    expect(found).toMatchObject({ workspaceId: 'w2', projectId: 'p2' })
    expect(linked.ready('w2')?.tree).toBe(found?.tree)
    expect(await linked.target([], ['p1'])).toBeNull()
  })
})
