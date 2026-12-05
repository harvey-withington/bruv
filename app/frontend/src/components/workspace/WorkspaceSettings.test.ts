import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Workspace } from '../../lib/api/contract.gen'
import { session } from '../../lib/session.svelte'
import { desktopSession, elsewhere } from '../../lib/thisComputer.fixtures'
import { attached, workspace, workspaceVault } from '../../lib/workspace/fixtures'
import WorkspaceSettings from './WorkspaceSettings.svelte'

async function setup(patch: Partial<Workspace> = {}) {
  const updateWorkspace = vi.fn(async () => workspace(patch))
  const { vault } = await workspaceVault(attached(patch), { updateWorkspace })
  render(WorkspaceSettings, { vault, workspace: workspace(patch) })
  return { updateWorkspace }
}

beforeEach(() => session.close())

describe('WorkspaceSettings', () => {
  it('saves the launch command once it is typed', async () => {
    const { updateWorkspace } = await setup()
    await userEvent.type(screen.getByRole('textbox', { name: 'Launch command' }), 'idea .')
    expect(updateWorkspace).not.toHaveBeenCalled()
    await userEvent.tab()
    expect(updateWorkspace).toHaveBeenCalledExactlyOnceWith('p1', { launch_command: 'idea .' })
  })

  it('offers the usual commands while there is none, the folder kind first', async () => {
    const { updateWorkspace } = await setup({ adapter: 'obsidian-vault' })
    const presets = screen.getByRole('group', { name: 'Common commands' })
    expect([...presets.querySelectorAll('button')].map((button) => button.textContent)).toEqual(['Obsidian', 'VS Code', 'Terminal'])
    await userEvent.click(screen.getByRole('button', { name: 'VS Code' }))
    expect(updateWorkspace).toHaveBeenCalledExactlyOnceWith('p1', { launch_command: 'code .' })
  })

  it('hides the usual commands once one is set', async () => {
    await setup({ launch_command: 'code .' })
    expect(screen.getByRole('textbox', { name: 'Launch command' })).toHaveValue('code .')
    expect(screen.queryByRole('group', { name: 'Common commands' })).toBeNull()
  })

  it('in a browser keeps what only the desktop app can do visible, off, and says why', async () => {
    await setup({ launch_command: 'code .' })
    expect(screen.getByRole('button', { name: 'Open folder' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Launch' })).toBeDisabled()
    expect(screen.getByText('Only in the desktop app using its own vaults: the files have to be on this computer.')).toBeInTheDocument()
  })

  it('keeps them off in the desktop app using another server: the files are on that server', async () => {
    await desktopSession({}, elsewhere)
    await setup({ launch_command: 'code .' })
    expect(screen.getByRole('button', { name: 'Open folder' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Launch' })).toBeDisabled()
    expect(screen.getByText('Only in the desktop app using its own vaults: the files have to be on this computer.')).toBeInTheDocument()
  })

  it('in the desktop app opens the folder and runs the launch command', async () => {
    const applyWorkspaceOpen = vi.fn(async () => {})
    const applyWorkspaceLaunch = vi.fn(async () => {})
    await desktopSession({ applyWorkspaceOpen, applyWorkspaceLaunch })
    await setup({ launch_command: 'code .' })
    expect(screen.getByText("Launch runs code . in the workspace's folder.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Open folder' }))
    expect(applyWorkspaceOpen).toHaveBeenCalledExactlyOnceWith('r1', 'p1', '')
    await userEvent.click(screen.getByRole('button', { name: 'Launch' }))
    expect(applyWorkspaceLaunch).toHaveBeenCalledExactlyOnceWith('r1', 'p1')
  })

  it('in the desktop app cannot launch until there is a command, and says so', async () => {
    await desktopSession()
    await setup()
    expect(screen.getByRole('button', { name: 'Open folder' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Launch' })).toBeDisabled()
    expect(screen.getByText('Set a launch command above to launch the workspace from here.')).toBeInTheDocument()
  })

  it('commits what BRUV writes only for a published workspace', async () => {
    await setup()
    expect(screen.getByRole('switch', { name: 'Commit on save' })).toBeDisabled()
    expect(screen.getByText(/^Publish the workspace to turn this on/)).toBeInTheDocument()
  })

  it('turns committing on for a published workspace', async () => {
    const { updateWorkspace } = await setup({ git_serve: 'ready' })
    await userEvent.click(screen.getByRole('switch', { name: 'Commit on save' }))
    expect(updateWorkspace).toHaveBeenCalledExactlyOnceWith('p1', { commit_on_save: true })
  })
})
