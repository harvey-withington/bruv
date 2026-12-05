import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Workspace } from '../../lib/api/contract.gen'
import { session } from '../../lib/session.svelte'
import { desktopSession, elsewhere } from '../../lib/thisComputer.fixtures'
import { attached, checkout, workspace, workspaceVault } from '../../lib/workspace/fixtures'
import WorkspaceSettings from './WorkspaceSettings.svelte'

async function setup(patch: Partial<Workspace> = {}) {
  const updateWorkspace = vi.fn(async () => workspace(patch))
  const { vault } = await workspaceVault(attached(patch), { updateWorkspace })
  render(WorkspaceSettings, { vault, workspace: workspace(patch) })
  return { updateWorkspace, workspace: workspace(patch) }
}

beforeEach(() => session.close())

describe('WorkspaceSettings', () => {
  it('saves the launch command once it is typed', async () => {
    const { updateWorkspace } = await setup()
    await userEvent.type(screen.getByRole('textbox', { name: 'Open workspace in…' }), 'idea .')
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
    expect(screen.getByRole('textbox', { name: 'Open workspace in…' })).toHaveValue('code .')
    expect(screen.queryByRole('group', { name: 'Common commands' })).toBeNull()
  })

  it('in a browser keeps what only the desktop app can do visible, off, and says why', async () => {
    await setup({ launch_command: 'code .' })
    expect(screen.getByRole('button', { name: 'Open folder' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Launch' })).toBeDisabled()
    expect(screen.getByText('Only in the desktop app: the files have to be on this computer.')).toBeInTheDocument()
  })

  it('keeps them off in the desktop app using another server until this computer has a copy, and says how to get one', async () => {
    await desktopSession({ getWorkspaceCheckout: async () => checkout() }, elsewhere)
    await setup({ launch_command: 'code .' })
    expect(screen.getByRole('button', { name: 'Open folder' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Launch' })).toBeDisabled()
    expect(screen.getByText('The files are on Home. Clone this workspace to this device, under Publish the workspace, to open them here.')).toBeInTheDocument()
    expect(screen.getByText("Launch runs the command in the workspace's own folder, which is on Home: it is for the desktop app using its own vaults.")).toBeInTheDocument()
  })

  it("opens the folder of this computer's copy of a workspace on another server, and still cannot launch", async () => {
    const applyWorkspaceCheckoutOpen = vi.fn(async () => {})
    await desktopSession({ getWorkspaceCheckout: async () => checkout({ has_copy: true, local_path: 'D:/copies/song' }), applyWorkspaceCheckoutOpen }, elsewhere)
    const { workspace } = await setup({ launch_command: 'code .' })
    await waitFor(() => expect(screen.getByRole('button', { name: 'Open folder' })).toBeEnabled())
    expect(screen.queryByText(/^The files are on Home/)).not.toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Open folder' }))
    expect(applyWorkspaceCheckoutOpen).toHaveBeenCalledExactlyOnceWith('r1', workspace.id, '')
    expect(screen.getByRole('button', { name: 'Launch' })).toBeDisabled()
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
    expect(screen.getByRole('checkbox', { name: 'Commit edits made in BRUV' })).toBeDisabled()
    expect(screen.getByText(/^Publish the workspace to turn this on/)).toBeInTheDocument()
  })

  it('turns committing on for a published workspace', async () => {
    const { updateWorkspace } = await setup({ git_serve: 'ready' })
    expect(screen.getByText(/^Each save, new file or generated folder becomes a commit on/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Commit edits made in BRUV' }))
    expect(updateWorkspace).toHaveBeenCalledExactlyOnceWith('p1', { commit_on_save: true })
  })
})
