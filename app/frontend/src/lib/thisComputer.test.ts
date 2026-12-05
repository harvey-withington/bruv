import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend } from './api/mock'
import { session } from './session.svelte'
import { desktopSession, elsewhere } from './thisComputer.fixtures'
import { thisComputer } from './thisComputer.svelte'
import { toasts } from './toast.svelte'

const place = { repoId: 'r1', projectId: 'p1', path: 'notes/today.md' }
const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  session.close()
  toasts.items = []
})

describe('thisComputer', () => {
  it('is available only in the desktop app', async () => {
    expect(thisComputer.available).toBe(false)
    await session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [] } }))
    expect(thisComputer.available).toBe(false)
    await desktopSession()
    expect(thisComputer.available).toBe(true)
  })

  it("is local only while the desktop app uses its own server: another server's files are not on this computer", async () => {
    expect(thisComputer.local).toBe(false)
    await desktopSession()
    expect(thisComputer.local).toBe(true)
    await desktopSession({}, elsewhere)
    expect(thisComputer.available).toBe(true)
    expect(thisComputer.local).toBe(false)
    expect(session.serverName).toBe('Home')
    expect(session.serverUrl).toBe('http://ripped:9870')
  })

  it('opens, reveals and launches through the shell', async () => {
    const applyWorkspaceOpen = vi.fn(async () => {})
    const applyWorkspaceReveal = vi.fn(async () => {})
    const applyWorkspaceLaunch = vi.fn(async () => {})
    const applyDataFolderOpen = vi.fn(async () => {})
    await desktopSession({ applyWorkspaceOpen, applyWorkspaceReveal, applyWorkspaceLaunch, applyDataFolderOpen })

    expect(await thisComputer.open(place)).toBe(true)
    expect(applyWorkspaceOpen).toHaveBeenCalledExactlyOnceWith('r1', 'p1', 'notes/today.md')
    expect(await thisComputer.reveal(place)).toBe(true)
    expect(applyWorkspaceReveal).toHaveBeenCalledExactlyOnceWith('r1', 'p1', 'notes/today.md')
    expect(await thisComputer.launch('r1', 'p1')).toBe(true)
    expect(applyWorkspaceLaunch).toHaveBeenCalledExactlyOnceWith('r1', 'p1')
    expect(await thisComputer.openDataFolder()).toBe(true)
    expect(applyDataFolderOpen).toHaveBeenCalledTimes(1)
    expect(messages()).toEqual([])
  })

  it('says what it could not do', async () => {
    const refuse = () => Promise.reject(new Error('today.md is not in the workspace any more'))
    await desktopSession({ applyWorkspaceOpen: refuse, applyWorkspaceReveal: refuse, applyWorkspaceLaunch: refuse })
    expect(await thisComputer.open(place)).toBe(false)
    expect(await thisComputer.reveal(place)).toBe(false)
    expect(await thisComputer.launch('r1', 'p1')).toBe(false)
    expect(messages()).toEqual([
      "Couldn't open that: today.md is not in the workspace any more",
      "Couldn't show that in its folder: today.md is not in the workspace any more",
      "Couldn't launch the workspace: today.md is not in the workspace any more",
    ])
  })

  it('asks for a folder, and answers null when none was chosen', async () => {
    const getFolderChoice = vi.fn(async () => 'D:/Vaults/Home')
    await desktopSession({ getFolderChoice })
    expect(await thisComputer.chooseFolder('Folder')).toBe('D:/Vaults/Home')
    expect(getFolderChoice).toHaveBeenCalledExactlyOnceWith('Folder')

    getFolderChoice.mockResolvedValueOnce('')
    expect(await thisComputer.chooseFolder('Folder')).toBeNull()
    expect(messages()).toEqual([])

    getFolderChoice.mockRejectedValueOnce(new Error('no dialog'))
    expect(await thisComputer.chooseFolder('Folder')).toBeNull()
    expect(messages()).toEqual(["Couldn't ask for a folder: no dialog"])
  })

  it('checks for updates, and has nothing to ask in a browser', async () => {
    expect(await thisComputer.checkForUpdates()).toBeNull()
    await desktopSession({ getUpdateCheck: async () => ({ status: 'up_to_date', current_version: '2.0.0' }) })
    expect(await thisComputer.checkForUpdates()).toEqual({ status: 'up_to_date', current_version: '2.0.0' })
  })
})
