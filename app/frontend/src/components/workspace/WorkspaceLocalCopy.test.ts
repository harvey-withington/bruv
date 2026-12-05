import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ShellApi, Workspace, WorkspaceCheckout } from '../../lib/api/contract.gen'
import { mockBackend } from '../../lib/api/mock'
import { confirmState } from '../../lib/confirm.svelte'
import { session } from '../../lib/session.svelte'
import { desktopSession, elsewhere } from '../../lib/thisComputer.fixtures'
import { toasts } from '../../lib/toast.svelte'
import { checkout, workspace } from '../../lib/workspace/fixtures'
import WorkspaceLocalCopy from './WorkspaceLocalCopy.svelte'

const published: Partial<Workspace> = { git_serve: 'ready', default_branch: 'main' }
const mine = (patch: Partial<WorkspaceCheckout> = {}) => checkout({ has_copy: true, local_path: 'D:/copies/song-alpha', branch: 'main', ...patch })
const messages = () => toasts.items.map((toast) => toast.message)
const clone = () => screen.getByRole('button', { name: 'Clone to this device' })

/** The desktop app using another server, whose shell answers with `info`. */
async function remote(info: WorkspaceCheckout = checkout(), shell: Partial<ShellApi> = {}, patch: Partial<Workspace> = published) {
  const getWorkspaceCheckout = vi.fn(async () => info)
  await desktopSession({ getWorkspaceCheckout, ...shell }, elsewhere)
  render(WorkspaceLocalCopy, { repoId: 'r1', workspace: workspace(patch), name: 'Song Alpha' })
  await waitFor(() => expect(getWorkspaceCheckout).toHaveBeenCalled())
  return { getWorkspaceCheckout }
}

beforeEach(() => {
  session.close()
  toasts.items = []
  confirmState.answer(false)
})

