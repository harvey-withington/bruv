import { beforeEach, describe, expect, it, vi } from 'vitest'
import { session } from '../session.svelte'
import { desktopSession, elsewhere } from '../thisComputer.fixtures'
import { DeviceFiles } from './deviceFiles.svelte'
import { checkout } from './fixtures'

beforeEach(() => session.close())

describe('DeviceFiles', () => {
  it('has nothing to open in a browser, and says the desktop app is needed', () => {
    const files = new DeviceFiles('r1', 'p1', 'w1')
    expect(files.reachable).toBe(false)
    expect(files.why).toBe('Only in the desktop app: the files have to be on this computer.')
  })

  it("opens the workspace's own folder and files in the desktop app using its own server", async () => {
    const applyWorkspaceOpen = vi.fn(async () => {})
    const applyWorkspaceReveal = vi.fn(async () => {})
    const getWorkspaceCheckout = vi.fn(async () => checkout())
    await desktopSession({ applyWorkspaceOpen, applyWorkspaceReveal, getWorkspaceCheckout })
    const files = new DeviceFiles('r1', 'p1', 'w1')
    expect(files.reachable).toBe(true)
    expect(files.why).toBe('')
    await files.open()
    await files.reveal('a.md')
    expect(applyWorkspaceOpen).toHaveBeenCalledExactlyOnceWith('r1', 'p1', '')
    expect(applyWorkspaceReveal).toHaveBeenCalledExactlyOnceWith('r1', 'p1', 'a.md')
    expect(getWorkspaceCheckout).not.toHaveBeenCalled()
  })

  it("uses this computer's copy of a workspace on another server, once there is one", async () => {
    let info = checkout()
    const applyWorkspaceCheckoutOpen = vi.fn(async () => {})
    const applyWorkspaceCheckoutReveal = vi.fn(async () => {})
    await desktopSession({ getWorkspaceCheckout: async () => info, applyWorkspaceCheckoutOpen, applyWorkspaceCheckoutReveal }, elsewhere)
    const files = new DeviceFiles('r1', 'p1', 'w1')
    expect(files.reachable).toBe(false)
    expect(files.why).toBe('The files are on Home. Clone this workspace to this device, under Publish the workspace, to open them here.')

    // Asked again by whatever shows the copy, the same store says it is here.
    info = checkout({ has_copy: true, local_path: 'D:/copies/song' })
    const again = new DeviceFiles('r1', 'p1', 'w1')
    await vi.waitFor(() => expect(files.reachable).toBe(true))
    expect(again.reachable).toBe(true)
    await files.open('a.md')
    await files.reveal('a.md')
    expect(applyWorkspaceCheckoutOpen).toHaveBeenCalledExactlyOnceWith('r1', 'w1', 'a.md')
    expect(applyWorkspaceCheckoutReveal).toHaveBeenCalledExactlyOnceWith('r1', 'w1', 'a.md')
  })

  it('is out of reach while the copy is still being cloned, and for a workspace not known here', async () => {
    await desktopSession({ getWorkspaceCheckout: async () => checkout({ has_copy: true, status: 'cloning' }) }, elsewhere)
    const cloning = new DeviceFiles('r1', 'p1', 'w1')
    await vi.waitFor(() => expect(cloning.why).not.toBe(''))
    expect(cloning.reachable).toBe(false)
    expect(new DeviceFiles('r1', 'p2', null).reachable).toBe(false)
  })
})
