import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ShellApi, WorkspaceCheckout, WorkspaceSync } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { toasts } from '../toast.svelte'
import { checkout } from './fixtures'
import { LocalCopy, localCopyOf } from './localCopy.svelte'

const messages = () => toasts.items.map((toast) => toast.message)
const sync = (status: string, detail = ''): WorkspaceSync => ({ status, detail })

function setup(shell: Partial<ShellApi> = {}, info: WorkspaceCheckout = checkout({ has_copy: true, local_path: 'D:/copies/song' })) {
  const getWorkspaceCheckout = vi.fn(async () => info)
  const full = mockBackend({ shell: { getWorkspaceCheckout, ...shell } }).shell
  if (!full) throw new Error('the mock has no shell')
  return { copy: new LocalCopy(full, 'r1', 'w1', 'Home'), getWorkspaceCheckout }
}

beforeEach(() => {
  toasts.items = []
})

describe('LocalCopy', () => {
  it('asks how the copy stands', async () => {
    const { copy, getWorkspaceCheckout } = setup()
    expect(copy.info).toBeNull()
    await copy.refresh()
    expect(getWorkspaceCheckout).toHaveBeenCalledExactlyOnceWith('r1', 'w1')
    expect(copy.info?.local_path).toBe('D:/copies/song')
    expect(copy.cloning).toBe(false)
  })

  it('says why the copy could not be checked', async () => {
    const { copy } = setup({ getWorkspaceCheckout: () => Promise.reject(new Error('the file is broken')) })
    await copy.refresh()
    expect(messages()).toEqual(["Couldn't check this device's copy: the file is broken"])
  })

  it('starts a clone named after the project, in the usual folder or a chosen one', async () => {
    const createWorkspaceCheckout = vi.fn(async () => checkout({ status: 'cloning' }))
    const { copy } = setup({ createWorkspaceCheckout })
    await copy.clone('Song Alpha')
    expect(createWorkspaceCheckout).toHaveBeenLastCalledWith({ repo_id: 'r1', workspace_id: 'w1', name: 'Song Alpha', parent: '' })
    expect(copy.cloning).toBe(true)
    await copy.clone('Song Alpha', 'D:/Work')
    expect(createWorkspaceCheckout).toHaveBeenLastCalledWith({ repo_id: 'r1', workspace_id: 'w1', name: 'Song Alpha', parent: 'D:/Work' })
  })

  it('says why a clone could not start', async () => {
    const { copy } = setup({ createWorkspaceCheckout: () => Promise.reject(new Error("git isn't installed on this computer")) })
    await copy.clone('Song')
    expect(messages()).toEqual(["Couldn't copy the workspace: git isn't installed on this computer"])
    expect(copy.busy).toBe(false)
  })

  it.each([
    ['pull', 'ok', 'Got the latest from Home'],
    ['push', 'ok', 'Changes sent to Home'],
    ['merge', 'ok', "Merged — send your changes to Home when you're ready"],
    ['pull', 'up_to_date', 'Already up to date'],
    ['push', 'diverged', 'This copy and Home have both changed — merge them first.'],
    ['push', 'server_dirty', "Home has edits in the folder that aren't committed, so it won't accept changes yet. Nothing was lost."],
  ] as const)('after a %s that ended %s, says so in its own words and looks at the copy again', async (kind, status, message) => {
    const run = vi.fn(async () => sync(status))
    const { copy, getWorkspaceCheckout } = setup({ applyWorkspaceCheckoutPull: run, applyWorkspaceCheckoutPush: run, applyWorkspaceCheckoutMerge: run })
    await copy[kind]()
    expect(run).toHaveBeenCalledExactlyOnceWith('r1', 'w1')
    expect(messages()).toEqual([message])
    expect(getWorkspaceCheckout).toHaveBeenCalledTimes(1)
  })

  it('names the files a merge could not reconcile', async () => {
    const { copy } = setup({ applyWorkspaceCheckoutMerge: async () => sync('conflict', 'notes.md\ndocs/plan.md') })
    await copy.merge()
    expect(messages()).toEqual(['These files changed on both sides and need merging by hand: notes.md, docs/plan.md. The copy was left as it was.'])
  })

  it("says git's reason when a send fails outright", async () => {
    const { copy } = setup({ applyWorkspaceCheckoutPush: () => Promise.reject(new Error('git push: The requested URL returned error: 401')) })
    await copy.push()
    expect(messages()).toEqual(["Couldn't send changes: git push: The requested URL returned error: 401"])
    expect(copy.busy).toBe(false)
  })

  it('does one thing at a time', async () => {
    let finish: (result: WorkspaceSync) => void = () => {}
    const applyWorkspaceCheckoutPull = vi.fn(() => new Promise<WorkspaceSync>((resolve) => (finish = resolve)))
    const applyWorkspaceCheckoutPush = vi.fn(async () => sync('ok'))
    const { copy } = setup({ applyWorkspaceCheckoutPull, applyWorkspaceCheckoutPush })
    const pulling = copy.pull()
    expect(copy.busy).toBe(true)
    await copy.push()
    expect(applyWorkspaceCheckoutPush).not.toHaveBeenCalled()
    finish(sync('ok'))
    await pulling
    expect(copy.busy).toBe(false)
  })

  it("opens the copy's folder, and says why it could not", async () => {
    const applyWorkspaceCheckoutOpen = vi.fn<ShellApi['applyWorkspaceCheckoutOpen']>(async () => {})
    const { copy } = setup({ applyWorkspaceCheckoutOpen })
    await copy.open()
    expect(applyWorkspaceCheckoutOpen).toHaveBeenCalledExactlyOnceWith('r1', 'w1', '')
    applyWorkspaceCheckoutOpen.mockRejectedValueOnce(new Error('this computer has no copy of that workspace'))
    await copy.open()
    expect(messages()).toEqual(["Couldn't open the copy: this computer has no copy of that workspace"])
  })

  it('opens and shows a file of the copy, and says why it could not', async () => {
    const applyWorkspaceCheckoutOpen = vi.fn<ShellApi['applyWorkspaceCheckoutOpen']>(async () => {})
    const applyWorkspaceCheckoutReveal = vi.fn<ShellApi['applyWorkspaceCheckoutReveal']>(async () => {})
    const { copy } = setup({ applyWorkspaceCheckoutOpen, applyWorkspaceCheckoutReveal })
    await copy.open('notes/a.md')
    await copy.reveal('notes/a.md')
    expect(applyWorkspaceCheckoutOpen).toHaveBeenCalledExactlyOnceWith('r1', 'w1', 'notes/a.md')
    expect(applyWorkspaceCheckoutReveal).toHaveBeenCalledExactlyOnceWith('r1', 'w1', 'notes/a.md')
    applyWorkspaceCheckoutReveal.mockRejectedValueOnce(new Error("notes/a.md isn't in this computer's copy: get the server's changes first"))
    await copy.reveal('notes/a.md')
    expect(messages()).toEqual(["Couldn't show that in the copy's folder: notes/a.md isn't in this computer's copy: get the server's changes first"])
  })

  it('is one store for a workspace through a shell, however many ask for it', () => {
    const shell = mockBackend({ shell: {} }).shell
    if (!shell) throw new Error('the mock has no shell')
    expect(localCopyOf(shell, 'r1', 'w1', 'Home')).toBe(localCopyOf(shell, 'r1', 'w1', 'Home'))
    expect(localCopyOf(shell, 'r1', 'w2', 'Home')).not.toBe(localCopyOf(shell, 'r1', 'w1', 'Home'))
  })

  it('forgets the copy, then looks again', async () => {
    const deleteWorkspaceCheckout = vi.fn(async () => {})
    const { copy, getWorkspaceCheckout } = setup({ deleteWorkspaceCheckout })
    await copy.forget()
    expect(deleteWorkspaceCheckout).toHaveBeenCalledExactlyOnceWith('r1', 'w1')
    expect(getWorkspaceCheckout).toHaveBeenCalledTimes(1)
  })
})