describe('WorkspaceLocalCopy', () => {
  it('in a browser keeps Clone visible, off, and says it is for the desktop app', async () => {
    await session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [] } }))
    render(WorkspaceLocalCopy, { repoId: 'r1', workspace: workspace(published), name: 'Song Alpha' })
    expect(clone()).toBeDisabled()
    expect(screen.getByText(/^Only in the desktop app, when it uses another BRUV Server/)).toBeInTheDocument()
  })

  it('in the desktop app using its own server says the files are already here, and asks the shell nothing', async () => {
    const getWorkspaceCheckout = vi.fn(async () => checkout())
    await desktopSession({ getWorkspaceCheckout })
    render(WorkspaceLocalCopy, { repoId: 'r1', workspace: workspace(published), name: 'Song Alpha' })
    expect(clone()).toBeDisabled()
    expect(screen.getByText(/^The files are already on this computer/)).toBeInTheDocument()
    expect(getWorkspaceCheckout).not.toHaveBeenCalled()
  })

  it('cannot clone a workspace that is not published, and says to publish it', async () => {
    await remote(checkout(), {}, {})
    expect(clone()).toBeDisabled()
    expect(screen.getByText('Publish the workspace first: a copy is cloned from the server that holds the files.')).toBeInTheDocument()
  })

  it('cannot clone without git, and says so', async () => {
    await remote(checkout({ git_available: false }))
    expect(await screen.findByText(/^git isn't installed on this computer/)).toBeInTheDocument()
    expect(clone()).toBeDisabled()
  })

  it('clones a published workspace into the usual folder, named after the project', async () => {
    const createWorkspaceCheckout = vi.fn(async () => checkout({ status: 'cloning', progress: 'Receiving objects:  45% (9/20)' }))
    await remote(checkout(), { createWorkspaceCheckout })
    expect(screen.getByText(/^The files are on Home\. Clone a copy/)).toBeInTheDocument()
    await userEvent.click(clone())
    expect(createWorkspaceCheckout).toHaveBeenCalledExactlyOnceWith({ repo_id: 'r1', workspace_id: 'w1', name: 'Song Alpha', parent: '' })
    expect(await screen.findByRole('status')).toHaveTextContent('Copying the workspace to this computer…')
    expect(screen.getByText('Receiving objects: 45% (9/20)')).toBeInTheDocument()
  })

  it("clones into a folder chosen in the system's dialog; closing the dialog clones nothing", async () => {
    const createWorkspaceCheckout = vi.fn(async () => checkout({ status: 'cloning' }))
    const getFolderChoice = vi.fn<ShellApi['getFolderChoice']>(async () => '')
    await remote(checkout(), { createWorkspaceCheckout, getFolderChoice })
    await userEvent.click(screen.getByRole('button', { name: 'Choose folder…' }))
    expect(getFolderChoice).toHaveBeenCalledExactlyOnceWith('Where should the copy go?')
    expect(createWorkspaceCheckout).not.toHaveBeenCalled()

    getFolderChoice.mockResolvedValue('D:/Work')
    await userEvent.click(screen.getByRole('button', { name: 'Choose folder…' }))
    await waitFor(() => expect(createWorkspaceCheckout).toHaveBeenCalledExactlyOnceWith({ repo_id: 'r1', workspace_id: 'w1', name: 'Song Alpha', parent: 'D:/Work' }))
  })

  it('follows a clone until it ends, then shows the copy', async () => {
    const getWorkspaceCheckout = vi.fn<ShellApi['getWorkspaceCheckout']>(async () => checkout({ status: 'cloning' }))
    await desktopSession({ getWorkspaceCheckout }, elsewhere)
    render(WorkspaceLocalCopy, { repoId: 'r1', workspace: workspace(published), name: 'Song Alpha' })
    expect(await screen.findByRole('status')).toBeInTheDocument()
    getWorkspaceCheckout.mockResolvedValue(mine())
    expect(await screen.findByText('D:/copies/song-alpha', {}, { timeout: 3000 })).toBeInTheDocument()
    expect(screen.queryByRole('status')).toBeNull()
  })

  it('says why a clone failed, and tries again', async () => {
    const createWorkspaceCheckout = vi.fn(async () => checkout({ status: 'cloning' }))
    await remote(checkout({ status: 'error', error: "repository 'http://ripped:9870/' not found" }), { createWorkspaceCheckout })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't copy the workspace: repository 'http://ripped:9870/' not found")
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(createWorkspaceCheckout).toHaveBeenCalledTimes(1)
  })

  it('shows where the copy is and how it stands against the server', async () => {
    await remote(mine({ dirty: true, ahead: 2 }))
    expect(await screen.findByText('D:/copies/song-alpha')).toBeInTheDocument()
    expect(screen.getByText('main')).toBeInTheDocument()
    expect(screen.getByText('uncommitted changes')).toBeInTheDocument()
    expect(screen.getByText('2 to send')).toBeInTheDocument()
    expect(screen.queryByText('in sync')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Merge' })).toBeNull()
  })

  it('says a clean copy with nothing to move is in sync', async () => {
    await remote(mine())
    expect(await screen.findByText('in sync')).toBeInTheDocument()
  })

  it('gets, sends and opens', async () => {
    const applyWorkspaceCheckoutPull = vi.fn(async () => ({ status: 'ok', detail: '' }))
    const applyWorkspaceCheckoutPush = vi.fn(async () => ({ status: 'up_to_date', detail: '' }))
    const applyWorkspaceCheckoutOpen = vi.fn(async () => {})
    await remote(mine({ behind: 1 }), { applyWorkspaceCheckoutPull, applyWorkspaceCheckoutPush, applyWorkspaceCheckoutOpen })
    expect(await screen.findByText('1 to get')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Get changes' }))
    await waitFor(() => expect(messages()).toEqual(['Got the latest from Home']))
    await userEvent.click(screen.getByRole('button', { name: 'Send changes' }))
    await waitFor(() => expect(messages()).toEqual(['Got the latest from Home', 'Already up to date']))
    await userEvent.click(screen.getByRole('button', { name: 'Open copy' }))
    expect(applyWorkspaceCheckoutOpen).toHaveBeenCalledExactlyOnceWith('r1', 'w1', '')
  })

  it('when both sides have changed, says so and offers to merge', async () => {
    const applyWorkspaceCheckoutMerge = vi.fn(async () => ({ status: 'conflict', detail: 'notes.md' }))
    await remote(mine({ ahead: 1, behind: 1, diverged: true }), { applyWorkspaceCheckoutMerge })
    expect(await screen.findByRole('alert')).toHaveTextContent('This copy and Home have both changed. Merge them before getting or sending.')
    await userEvent.click(screen.getByRole('button', { name: 'Merge' }))
    expect(applyWorkspaceCheckoutMerge).toHaveBeenCalledExactlyOnceWith('r1', 'w1')
    await waitFor(() => expect(messages()).toEqual(['These files changed on both sides and need merging by hand: notes.md. The copy was left as it was.']))
  })

  it('forgets the copy only once that is confirmed, and says the folder stays', async () => {
    const deleteWorkspaceCheckout = vi.fn(async () => {})
    await remote(mine(), { deleteWorkspaceCheckout })
    await userEvent.click(await screen.findByRole('button', { name: 'Forget' }))
    await waitFor(() => expect(confirmState.pending).toMatchObject({ title: 'Forget this copy?', confirmLabel: 'Forget' }))
    expect(confirmState.pending?.message).toBe('BRUV stops tracking the copy at D:/copies/song-alpha. The folder and everything in it stay where they are.')
    confirmState.answer(false)
    expect(deleteWorkspaceCheckout).not.toHaveBeenCalled()

    await userEvent.click(screen.getByRole('button', { name: 'Forget' }))
    await waitFor(() => expect(confirmState.pending).not.toBeNull())
    confirmState.answer(true)
    await waitFor(() => expect(deleteWorkspaceCheckout).toHaveBeenCalledExactlyOnceWith('r1', 'w1'))
  })

  it('keeps showing a copy of a workspace that is no longer published', async () => {
    await remote(mine(), {}, {})
    expect(await screen.findByText('D:/copies/song-alpha')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Open copy' })).toBeEnabled()
  })
})
