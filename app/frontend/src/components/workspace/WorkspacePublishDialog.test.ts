import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { WorkspacePublishReport } from '../../lib/api/contract.gen'
import { attached, publishReport, workspace, workspaceVault } from '../../lib/workspace/fixtures'
import WorkspacePublishDialog from './WorkspacePublishDialog.svelte'

async function setup(report: Partial<WorkspacePublishReport> | Error = {}) {
  const getWorkspacePublishReport = vi.fn(async () => (report instanceof Error ? Promise.reject(report) : publishReport(report)))
  const updateWorkspace = vi.fn(async () => workspace({ git_serve: 'initializing' }))
  const { vault } = await workspaceVault(attached(), { getWorkspacePublishReport, updateWorkspace })
  const onclose = vi.fn()
  render(WorkspacePublishDialog, { vault, projectId: 'p1', onclose })
  const submit = await screen.findByRole('button', { name: 'Publish' })
  return { getWorkspacePublishReport, updateWorkspace, onclose, submit }
}

describe('WorkspacePublishDialog', () => {
  it('says what was found in the folder and what publishing would do', async () => {
    const { submit } = await setup()
    expect(await screen.findByText('D:/work/song')).toBeInTheDocument()
    expect(screen.getByText('git version 2.47.0')).toBeInTheDocument()
    expect(screen.getByText('Not a git repository yet')).toBeInTheDocument()
    expect(screen.getByText('3 files, 2.0 KB')).toBeInTheDocument()
    expect(screen.getByText('None: every file is published')).toBeInTheDocument()
    expect(screen.getByText('Publishing makes this folder a git repository and commits its 3 files (2.0 KB).')).toBeInTheDocument()
    expect(submit).toBeEnabled()
  })

  it('publishes and closes', async () => {
    const { updateWorkspace, onclose, submit } = await setup({ is_repo: true, has_commits: true, branch: 'main', has_gitignore: true })
    expect(await screen.findByText('Yes, on main')).toBeInTheDocument()
    await userEvent.click(submit)
    expect(updateWorkspace).toHaveBeenCalledExactlyOnceWith('p1', { published: true })
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it('keeps Publish visible but off where it cannot be done, under the reason', async () => {
    const { submit } = await setup({ git_available: false, git_version: '' })
    expect(await screen.findByRole('alert')).toHaveTextContent("Git isn't installed on the computer that holds this folder.")
    expect(screen.getByText('Not installed')).toBeInTheDocument()
    expect(submit).toBeDisabled()
  })

  it('says why the folder could not be looked at, and looks again', async () => {
    const { getWorkspacePublishReport, submit } = await setup(new Error('offline'))
    expect(await screen.findByText("Couldn't look at the folder: offline")).toBeInTheDocument()
    expect(submit).toBeDisabled()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(getWorkspacePublishReport).toHaveBeenCalledTimes(2)
  })

  it('stays open when publishing could not start', async () => {
    const { updateWorkspace, onclose, submit } = await setup()
    updateWorkspace.mockRejectedValueOnce(new Error('busy'))
    await screen.findByText('D:/work/song')
    await userEvent.click(submit)
    expect(onclose).not.toHaveBeenCalled()
  })
})
