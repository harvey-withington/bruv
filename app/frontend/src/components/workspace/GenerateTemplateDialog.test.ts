import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { FolderTemplate, RepoApi } from '../../lib/api/contract.gen'
import { toasts } from '../../lib/toast.svelte'
import { attached, template, workspaceVault } from '../../lib/workspace/fixtures'
import GenerateTemplateDialog from './GenerateTemplateDialog.svelte'

const OWN = template('ws:starter', { name: 'Starter', scope: 'workspace' })

async function setup(props: { dir?: string; card?: { id: string; title: string } } = {}, templates: FolderTemplate[] = [template('tpl-1')]) {
  const createWorkspaceFolderFromTemplate = vi.fn<RepoApi['createWorkspaceFolderFromTemplate']>(async (_projectId, _ref, target) => `${target ? `${target}/` : ''}Brick`)
  const { vault } = await workspaceVault(attached(), {
    listProjectFolderTemplates: async () => templates,
    getFolderTemplateParams: async () => template('tpl-1').parameters,
    getFolderTemplatePreview: async () => ({ entries: [], warnings: [] }),
    createWorkspaceFolderFromTemplate,
  })
  const oncreated = vi.fn()
  const onclose = vi.fn()
  render(GenerateTemplateDialog, { vault, projectId: 'p1', dir: props.dir ?? 'drafts', card: props.card, oncreated, onclose })
  return { createWorkspaceFolderFromTemplate, oncreated, onclose }
}

beforeEach(() => (toasts.items = []))

describe('GenerateTemplateDialog', () => {
  it('chooses a template, answers what it asks, and generates in the folder it was opened on', async () => {
    const { createWorkspaceFolderFromTemplate, oncreated } = await setup()
    expect(screen.getByRole('dialog', { name: 'From template' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Generate' })).toBeNull()
    await userEvent.click(await screen.findByRole('button', { name: /^Screenplay/ }))
    await fireEvent.input(await screen.findByLabelText('Screenplay title?'), { target: { value: 'Brick' } })
    expect(screen.getByLabelText('Generate inside (workspace-relative)')).toHaveValue('drafts')
    await userEvent.click(screen.getByRole('button', { name: 'Generate' }))
    await waitFor(() => expect(oncreated).toHaveBeenCalledExactlyOnceWith('drafts/Brick'))
    expect(createWorkspaceFolderFromTemplate).toHaveBeenCalledExactlyOnceWith('p1', 'tpl-1', 'drafts', '', { title: 'Brick' })
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Generated drafts/Brick'])
  })

  it("starts from a card's title, and tells the server which card", async () => {
    const { createWorkspaceFolderFromTemplate } = await setup({ dir: '', card: { id: 'c1', title: 'Brick and Steel' } })
    await userEvent.click(await screen.findByRole('button', { name: /^Screenplay/ }))
    expect(await screen.findByLabelText('Screenplay title?')).toHaveValue('Brick and Steel')
    await fireEvent.input(screen.getByLabelText('Generate inside (workspace-relative)'), { target: { value: '\\scripts\\2027\\' } })
    await userEvent.click(screen.getByRole('button', { name: 'Generate' }))
    await waitFor(() => expect(createWorkspaceFolderFromTemplate).toHaveBeenCalledExactlyOnceWith('p1', 'tpl-1', 'scripts/2027', 'c1', { title: 'Brick and Steel' }))
  })

  it("goes straight to the workspace's one template, and back to the list from it", async () => {
    await setup({}, [OWN, template('tpl-1')])
    expect(await screen.findByText('Starter')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Generate' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Back' }))
    expect(await screen.findByRole('list', { name: 'Folder templates' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Generate' })).toBeNull()
  })

  it('says why the folder could not be generated, and stays open', async () => {
    const { createWorkspaceFolderFromTemplate, oncreated } = await setup()
    createWorkspaceFolderFromTemplate.mockRejectedValueOnce(new Error('drafts/Brick already exists'))
    await userEvent.click(await screen.findByRole('button', { name: /^Screenplay/ }))
    await screen.findByLabelText('Screenplay title?')
    await userEvent.click(screen.getByRole('button', { name: 'Generate' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't generate the workspace: drafts/Brick already exists")
    expect(oncreated).not.toHaveBeenCalled()
  })
})
