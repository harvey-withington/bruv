import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { EntryKind } from '../../lib/workspace/workspaces.svelte'
import { attached, workspaceVault } from '../../lib/workspace/fixtures'
import NewEntryDialog from './NewEntryDialog.svelte'

async function setup(kind: EntryKind = 'file', dir = 'notes') {
  const createWorkspaceFile = vi.fn(async (_projectId: string, path: string) => path)
  const createWorkspaceDir = vi.fn(async (_projectId: string, path: string) => path)
  const { vault } = await workspaceVault(attached(), { createWorkspaceFile, createWorkspaceDir })
  const oncreated = vi.fn()
  const onclose = vi.fn()
  render(NewEntryDialog, { vault, projectId: 'p1', kind, dir, oncreated, onclose })
  return { createWorkspaceFile, createWorkspaceDir, oncreated, onclose, create: screen.getByRole('button', { name: 'Create' }) }
}

describe('NewEntryDialog', () => {
  it('makes a file in the folder it was opened on', async () => {
    const { createWorkspaceFile, oncreated, create } = await setup()
    expect(screen.getByRole('dialog', { name: 'New file' })).toBeInTheDocument()
    expect(create).toBeDisabled()
    await userEvent.type(screen.getByLabelText('Name, in notes'), ' drafts\\one.md ')
    await userEvent.click(create)
    expect(createWorkspaceFile).toHaveBeenCalledExactlyOnceWith('p1', 'notes/drafts/one.md')
    expect(oncreated).toHaveBeenCalledExactlyOnceWith('notes/drafts/one.md', 'file')
  })

  it('makes a folder in the workspace itself on Enter', async () => {
    const { createWorkspaceDir, oncreated } = await setup('folder', '')
    expect(screen.getByRole('dialog', { name: 'New folder' })).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText("Name, in the workspace's folder"), 'drafts{Enter}')
    expect(createWorkspaceDir).toHaveBeenCalledExactlyOnceWith('p1', 'drafts')
    expect(oncreated).toHaveBeenCalledExactlyOnceWith('drafts', 'folder')
  })

  it('asks for a name before it makes anything', async () => {
    const { createWorkspaceFile, create } = await setup()
    await userEvent.type(screen.getByLabelText('Name, in notes'), ' / ')
    expect(create).toBeDisabled()
    expect(createWorkspaceFile).not.toHaveBeenCalled()
  })

  it('says why it could not be made, in the dialog, and stays open', async () => {
    const { createWorkspaceFile, oncreated, onclose, create } = await setup()
    createWorkspaceFile.mockRejectedValueOnce(new Error('notes/one.md already exists'))
    await userEvent.type(screen.getByLabelText('Name, in notes'), 'one.md')
    await userEvent.click(create)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't create it: notes/one.md already exists")
    expect(oncreated).not.toHaveBeenCalled()
    expect(onclose).not.toHaveBeenCalled()
    expect(create).toBeEnabled()
  })
})
