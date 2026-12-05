import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoApi } from '../../lib/api/contract.gen'
import { toasts } from '../../lib/toast.svelte'
import { template, workspace, workspaceVault } from '../../lib/workspace/fixtures'
import AttachWorkspaceDialog from './AttachWorkspaceDialog.svelte'

async function setup(local = true) {
  const createWorkspace = vi.fn<RepoApi['createWorkspace']>(async () => workspace())
  const createWorkspaceFromTemplate = vi.fn<RepoApi['createWorkspaceFromTemplate']>(async () => workspace())
  const { vault } = await workspaceVault(
    { attached: false },
    {
      createWorkspace,
      createWorkspaceFromTemplate,
      listFolderTemplates: async () => [template('tpl-1'), template('tpl-2', { name: 'Podcast', default_target_path: 'D:/Shows' })],
      getFolderTemplateParams: async () => template('tpl-1').parameters,
      getFolderTemplatePreview: async () => ({ entries: [], warnings: [] }),
    },
  )
  const onclose = vi.fn()
  render(AttachWorkspaceDialog, { vault, projectId: 'p1', local, onclose })
  return { createWorkspace, createWorkspaceFromTemplate, onclose }
}

const messages = () => toasts.items.map((toast) => toast.message)

/** Goes to a template's form by way of the list. */
async function fromTemplate(name: RegExp): Promise<void> {
  await userEvent.click(screen.getByRole('button', { name: /From template/ }))
  await userEvent.click(await screen.findByRole('button', { name }))
  await screen.findByLabelText('Screenplay title?')
}

beforeEach(() => (toasts.items = []))

describe('AttachWorkspaceDialog', () => {
  it('connects a folder that already exists, by its full path', async () => {
    const { createWorkspace, onclose } = await setup()
    await userEvent.click(screen.getByRole('button', { name: /Existing folder/ }))
    const attach = screen.getByRole('button', { name: 'Attach' })
    expect(attach).toBeDisabled()
    await userEvent.type(screen.getByLabelText('Folder'), ' D:/work/song ')
    await userEvent.click(attach)
    await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1))
    expect(createWorkspace).toHaveBeenCalledExactlyOnceWith('p1', 'D:/work/song')
    expect(messages()).toEqual(['Workspace attached'])
  })

  it('says which computer the folder is on', async () => {
    await setup(false)
    expect(screen.getByText(/^Type a folder path that exists on/)).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /Existing folder/ }))
    expect(screen.getByText(/so the folder is opened there — not on this machine\./)).toBeInTheDocument()
    expect(screen.getByText('Once attached, you can keep a copy of the files on this device.')).toBeInTheDocument()
    // A browser cannot pick a folder on another computer: Browse stays, off.
    expect(screen.getByRole('button', { name: 'Browse' })).toBeDisabled()
  })

  it("keeps a refusal in the dialog, in the server's words", async () => {
    const { createWorkspace, onclose } = await setup()
    createWorkspace.mockRejectedValueOnce(new Error('RIPPED has no folder at D:/nope'))
    await userEvent.click(screen.getByRole('button', { name: /Existing folder/ }))
    await userEvent.type(screen.getByLabelText('Folder'), 'D:/nope{Enter}')
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't attach the workspace: RIPPED has no folder at D:/nope")
    expect(onclose).not.toHaveBeenCalled()
    expect(messages()).toEqual([])
  })

  it('generates a new folder from a template and connects it', async () => {
    const { createWorkspaceFromTemplate, onclose } = await setup()
    await fromTemplate(/^Screenplay/)
    await fireEvent.input(screen.getByLabelText('Screenplay title?'), { target: { value: 'Brick' } })
    const generate = screen.getByRole('button', { name: 'Generate' })
    // This template has no folder of its own to go in: one must be given.
    expect(generate).toBeDisabled()
    await fireEvent.input(screen.getByLabelText('Create inside'), { target: { value: 'D:/Work' } })
    await userEvent.click(generate)
    await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1))
    expect(createWorkspaceFromTemplate).toHaveBeenCalledExactlyOnceWith('p1', 'tpl-1', 'D:/Work', { title: 'Brick' })
    expect(messages()).toEqual(['Workspace generated and attached'])
  })

  it('steps back a screen at a time', async () => {
    await setup()
    await fromTemplate(/^Podcast/)
    await userEvent.click(screen.getByRole('button', { name: 'Back' }))
    expect(await screen.findByRole('list', { name: 'Folder templates' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Back' }))
    expect(screen.getByRole('button', { name: /Existing folder/ })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Back' })).toBeNull()
  })

  it('goes where the template says when no folder is given', async () => {
    const { createWorkspaceFromTemplate } = await setup()
    await fromTemplate(/^Podcast/)
    expect(screen.getByLabelText('Create inside')).toHaveAttribute('placeholder', 'Template default: D:/Shows')
    await userEvent.click(screen.getByRole('button', { name: 'Generate' }))
    await waitFor(() => expect(createWorkspaceFromTemplate).toHaveBeenCalledExactlyOnceWith('p1', 'tpl-2', '', { title: '' }))
  })
})
