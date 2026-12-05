import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { FolderTemplate, RepoApi } from '../../lib/api/contract.gen'
import { confirmState } from '../../lib/confirm.svelte'
import { toasts } from '../../lib/toast.svelte'
import { attached, inspection, template, workspaceVault } from '../../lib/workspace/fixtures'
import FolderTemplateList from './FolderTemplateList.svelte'

const LIBRARY = [template('tpl-global'), template('tpl-brand', { name: 'Podcast', description: '', scope: 'brand', brand_id: 'b1' })]
const OWN = template('ws:starter', { name: 'Starter', scope: 'workspace' })

async function setup(props: { projectId?: string; chooseOnly?: boolean } = {}, templates: FolderTemplate[] | Error = LIBRARY) {
  const list = vi.fn(async (_projectId?: string) => (templates instanceof Error ? Promise.reject(templates) : templates))
  const deleteFolderTemplate = vi.fn<RepoApi['deleteFolderTemplate']>(async () => undefined)
  const { vault, backend } = await workspaceVault(attached(), { listFolderTemplates: () => list(), listProjectFolderTemplates: list, deleteFolderTemplate, getFolderTemplateInspection: async () => inspection() })
  const onchoose = vi.fn<(template: FolderTemplate) => void>()
  render(FolderTemplateList, { vault, onchoose, ...props })
  return { list, deleteFolderTemplate, onchoose, backend }
}

/** The rows of the list, each as the words on the button that chooses it. */
const rows = async () => (await screen.findAllByRole('listitem')).map((row) => row.querySelector('.template-row')?.textContent?.replace(/\s+/g, ' ').trim())

beforeEach(() => {
  toasts.items = []
  confirmState.answer(false)
})

describe('FolderTemplateList', () => {
  it('lists the templates with who each is for, and chooses the one pressed', async () => {
    const { list, onchoose } = await setup()
    expect(await rows()).toEqual(['Screenplay A Fountain screenplay with a title page. Global', 'Podcast Good Egg'])
    expect(list).toHaveBeenCalledWith()
    await userEvent.click(screen.getByRole('button', { name: /^Podcast/ }))
    expect(onchoose).toHaveBeenCalledExactlyOnceWith(LIBRARY[1])
  })

  it('lists what a project can use when given one', async () => {
    const { list } = await setup({ projectId: 'p1' }, [OWN, ...LIBRARY])
    expect(await screen.findByText('This workspace')).toBeInTheDocument()
    expect(list).toHaveBeenCalledWith('p1')
  })

  it("chooses the workspace's one template without asking, once", async () => {
    const { onchoose } = await setup({ projectId: 'p1', chooseOnly: true }, [OWN, ...LIBRARY])
    await waitFor(() => expect(onchoose).toHaveBeenCalledExactlyOnceWith(OWN))
  })

  it('leaves the choice to the user when the workspace has none of its own', async () => {
    const { onchoose } = await setup({ projectId: 'p1', chooseOnly: true })
    await rows()
    expect(onchoose).not.toHaveBeenCalled()
  })

  it("deletes one of the vault's templates once the user is sure", async () => {
    const { list, deleteFolderTemplate } = await setup()
    await userEvent.click(await screen.findByRole('button', { name: 'Delete Podcast' }))
    expect(confirmState.pending?.title).toBe('Delete the template "Podcast"? Its folder and all its files will be removed from the vault.')
    confirmState.answer(true)
    await waitFor(() => expect(deleteFolderTemplate).toHaveBeenCalledExactlyOnceWith('tpl-brand'))
    await waitFor(() => expect(list).toHaveBeenCalledTimes(2))
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Template deleted'])
  })

  it('keeps Delete visible but off for a template kept in the workspace, and says why', async () => {
    await setup({ projectId: 'p1' }, [OWN])
    const remove = await screen.findByRole('button', { name: 'Delete Starter' })
    expect(remove).toBeDisabled()
    expect(remove).toHaveAttribute('title', 'This template is kept in the workspace. Delete its folder there to remove it.')
  })

  it('opens a template to edit', async () => {
    await setup()
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Screenplay' }))
    expect(screen.getByRole('dialog', { name: 'Template Editor' })).toBeInTheDocument()
  })

  it('reads the list again when the feed says the templates changed', async () => {
    const { list, backend } = await setup()
    await rows()
    backend.feed.emit('foldertemplates.changed', {})
    await waitFor(() => expect(list).toHaveBeenCalledTimes(2))
  })

  it('says so when there are none, with the way to add one', async () => {
    await setup({}, [])
    expect(await screen.findByText('No folder templates in this vault yet. Import one from the Workspace panel.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Import template folder…' })).toBeInTheDocument()
  })

  it('says why the list could not be read, and reads it again', async () => {
    const { list } = await setup({}, new Error('offline'))
    expect(await screen.findByText("Couldn't load templates: offline")).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(list).toHaveBeenCalledTimes(2)
  })
})
