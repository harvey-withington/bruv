import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Workspace } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { toasts } from '../../lib/toast.svelte'
import { attached, publishReport, workspace, workspaceVault } from '../../lib/workspace/fixtures'
import WorkspacePublishing from './WorkspacePublishing.svelte'

const messages = () => toasts.items.map((toast) => toast.message)

async function setup(patch: Partial<Workspace> = {}) {
  const updateWorkspace = vi.fn(async () => workspace(patch))
  const { vault } = await workspaceVault(attached(patch), { updateWorkspace, getWorkspacePublishReport: async () => publishReport() })
  render(WorkspacePublishing, { vault, workspace: workspace(patch), name: 'Song Alpha' })
  return { updateWorkspace }
}

beforeEach(() => {
  toasts.items = []
  confirmState.answer(false)
})

describe('WorkspacePublishing', () => {
  it('offers to publish a workspace that is not, after showing what that involves', async () => {
    const { updateWorkspace } = await setup()
    expect(screen.getByText(/^Publishing makes the folder a git repository/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Publish…' }))
    expect(screen.getByRole('dialog', { name: 'Publish the workspace' })).toBeInTheDocument()
    expect(updateWorkspace).not.toHaveBeenCalled()
  })

  it('says the folder is being prepared, and can start that again', async () => {
    const { updateWorkspace } = await setup({ git_serve: 'initializing' })
    expect(screen.getByRole('status')).toHaveTextContent(/^Preparing the workspace on .*…$/)
    await userEvent.click(screen.getByRole('button', { name: 'Taking too long? Start it again' }))
    expect(updateWorkspace).toHaveBeenCalledExactlyOnceWith('p1', { published: true })
  })

  it('gives the address and the command to clone a published workspace with', async () => {
    const writeText = vi.fn(async () => undefined)
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    await setup({ git_serve: 'ready', default_branch: 'main' })
    expect(screen.getByText('Published, on main.')).toBeInTheDocument()
    expect(screen.getByText('/repos/r1/workspaces/w1/git/')).toBeInTheDocument()
    await fireEvent.click(screen.getByRole('button', { name: 'Copy the command' }))
    expect(writeText).toHaveBeenCalledExactlyOnceWith('git -c http.extraHeader="Authorization: Bearer <token>" clone /repos/r1/workspaces/w1/git/')
    await waitFor(() => expect(messages()).toEqual(['Copied']))
    // The token is the user's to put in: it is never written for them.
    expect(screen.getByText(/^Put a device's token in place of <token>/)).toBeInTheDocument()
  })

  it('says so when the clipboard refuses', async () => {
    Object.defineProperty(navigator, 'clipboard', { value: { writeText: async () => Promise.reject(new Error('not allowed')) }, configurable: true })
    await setup({ git_serve: 'ready' })
    await fireEvent.click(screen.getByRole('button', { name: 'Copy the address' }))
    await waitFor(() => expect(messages()).toEqual(["Couldn't copy: not allowed"]))
  })

  it('stops publishing only once the user is sure', async () => {
    const { updateWorkspace } = await setup({ git_serve: 'ready' })
    await userEvent.click(screen.getByRole('button', { name: 'Stop publishing this workspace' }))
    expect(confirmState.pending?.message).toMatch(/^Stop publishing this workspace from .*\? Existing copies stay on disk but can no longer sync\. Nothing is deleted\.$/)
    confirmState.answer(false)
    await Promise.resolve()
    expect(updateWorkspace).not.toHaveBeenCalled()
    await userEvent.click(screen.getByRole('button', { name: 'Stop publishing this workspace' }))
    confirmState.answer(true)
    await waitFor(() => expect(updateWorkspace).toHaveBeenCalledExactlyOnceWith('p1', { published: false }))
  })

  it('says why publishing stopped, and offers to try again', async () => {
    await setup({ git_serve: 'error', git_serve_error: 'git exited with 128' })
    expect(screen.getByRole('alert')).toHaveTextContent('git exited with 128')
    expect(screen.getByRole('button', { name: 'Try again…' })).toBeInTheDocument()
  })

  it("has this computer's copy below, which only the desktop app using another server can make", async () => {
    await setup()
    expect(screen.getByRole('region', { name: 'This device' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Clone to this device' })).toBeDisabled()
    expect(screen.getByText(/^Only in the desktop app, when it uses another BRUV Server/)).toBeInTheDocument()
  })
})
