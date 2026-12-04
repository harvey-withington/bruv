import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Workspace } from '../../lib/api/contract.gen'
import { attached, workspace, workspaceVault } from '../../lib/workspace/fixtures'
import WorkspaceSettings from './WorkspaceSettings.svelte'

async function setup(patch: Partial<Workspace> = {}) {
  const updateWorkspace = vi.fn(async () => workspace(patch))
  const { vault } = await workspaceVault(attached(patch), { updateWorkspace })
  render(WorkspaceSettings, { vault, workspace: workspace(patch) })
  return { updateWorkspace }
}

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

  it('keeps what the device cannot do yet visible, and says why', async () => {
    await setup()
    expect(screen.getByRole('button', { name: 'Open folder' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Launch' })).toBeDisabled()
    expect(screen.getByText("Opening the folder and running the command from BRUV aren't in this version yet.")).toBeInTheDocument()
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
